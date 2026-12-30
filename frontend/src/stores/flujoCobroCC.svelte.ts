// Flujo del cobro de cuenta corriente sin pagos dobles (T-PC6-15, RF-21, RN-22, CP-29, CP-47). Lo usan los dos
// modales (Alt+W en la caja y «Cobrar» en la ficha). Sobre la lógica pura de lib/cobroCuentaPendiente:
//  - la clave vive en memoria desde el primer «Cobrar» hasta el 200/201 (o el 409 + «Ver cuenta»);
//  - el pendiente se guarda ANTES de cada envío (pedido exacto, sin PIN); si al primer envío le falta el PIN, no se cobró
//    nada y se borra mientras se espera: un corte ahí no lo registra solo más tarde (RN-21, RF-77);
//  - 200/201 borran el pendiente y pasan a «hecho» ANTES de avisar a la caja (`alCobrar`), y un error de
//    `alCobrar` nunca se clasifica: el cobro ya está hecho;
//  - si hay un cobro por transferencia igual (T-NUE-155), el servidor no cobró: se borra el pendiente y se pregunta. «Es otra»
//    reenvía con la misma clave; «es la misma» vuelve al formulario;
//  - desde incierto/revisando solo salen 200, 201 y 409 `clave_repetida`; ante la duda, incierto.
import { ErrorApi, mensajeError } from '../lib/api'
import type { PedidoCobroCC, ResultadoCobroCC } from '../lib/clientesApi'
import { formatearPantalla } from '../lib/dinero'
import {
  ErrorNoGuardado,
  MENSAJE_NO_GUARDADO,
  borrarPendiente,
  claveNueva,
  clasificarError,
  clientesConPendiente,
  guardarPendiente,
  leerPendiente,
  pedidoDelPendiente,
  transicion,
  type AlmacenPendiente,
  type EstadoCobroCC,
  type EventoCobroCC,
  type PedidoGuardado,
  type PendienteCobroCC,
} from '../lib/cobroCuentaPendiente'
import { esErrorDePin, lineaPinCobroManual, resultadoErrorPin } from '../lib/ventanaPin'
import { parecidasDe, type TransferenciaParecida } from '../lib/transferenciaRepetida'
import type { PreguntaRepetida } from './transferenciaRepetida.svelte'
import type { PedidoPin, ResultadoPin } from './ventanaPin.svelte'

export const AVISO_CAJA_NO_ACTUALIZADA = 'El cobro quedó registrado, pero no se pudo actualizar la pantalla.'

/** Línea de la ventanita del PIN en un reintento (diseño CobroCuentaPinReintento). */
export function lineaPinReintentoCC(centavos: number): string {
  return `Reintentar cobro de ${formatearPantalla(centavos)}`
}

export interface DependenciasFlujoCC {
  registrarPago: (clienteId: number, p: PedidoCobroCC) => Promise<ResultadoCobroCC>
  /** Avisa a la caja o a la ficha (refrescar). Se llama con el cobro ya hecho. */
  alCobrar: (res: ResultadoCobroCC) => Promise<void> | void
  /** Abre la ventanita del PIN (false si ya hay otra). */
  pedirPin: (p: PedidoPin) => boolean
  /** «¿Es la misma transferencia?» (RN-03): true si se dijo que es otra. */
  preguntar: (p: PreguntaRepetida) => Promise<boolean>
  /** ¿Este medio, con este operador, necesita PIN en el reintento? (Cajero + medio digital). */
  exigePin: (medio: PedidoGuardado['medio']) => boolean
  /** Almacén del pendiente; sin definir usa `localStorage`; `null` = sin almacén. */
  almacen?: AlmacenPendiente | null
  ahora?: () => string // ISO 8601 UTC
}

export function crearFlujoCobroCC(deps: DependenciasFlujoCC) {
  // `deps.almacen` sin definir = `localStorage` (el valor por defecto de las funciones).
  const leer = (id: number) => leerPendiente(id, deps.almacen)
  const borrar = (id: number) => borrarPendiente(id, deps.almacen)
  const guardar = (id: number, p: PendienteCobroCC) => guardarPendiente(id, p, deps.almacen)
  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- solo una marca de tiempo, no se pinta
  const ahora = deps.ahora ?? (() => new Date().toISOString())

  let estado = $state<EstadoCobroCC>('formulario')
  let clienteId = $state<number | null>(null)
  let pendiente = $state.raw<PendienteCobroCC | null>(null)
  let resultado = $state.raw<ResultadoCobroCC | null>(null)
  /** Mensaje para el formulario (rechazo, no se pudo guardar). */
  let mensaje = $state<string | null>(null)
  /** El último error que mandó al formulario (el modal mira `falta_receptor`). */
  let ultimoError = $state.raw<unknown>(null)
  let avisoCaja = $state<string | null>(null)
  /** La ventanita del PIN está abierta: el cobro espera al cajero, no a la red (la caja le da el Enter al PIN). */
  let esperandoPin = $state(false)
  /** Está abierta «¿Es la misma transferencia?»: tampoco se espera a la red. */
  let preguntando = $state(false)
  // Fuera de la reactividad: no pintan nada.
  /** Los cobros iguales de los que se dijo «es otra», para este pedido. */
  let vistas: string[] = []
  let clave: string | null = null
  let creadoEn: string | null = null
  /** Hubo un incierto desde que nació la clave: ya no es el «primer envío». */
  let huboIncierto = false

  function ir(ev: EventoCobroCC): boolean {
    const n = transicion(estado, ev)
    if (n === null) return false
    estado = n
    return true
  }

  function soltarClave(): void {
    clave = null
    creadoEn = null
    huboIncierto = false
    vistas = []
  }

  /** Cobro hecho: se borra el pendiente y se pasa a «hecho» antes de avisar a la caja. */
  async function hecho(res: ResultadoCobroCC): Promise<void> {
    if (clienteId !== null) borrar(clienteId)
    resultado = res
    soltarClave()
    ir(res.yaRegistrado ? 'yaEstaba' : 'creado')
    try {
      await deps.alCobrar(res)
    } catch {
      avisoCaja = AVISO_CAJA_NO_ACTUALIZADA
    }
  }

  function alRechazo(e: unknown): ResultadoPin {
    if (clienteId !== null) borrar(clienteId)
    pendiente = null
    ultimoError = e
    mensaje = mensajeError(e)
    // Un rechazo de negocio prueba que la clave no se usó: del primer envío se conserva; de un reintento, no.
    if (huboIncierto) soltarClave()
    ir('rechazo')
    return { listo: true }
  }

  /** El servidor no cobró: hay otro cobro por transferencia igual (RN-03). Mientras se pregunta no queda nada guardado. */
  async function preguntarRepetida(id: number, p: PendienteCobroCC, parecidas: TransferenciaParecida[]): Promise<void> {
    borrar(id)
    preguntando = true
    const esOtra = await deps.preguntar({ parecidas, montoCentavos: p.pedido.montoCentavos })
    preguntando = false
    if (!esOtra) {
      pendiente = null
      if (huboIncierto) soltarClave()
      ir('rechazo')
      return
    }
    vistas = parecidas.map((x) => x.clave)
    try {
      guardar(id, p)
    } catch {
      pendiente = null
      mensaje = MENSAJE_NO_GUARDADO
      ir('rechazo')
      return
    }
    await enviar(undefined, true)
  }

  function abrirVentanaPin(reintento: boolean): boolean {
    const p = pendiente
    if (p === null) return false
    const monto = p.pedido.montoCentavos
    const abierta = deps.pedirPin({
      para: '',
      que: '',
      linea: reintento ? lineaPinReintentoCC(monto) : lineaPinCobroManual(monto),
      enviar: async (pin) => {
        if (!reintento && clienteId !== null) {
          try {
            guardar(clienteId, p) // mientras se esperaba el PIN no estaba guardado
          } catch {
            return { errorPin: MENSAJE_NO_GUARDADO }
          }
        }
        esperandoPin = false
        ir('reintentar') // incierto → revisando (en el primer envío no corresponde y se ignora)
        const r = await enviar(pin)
        if ('errorPin' in r) esperandoPin = true // la ventanita sigue abierta con el error
        return r
      },
      alCancelar: () => {
        esperandoPin = false
        if (estado === 'cobrando') {
          // Primer envío: el servidor no guardó nada y el pendiente ya se borró; no queda nada por resolver.
          pendiente = null
          ir('pinCancelado')
        } else if (estado === 'revisando') {
          ir('pinCancelado')
        }
      },
    })
    esperandoPin = abierta
    return abierta
  }

  /** Manda el pendiente con su clave. `pin` va solo en el pedido, nunca se guarda. */
  async function enviar(pin?: string, explicito = false): Promise<ResultadoPin> {
    const p = pendiente
    if (p === null || clienteId === null) return { listo: true }
    const id = clienteId
    const primerEnvio = !huboIncierto
    let res: ResultadoCobroCC
    try {
      res = await deps.registrarPago(id, pedidoDelPendiente(p, pin, vistas))
    } catch (e) {
      const parecidas = parecidasDe(e)
      if (parecidas !== null) {
        const pregunta = preguntarRepetida(id, p, parecidas)
        if (pin === undefined) await pregunta // la ventanita del PIN se cierra ya, sin esperar la respuesta
        return { listo: true }
      }
      const clase = clasificarError(e, primerEnvio)
      if (clase === 'clave_repetida') {
        ir('repetida')
        return { listo: true }
      }
      if (clase === 'pin') {
        const codigo = e instanceof ErrorApi ? e.codigo : ''
        if (primerEnvio) borrar(id) // sin el PIN no se cobró: solo sigue en memoria
        if (pin !== undefined) {
          // Dentro de la ventanita: el error se queda ahí y el cobro vuelve a «incierto» si era un reintento.
          if (estado === 'revisando') ir('incierto')
          return e instanceof ErrorApi && esErrorDePin(codigo)
            ? resultadoErrorPin(codigo, e.message)
            : { errorPin: mensajeError(e) }
        }
        if (primerEnvio) {
          // RF-77, RN-21: el Cajero no cobra a mano solo; el mismo pedido sale con el PIN (nunca a ciegas).
          if (!abrirVentanaPin(false)) {
            pendiente = null
            mensaje = mensajeError(e)
            ultimoError = e
            ir('pinCancelado')
          }
          return { listo: true }
        }
        huboIncierto = true
        ir('incierto')
        // Un «Reintentar» que el backend frena por falta de PIN: se pide ahí mismo (al abrir el modal no).
        if (explicito && codigo === 'pin_requerido') abrirVentanaPin(true)
        return { listo: true }
      }
      if (clase === 'rechazo') return alRechazo(e)
      huboIncierto = true
      ir('incierto')
      return { listo: true }
    }
    await hecho(res)
    return { listo: true }
  }

  /** Reabre un cobro sin resolver: «Revisando el cobro anterior» y lo reenvía con su clave. false si no hay. */
  async function revisar(id: number): Promise<boolean> {
    if (estado !== 'formulario') return false
    const p = leer(id)
    if (p === null) return false
    if (!ir('abrirConPendiente')) return false
    clienteId = id
    pendiente = p
    clave = p.clave
    creadoEn = p.creadoEn
    huboIncierto = true
    mensaje = null
    await enviar()
    return true
  }

  return {
    get estado() { return estado },
    get clienteId() { return clienteId },
    get pendiente() { return pendiente },
    get resultado() { return resultado },
    get mensaje() { return mensaje },
    get ultimoError() { return ultimoError },
    get avisoCaja() { return avisoCaja },
    /** ¿El reintento pide PIN? (para rotular «Reintentar · PIN»). */
    get reintentaConPin(): boolean { return pendiente !== null && deps.exigePin(pendiente.pedido.medio) },
    /** Hay un envío en curso (todo apagado y ✕ / Esc sin efecto). */
    get cobrando(): boolean { return estado === 'cobrando' },
    /** Hay una llamada en curso (no solo la ventanita del PIN o la pregunta esperando): lo que la caja usa para frenar el teclado. */
    get enviandoRed(): boolean { return estado === 'cobrando' && !esperandoPin && !preguntando },
    limpiarMensaje(): void {
      mensaje = null
      ultimoError = null
    },

    /** Hay un cobro guardado de este cliente sin resolver. */
    hayPendiente(id: number): boolean {
      return leer(id) !== null
    },

    /** Primer pendiente guardado de cualquier cliente (al abrir `Alt+W` sin cliente). */
    primerClienteConPendiente(): number | null {
      const ids = clientesConPendiente(deps.almacen)
      return ids.length > 0 ? ids[0] : null
    },

    revisar,

    /** El cobro ya lo registró el backend (transferencia confirmada, T-NUE-45; QR de la caja, T-NUE-124): pasa directo a «Cobro registrado». */
    async registradoPorEspera(id: number, pedido: PedidoGuardado, nombre: string, nombreMedio: string, res: ResultadoCobroCC): Promise<void> {
      if (!ir('cobrar')) return
      clienteId = id
      pendiente = { clave: claveNueva(), pedido, nombre, nombreMedio, creadoEn: ahora() }
      resultado = res
      ir(res.yaRegistrado ? 'yaEstaba' : 'creado')
      try {
        await deps.alCobrar(res)
      } catch {
        avisoCaja = AVISO_CAJA_NO_ACTUALIZADA
      }
    },

    /** «Cobrar»: un segundo toque (estado ya no es formulario) no hace nada. */
    async cobrar(id: number, pedido: PedidoGuardado, nombre: string, nombreMedio: string): Promise<void> {
      if (estado !== 'formulario') return
      // Otra pestaña o la ficha pudieron dejar un cobro sin resolver de este cliente: se revisa, no se pisa.
      if (leer(id) !== null) {
        await revisar(id)
        return
      }
      if (!ir('cobrar')) return
      mensaje = null
      ultimoError = null
      vistas = []
      clienteId = id
      if (clave === null) {
        clave = claveNueva()
        creadoEn = ahora()
      }
      const nuevo: PendienteCobroCC = { clave, pedido, nombre, nombreMedio, creadoEn: creadoEn ?? ahora() }
      try {
        guardar(id, nuevo)
      } catch (e) {
        mensaje = e instanceof ErrorNoGuardado ? e.message : MENSAJE_NO_GUARDADO
        ir('noGuardado')
        return
      }
      pendiente = nuevo
      await enviar()
    },

    /** «Reintentar» (incierto): mismos datos, misma clave; con Cajero y medio digital, con PIN. */
    async reintentar(): Promise<void> {
      if (estado !== 'incierto' || pendiente === null) return
      if (deps.exigePin(pendiente.pedido.medio)) {
        abrirVentanaPin(true)
        return
      }
      if (!ir('reintentar')) return
      await enviar(undefined, true)
    },

    /** «Ver cuenta» tras el 409: se borra el pendiente recién ahora. Devuelve el cliente a mostrar. */
    verCuenta(): number | null {
      const id = clienteId
      if (id !== null) borrar(id)
      pendiente = null
      soltarClave()
      return id
    },
  }
}
