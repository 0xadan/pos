// Cobrar una deuda desde el celular (RF-21, RF-23, láminas 04e). Efectivo y transferencia a mano van por cobroDeuda;
// QR y transferencia buscada esperan como en una venta. Lo que queda debiendo lo dice siempre el servidor.
import { ErrorApi, type Api } from '../../lib/api'
import { crearClienteClientesApi, type EsperaCC } from '../../lib/clientesApi'
import { comoCobroCaja, cobroCCAbierto, crearClienteCobroIntegradoCC, type CobroIntegradoCC } from '../../lib/cobroIntegradoCC'
import type { CobroQR } from '../../lib/cobroQR'
import { parecidasDe, type TransferenciaParecida } from '../../lib/transferenciaRepetida'
import type { ApiCelular } from '../lib/apiCelular'
import { textoFallo } from '../lib/avisos'
import { crearCobroDeuda, sinRespuesta, SIN_COMPROBAR, type ClaveGuardada, type CobroDeuda, type PedidoDeuda } from '../lib/cobroDeuda'
import { leerCuentasCelular, type Cuenta } from '../lib/cuentasCelular'
import type { Intento } from '../lib/pantallaCobro'
import { textoPinDueno } from '../lib/textoPin'
import { SIN_GUARDAR } from '../lib/ventaPendiente'
import { CADA_CORTE_MS, CADA_ESPERA_MS, NO_SE_PUDO_CANCELAR, NO_SE_SABE_MS, QR_OCUPADO, type Cobro } from './venta.svelte'

export const CLAVE_ESPERA_DEUDA = 'pos.celular.deuda_espera'
const MIRAR_EN_LA_PC = 'Llegó un pago. Miralo en la PC.'
const NO_SE_HIZO = 'Ese cobro no se hizo. Probá de nuevo.'
const YA_ESPERANDO = 'Ya hay un cobro de este cliente esperando.'
export const COBRO_ANTERIOR = 'El cobro anterior ya había entrado.'

export type MedioDeuda = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR'
export type FaseDeuda = 'libre' | 'corte' | 'no_quedo' | 'espera' | 'hecha'

interface Espera {
  clienteId: number
  medio: 'TRANSFERENCIA' | 'QR'
  montoCentavos: number
  cuentaId: number
  clave: string
  /** Null hasta que el servidor contesta. */
  id: number | null
  noLlego: boolean
}

export interface DeudaHecha {
  clienteId: number
  cliente: string | null
  montoCentavos: number
  medio: MedioDeuda
  pagoId: number
  quedaDebiendoCentavos: number
}

/** Cómo está en el servidor un cobro en espera. */
interface Visto {
  id: number
  abierta: boolean
  aprobada: boolean
  montoCentavos: number
  cuentaId: number
  cobro: CobroQR
  mensaje: string
  hecho: { pagoId: number; queda: number } | null
  tardio: boolean
}

type Almacen = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>

export function crearDeuda(op: { api: Api & Pick<ApiCelular, 'pedir'>; almacen: Almacen; nuevaClave: () => string }) {
  const { api, almacen } = op
  const clientes = crearClienteClientesApi(api)
  const integrados = crearClienteCobroIntegradoCC(api)
  const anotado: CobroDeuda = crearCobroDeuda(op)

  let espera = leerEspera()
  let fase = $state<FaseDeuda>('libre')
  let cuentas = $state.raw<Cuenta[]>([])
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  let intento = $state.raw<Intento | null>(null)
  let cobro = $state.raw<CobroQR | null>(null)
  let elegida = $state<number | null>(null)
  let manual = $state.raw<{ cuentaId: number } | null>(null)
  /** La confirmación que espera el PIN del Dueño. El PIN no se guarda acá. */
  let confirmaConPin = $state.raw<{ pago: number; vistas: string[] } | null>(null)
  /** «¿Es la misma transferencia?» (RN-03): la acción que cobra espera la respuesta. */
  let repetida = $state.raw<{ parecidas: TransferenciaParecida[]; totalCentavos: number } | null>(null)
  let contestar: ((esOtra: boolean) => void) | null = null
  let tarde = $state(false)
  let hecha = $state.raw<DeudaHecha | null>(null)
  let cliente = $state<number | null>(null)
  let impresion = $state<'no' | 'imprimiendo' | 'impreso' | 'fallo'>('no')

  let vivo = false
  let reloj: ReturnType<typeof setTimeout> | undefined
  let relojTarde: ReturnType<typeof setTimeout> | undefined

  function leerEspera(): Espera | null {
    try {
      const v = JSON.parse(almacen.getItem(CLAVE_ESPERA_DEUDA) ?? 'null') as Espera | null
      return v && Number.isSafeInteger(v.clienteId) && Number.isSafeInteger(v.montoCentavos) && typeof v.clave === 'string' ? v : null
    } catch {
      return null
    }
  }
  function recordar(v: Espera | null): void {
    espera = v
    try {
      if (v === null) almacen.removeItem(CLAVE_ESPERA_DEUDA)
      else almacen.setItem(CLAVE_ESPERA_DEUDA, JSON.stringify(v))
    } catch {
      // Ya pasó: queda en memoria.
    }
  }

  /** Antes de pedir el cobro. false si no se pudo guardar: entonces no queda nada. */
  function anotarEspera(e: Espera, previo: ClaveGuardada | null): boolean {
    try {
      anotado.conservar(e.clienteId, e.montoCentavos, e.medio, e.clave)
      almacen.setItem(CLAVE_ESPERA_DEUDA, JSON.stringify(e))
      espera = e
      return true
    } catch {
      if (!previo) anotado.olvidar(e.clienteId)
      return false
    }
  }

  const esperando = () => (espera && !espera.noLlego ? espera : null)
  const sinSaber = (): number | null => esperando()?.clienteId ?? anotado.pendiente()?.clienteId ?? null

  function programar(): void {
    clearTimeout(reloj)
    if (!vivo || (fase !== 'espera' && fase !== 'corte')) return
    reloj = setTimeout(
      async () => {
        if (!ocupado) await ocupando(mirar)
        programar()
      },
      fase === 'espera' ? CADA_ESPERA_MS : CADA_CORTE_MS,
    )
  }

  function pasar(a: FaseDeuda): void {
    if (a === 'corte' && fase !== 'corte') {
      tarde = false
      clearTimeout(relojTarde)
      relojTarde = setTimeout(() => (tarde = true), NO_SE_SABE_MS)
    }
    if (a !== 'corte') clearTimeout(relojTarde)
    fase = a
    programar()
  }

  async function ocupando<T>(hacer: () => Promise<T>): Promise<T> {
    ocupado = true
    try {
      return await hacer()
    } finally {
      ocupado = false
    }
  }

  function limpiar(): void {
    cobro = null
    elegida = null
    manual = null
    confirmaConPin = null
  }

  /** Las claves de lo que se vio si se dijo que es otra; null si es la misma. */
  async function esOtra(parecidas: TransferenciaParecida[], totalCentavos: number): Promise<string[] | null> {
    repetida = { parecidas, totalCentavos }
    const otra = await new Promise<boolean>((r) => (contestar = r))
    return otra ? parecidas.map((p) => p.clave) : null
  }

  function responder(otra: boolean): void {
    const r = contestar
    repetida = null
    contestar = null
    r?.(otra)
  }

  async function terminado(clienteId: number, montoCentavos: number, medio: MedioDeuda, pagoId: number, queda: number): Promise<void> {
    hecha = { clienteId, cliente: null, montoCentavos, medio, pagoId, quedaDebiendoCentavos: queda }
    anotado.olvidar(clienteId)
    impresion = 'no'
    error = null
    recordar(null)
    limpiar()
    pasar('hecha')
    try {
      const c = await clientes.obtener(clienteId)
      if (hecha?.pagoId === pagoId) hecha = { ...hecha, cliente: c.nombre }
    } catch {
      // el cobro está hecho igual
    }
  }

  /** El cobro de esa clave terminó sin cobrar (rechazado o cancelado): el próximo es otro. */
  function terminadoSinCobro(clienteId: number, motivo: string | null): void {
    anotado.olvidar(clienteId)
    sinCobro(motivo)
  }

  /** Sin cobrar: vuelve a «Cobrar», con el motivo si lo hay. No toca la clave. */
  function sinCobro(motivo: string | null): void {
    recordar(null)
    limpiar()
    pasar('libre')
    error = motivo
  }

  /** Entró tarde el cobro que se dio por no hecho: el nuevo no se hace. */
  function cobroAnterior(): Cobro {
    sinCobro(COBRO_ANTERIOR)
    return { ok: true }
  }

  // ── Efectivo y a mano ──

  async function anotar(d: PedidoDeuda): Promise<Cobro | null> {
    const medio = d.medio ?? 'EFECTIVO'
    intento = { medio, totalCentavos: d.montoCentavos, hora: Date.now() }
    error = null
    const r = await anotado.cobrar(d)
    switch (r.paso) {
      case 'hecho': {
        const c = anotado.ultimoCobrado()!
        await terminado(c.clienteId, c.montoCentavos, c.medio, r.pagoId, r.quedaDebiendoCentavos)
        return { ok: true }
      }
      case 'anterior':
        return cobroAnterior()
      case 'clave_usada':
        manual = null
        await claveUsada(d.clienteId, r)
        return { ok: true }
      case 'rechazado':
        if (r.parecidas) {
          const vistas = await esOtra(r.parecidas, d.montoCentavos)
          if (vistas !== null) return anotar({ ...d, transferenciasVistas: vistas })
          // Es la misma: no se cobra nada y se vuelve a «Cobrar».
          manual = null
          pasar('libre')
          return null
        }
        if (r.pin) return { ok: false, codigo: r.pin.codigo, mensaje: r.mensaje, esperaSeg: r.pin.esperaSeg }
        manual = null
        pasar('libre')
        error = r.mensaje
        return { ok: false, codigo: 'rechazado', mensaje: r.mensaje }
      default:
        manual = null
        pasar(r.paso === 'no_se_sabe' ? 'corte' : 'no_quedo')
        return { ok: true }
    }
  }

  async function mirarAnotado(): Promise<void> {
    const r = await anotado.comprobar()
    if (r.paso === 'hecho') {
      const c = anotado.ultimoCobrado()!
      await terminado(c.clienteId, c.montoCentavos, c.medio, r.pagoId, r.quedaDebiendoCentavos)
    } else if (r.paso === 'cobrar_de_nuevo') pasar('no_quedo')
    else pasar('corte')
  }

  // ── QR y transferencia buscada ──

  function deTransferencia(e: EsperaCC): Visto {
    const c: CobroQR = {
      ventaId: 0, numero: e.id, estado: e.estado, cuentaCobroId: e.cuentaCobroId, montoCentavos: e.montoCentavos, venceEn: e.venceEn,
      sinConexion: e.aviso === 'sin_conexion', mensaje: e.aviso === 'sin_conexion' ? 'No hay conexión con Mercado Pago.' : '',
      imprimir: false, revisarPago: false, limitado: e.aviso === 'limite', reintentoEn: null, medio: 'TRANSFERENCIA',
      candidatas: e.candidatas.map((x) => ({ id: x.id, montoCentavos: x.montoCentavos, nombrePagador: '', creado: x.creado, e2eFin: x.e2eFin })),
      ventanaHasta: e.venceEn, cuotas: 1, recargoPb: 0, recargoCentavos: 0, requiereAccion: false, cancelacionPendiente: false,
    }
    return { id: e.id, abierta: e.estado === 'EsperandoPago', aprobada: e.estado === 'Aprobado', montoCentavos: e.montoCentavos, cuentaId: e.cuentaCobroId, cobro: c, mensaje: '', hecho: null, tardio: false }
  }

  function deQr(c: CobroIntegradoCC): Visto {
    return {
      id: c.id, abierta: cobroCCAbierto(c), aprobada: c.estado === 'Aprobado', montoCentavos: c.montoCentavos, cuentaId: c.cuentaCobroId,
      cobro: comoCobroCaja(c), mensaje: c.mensaje,
      hecho: c.resultado ? { pagoId: c.resultado.pago.id, queda: c.resultado.saldoActualCentavos } : null,
      tardio: c.tardio !== '',
    }
  }

  async function ver(e: Espera): Promise<Visto | null> {
    if (e.medio === 'QR') {
      const c = await integrados.ver(e.clienteId)
      return c ? deQr(c) : null
    }
    const c = await clientes.verEsperaCC(e.clienteId)
    return c ? deTransferencia(c) : null
  }

  async function pedirEspera(e: Espera): Promise<Visto> {
    const p = { claveSolicitud: e.clave, montoCentavos: e.montoCentavos, cuentaCobroId: e.cuentaId }
    if (e.medio === 'QR') return deQr(await integrados.iniciar(e.clienteId, { ...p, medio: 'QR' }))
    return deTransferencia(await clientes.iniciarEsperaCC(e.clienteId, p))
  }

  /** true si el pago ya está anotado, 'no' si no está, null si no se sabe. */
  async function buscarPago(e: { clienteId: number; clave: string; medio: MedioDeuda }): Promise<true | 'no' | null> {
    try {
      const r = await api.pedir<{ pago_id: number; cliente_id: number; monto_centavos: number; queda_debiendo_centavos: number }>(
        'GET',
        `/api/celular/pagos-cuenta/${encodeURIComponent(e.clave)}`,
      )
      if (r?.cliente_id !== e.clienteId || !Number.isSafeInteger(r.pago_id) || !Number.isSafeInteger(r.queda_debiendo_centavos)) return null
      await terminado(e.clienteId, r.monto_centavos, e.medio, r.pago_id, r.queda_debiendo_centavos)
      return true
    } catch (err) {
      return err instanceof ErrorApi && err.codigo === 'pago_no_encontrado' ? 'no' : null
    }
  }

  /**
   * La clave ya la tiene un cobro sin pago a la vista: no se manda otra. Si el cliente no tiene ninguno esperando, ese
   * terminó sin cobrar.
   */
  async function claveUsada(clienteId: number, g: ClaveGuardada): Promise<void> {
    const e = { clienteId, ...g }
    const antes = await buscarPago(e)
    if (antes === true) return
    if (antes === null) return pasar('corte')
    let abierto: boolean
    try {
      const [qr, tr] = await Promise.all([integrados.ver(clienteId), clientes.verEsperaCC(clienteId)])
      abierto = (!!qr && cobroCCAbierto(qr)) || tr?.estado === 'EsperandoPago'
    } catch {
      return pasar('corte')
    }
    if (abierto) return sinCobro(YA_ESPERANDO)
    // Pudo cobrarse entre las consultas.
    const despues = await buscarPago(e)
    if (despues === 'no') terminadoSinCobro(clienteId, NO_SE_HIZO)
    else if (despues === null) pasar('corte')
  }

  async function aplicar(e: Espera, v: Visto): Promise<void> {
    if (v.abierta) {
      recordar({ ...e, id: v.id, noLlego: false })
      cobro = v.cobro
      if (fase !== 'espera') pasar('espera')
    } else if (v.hecho) await terminado(e.clienteId, e.montoCentavos, e.medio, v.hecho.pagoId, v.hecho.queda)
    else if (v.aprobada && v.tardio) terminadoSinCobro(e.clienteId, v.mensaje || MIRAR_EN_LA_PC)
    // Aprobado sin el pago a la vista: se vuelve a consultar.
    else if (v.aprobada) pasar('corte')
    else terminadoSinCobro(e.clienteId, v.mensaje || (e.medio === 'QR' ? 'El pago no pasó.' : null))
  }

  async function mirarEspera(e: Espera, reenviar = true): Promise<void> {
    const antes = await buscarPago(e)
    if (antes === true) return
    if (antes === null) return pasar('corte')
    let v: Visto | null
    try {
      v = await ver(e)
    } catch {
      return pasar('corte')
    }
    if (e.id !== null) {
      if (v?.id === e.id) return aplicar(e, v)
      // Ya no está. Pudo cobrarse entre las dos consultas.
      const despues = await buscarPago(e)
      if (despues === 'no') terminadoSinCobro(e.clienteId, null)
      else if (despues === null) pasar('corte')
      return
    }
    // No se sabe si llegó a armarse. Solo con uno abierto igual se manda la misma clave: devuelve el propio o lo rechaza.
    if (v?.abierta && v.montoCentavos === e.montoCentavos && v.cuentaId === e.cuentaId) return reenviar ? enviarEspera(e, { medio: e.medio, clave: e.clave }, false) : pasar('corte')
    recordar({ ...e, noLlego: true })
    pasar('no_quedo')
  }

  /** `previo`: la clave ya se había mandado y no se supo cómo terminó. */
  async function enviarEspera(e: Espera, previo: ClaveGuardada | null, comprobar = true): Promise<void> {
    let v: Visto
    try {
      v = await pedirEspera(e)
    } catch (err) {
      if (sinRespuesta(err)) {
        pasar('corte')
        // Se consulta enseguida; el reenvío con la misma clave, a lo sumo una vez.
        if (comprobar) await mirarEspera(e, true)
        return
      }
      const codigo = err instanceof ErrorApi ? err.codigo : ''
      if (codigo === 'clave_repetida') {
        recordar(null)
        return claveUsada(e.clienteId, { clave: e.clave, medio: previo?.medio ?? e.medio })
      }
      const motivo = codigo === 'cobro_en_curso' && e.medio === 'QR' ? QR_OCUPADO : textoFallo(err)
      // Rechazado el reintento, el primero todavía puede llegar: la clave queda.
      return previo ? sinCobro(motivo) : terminadoSinCobro(e.clienteId, motivo)
    }
    await aplicar(e, v)
  }

  async function mirar(): Promise<void> {
    const e = esperando()
    if (e) await mirarEspera(e)
    else if (anotado.pendiente()) await mirarAnotado()
    // Sin nada dudoso: se consultó, no estaba y volvió a no estar.
    else if (fase === 'corte') pasar('no_quedo')
  }

  return {
    get fase() {
      return fase
    },
    get cuentas() {
      return cuentas
    },
    get ocupado() {
      return ocupado
    },
    get error() {
      return error
    },
    get intento() {
      return intento
    },
    get cobro() {
      return cobro
    },
    get elegida() {
      const c = cobro?.candidatas ?? []
      if (elegida !== null && c.some((x) => x.id === elegida)) return elegida
      return c.length === 1 ? c[0].id : null
    },
    set elegida(id: number | null) {
      elegida = id
    },
    get manual() {
      return manual
    },
    get confirmaConPin() {
      return confirmaConPin
    },
    cerrarPinConfirmar(): void {
      confirmaConPin = null
    },
    get repetida() {
      return repetida
    },
    responderRepetida: responder,
    get tarde() {
      return tarde
    },
    get hecha() {
      return hecha
    },
    get impresion() {
      return impresion
    },
    /** El cliente cuyo cobro no se sabe cómo terminó o sigue esperando. */
    pendiente: sinSaber,

    async entrar(clienteId: number): Promise<void> {
      vivo = true
      const otro = cliente !== clienteId
      cliente = clienteId
      const leer = leerCuentasCelular(api).then(
        (c) => (cuentas = c),
        () => undefined,
      )
      const e = esperando()
      const p = anotado.pendiente()
      if (e || p) {
        intento ??= e
          ? { medio: e.medio, totalCentavos: e.montoCentavos, hora: null, cuentaId: e.cuentaId }
          : { medio: p!.medio, totalCentavos: p!.montoCentavos, hora: null }
        if (fase !== 'espera') pasar('corte')
        if (!ocupado) await ocupando(mirar)
      } else if (otro || fase !== 'hecha') {
        fase = 'libre'
        error = null
        limpiar()
      }
      await leer
      programar()
    },
    salir(): void {
      responder(false)
      vivo = false
      clearTimeout(reloj)
      // La hoja «Cargar a mano» no vuelve a aparecer en otra cuenta.
      manual = null
      // «Cobro hecho» no vuelve a aparecer al cobrar otra vez.
      if (fase === 'hecha') {
        fase = 'libre'
        hecha = null
      }
    },
    /** Cambió la persona: se olvida la pantalla, no lo que falta saber. */
    reiniciar(): void {
      responder(false)
      vivo = false
      clearTimeout(reloj)
      clearTimeout(relojTarde)
      fase = 'libre'
      error = null
      intento = null
      hecha = null
      cliente = null
      limpiar()
    },

    async comprobar(): Promise<void> {
      if (!ocupado) await ocupando(mirar)
    },
    seguir(): void {
      pasar('libre')
    },

    async cobrar(p: { clienteId: number; montoCentavos: number; medio: MedioDeuda; cuentaId?: number; pin?: string }): Promise<Cobro | null> {
      if (ocupado || sinSaber() !== null) return null
      if (!Number.isSafeInteger(p.montoCentavos) || p.montoCentavos <= 0) return null
      if (p.medio === 'EFECTIVO') {
        return ocupando(() => anotar({ clienteId: p.clienteId, montoCentavos: p.montoCentavos, efectivoRecibidoCentavos: p.montoCentavos }))
      }
      const cuenta = cuentas.find((c) => c.id === p.cuentaId)
      if (!cuenta) return null
      if (!(p.medio === 'QR' ? cuenta.buscaQr : cuenta.buscaTransferencia)) {
        // El QR no se carga a mano.
        if (p.medio === 'QR') return null
        manual = { cuentaId: cuenta.id }
        intento = { medio: 'TRANSFERENCIA', totalCentavos: p.montoCentavos, hora: Date.now(), cuentaId: cuenta.id }
        return { ok: true }
      }
      // El que no llegó se repite con su clave, aunque sea por otro medio; antes se mira si ya entró.
      if (anotado.guardada(p.clienteId)) {
        const antes = await ocupando(() => anotado.mirarAnterior(p.clienteId))
        if (antes === 'entro') return cobroAnterior()
        if (antes === 'no_se_sabe') {
          error = SIN_COMPROBAR
          return { ok: false, codigo: 'sin_comprobar', mensaje: SIN_COMPROBAR }
        }
      }
      const previo = anotado.guardada(p.clienteId)
      const e: Espera = {
        clienteId: p.clienteId,
        medio: p.medio,
        montoCentavos: p.montoCentavos,
        cuentaId: cuenta.id,
        clave: previo?.clave ?? op.nuevaClave(),
        id: null,
        noLlego: false,
      }
      if (!anotarEspera(e, previo)) {
        error = SIN_GUARDAR
        return { ok: false, codigo: 'sin_guardar', mensaje: SIN_GUARDAR }
      }
      intento = { medio: e.medio, totalCentavos: e.montoCentavos, hora: Date.now(), cuentaId: cuenta.id }
      error = null
      await ocupando(() => enviarEspera(e, previo))
      return { ok: true }
    },

    /** «Ya pagó: cargar a mano»: primero se corta la búsqueda y se confirma que no se cobró. */
    async cargarAMano(pin?: string): Promise<Cobro | null> {
      if (manual === null || ocupado || intento === null || cliente === null) return null
      // Apareció una mientras se escribía el PIN: primero se confirma esa.
      if (cobro !== null && cobro.candidatas.length > 0) {
        manual = null
        return null
      }
      const cuentaId = manual.cuentaId
      const monto = intento.totalCentavos
      const de = esperando()?.clienteId ?? cliente
      return ocupando(async () => {
        const e = esperando()
        if (e) {
          if (e.id !== null) {
            try {
              await (e.medio === 'QR' ? integrados.cancelar(e.clienteId, e.id) : clientes.cancelarEsperaCC(e.clienteId, e.id))
            } catch {
              // lo que vale es cómo quedó
            }
          }
          await mirarEspera(e)
          if (esperando()) return { ok: false as const, codigo: 'sigue_esperando', mensaje: NO_SE_PUDO_CANCELAR }
          if (fase !== 'libre') {
            manual = null
            return null
          }
        }
        return anotar({ clienteId: de, montoCentavos: monto, medio: 'TRANSFERENCIA', cuentaCobroId: cuentaId, ...(pin === undefined ? {} : { pin }) })
      })
    },
    abrirAMano(cuentaId: number): void {
      manual = { cuentaId }
    },
    cerrarAMano(): void {
      manual = null
    },

    async cancelarCobro(): Promise<void> {
      const e = esperando()
      if (ocupado || !e || e.id === null) return
      await ocupando(async () => {
        error = null
        let fallo: unknown
        try {
          await (e.medio === 'QR' ? integrados.cancelar(e.clienteId, e.id!) : clientes.cancelarEsperaCC(e.clienteId, e.id!))
        } catch (err) {
          fallo = err
        }
        await mirarEspera(e)
        if (esperando()) error = fallo instanceof ErrorApi && fallo.codigo === 'pago_no_coincide' ? fallo.message : NO_SE_PUDO_CANCELAR
      })
    },

    /** Con `pin`, la confirmación que quedó esperando el PIN del Dueño. */
    async confirmar(pin?: string): Promise<Cobro | null> {
      const e = esperando()
      const c = cobro?.candidatas ?? []
      const marcada = elegida !== null && c.some((x) => x.id === elegida) ? elegida : c.length === 1 ? c[0].id : null
      const pago = pin === undefined ? marcada : (confirmaConPin?.pago ?? null)
      if (ocupado || !e || e.id === null || pago === null) return null
      return ocupando(async () => {
        error = null
        let vistas = pin === undefined ? [] : (confirmaConPin?.vistas ?? [])
        for (;;) {
          try {
            const r = await clientes.confirmarEsperaCC(e.clienteId, e.id!, pago, vistas, pin)
            await terminado(e.clienteId, r.pago.montoCentavos, 'TRANSFERENCIA', r.pago.id, r.saldoActualCentavos)
            return null
          } catch (err) {
            const parecidas = parecidasDe(err)
            if (parecidas !== null) {
              const de = cliente
              const otra = await esOtra(parecidas, e.montoCentavos)
              if (cliente !== de) return null // cambió la persona: esta pantalla ya es de otra
              if (otra !== null) {
                vistas = otra
                continue
              }
            } else if (err instanceof ErrorApi && err.codigo.startsWith('pin_')) {
              confirmaConPin = { pago, vistas }
              const { codigo, reintentarEnSeg: esperaSeg } = err
              return { ok: false, codigo, mensaje: codigo === 'pin_incorrecto' ? textoPinDueno(err) : textoFallo(err), ...(esperaSeg === undefined ? {} : { esperaSeg }) }
            } else error = textoFallo(err)
            confirmaConPin = null
            await mirarEspera(e)
            return null
          }
        }
      })
    },

    async revisar(): Promise<void> {
      const e = esperando()
      if (ocupado || !e || e.id === null) return
      await ocupando(async () => {
        error = null
        try {
          await (e.medio === 'QR' ? integrados.verificar(e.clienteId, e.id!) : clientes.revisarEsperaCC(e.clienteId, e.id!))
        } catch (err) {
          error = textoFallo(err)
        }
        await mirarEspera(e)
      })
    },

    /** El comprobante sale solo si se pide. */
    async imprimir(): Promise<void> {
      if (hecha === null || impresion === 'imprimiendo' || impresion === 'impreso') return
      impresion = 'imprimiendo'
      try {
        await clientes.imprimirPago(hecha.clienteId, hecha.pagoId)
        impresion = 'impreso'
      } catch {
        impresion = 'fallo'
      }
    },
  }
}

export type DeudaCelular = ReturnType<typeof crearDeuda>
