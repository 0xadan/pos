// «Esperar transferencia» del cobro de cuenta (T-NUE-45, RF-08, RF-21, ADR 0102). Una clave de solicitud por cobro sin
// resolver; la búsqueda la hace el backend y acá se consulta cada 2 s mientras `buscando`. Nunca se elige sola entre
// varias candidatas. Confirmar es idempotente (por el ID del pago): ante la duda se vuelve a tocar. Si hay un cobro igual se
// pregunta (RN-03), y si puede ser de otro pago se pide el PIN del Dueño (RN-23): T-NUE-155.
import { ErrorApi, mensajeError } from '../lib/api'
import type { ClienteClientesApi, EsperaCC, PedidoEsperaCC, ResultadoCobroCC } from '../lib/clientesApi'
import { claveNueva, clasificarError } from '../lib/cobroCuentaPendiente'
import { parecidasDe } from '../lib/transferenciaRepetida'
import { LINEA_PIN, esErrorDePin, resultadoErrorPin } from '../lib/ventanaPin'
import type { PreguntaRepetida } from './transferenciaRepetida.svelte'
import type { PedidoPin } from './ventanaPin.svelte'

export const INTERVALO_ESPERA_CC_MS = 2000

export type ApiEsperaCC = Pick<ClienteClientesApi, 'verEsperaCC' | 'iniciarEsperaCC' | 'confirmarEsperaCC' | 'cancelarEsperaCC' | 'revisarEsperaCC'>

export interface DependenciasEsperaCC {
  alAprobar: (clienteId: number, r: ResultadoCobroCC, e: EsperaCC) => Promise<void> | void
  /** «¿Es la misma transferencia?»: true si se dijo que es otra. */
  preguntar: (p: PreguntaRepetida) => Promise<boolean>
  /** Abre la ventanita del PIN (false si ya hay otra). */
  pedirPin: (p: PedidoPin) => boolean
}

export function crearEsperaCC(api: ApiEsperaCC, { alAprobar, preguntar, pedirPin }: DependenciasEsperaCC) {
  let espera = $state.raw<EsperaCC | null>(null)
  let elegida = $state<number | null>(null)
  let enviando = $state(false)
  /** Está abierta la pregunta o la ventanita del PIN: se espera a la persona, no a la red. */
  let decidiendo = $state(false)
  let error = $state<string | null>(null)
  /** La cuenta o la integración no permiten esperar: queda anotar a mano. */
  let sinAuto = $state(false)
  let clienteId = 0
  let clave: string | null = null
  let reloj: ReturnType<typeof setInterval> | null = null

  function detener(): void {
    if (reloj !== null) clearInterval(reloj)
    reloj = null
  }

  function poner(e: EsperaCC | null): void {
    if (e === null || e.estado !== 'EsperandoPago') {
      espera = null
      elegida = null
      detener()
      return
    }
    espera = e
    if (!e.candidatas.some((c) => c.id === elegida)) elegida = e.candidatas.length === 1 ? e.candidatas[0].id : null
    if (!e.buscando) detener()
    else if (reloj === null) reloj = setInterval(() => void consultar(), INTERVALO_ESPERA_CC_MS)
  }

  async function consultar(): Promise<void> {
    const antes = espera
    if (antes === null || enviando) return
    try {
      const e = await api.verEsperaCC(clienteId)
      if (espera?.id !== antes.id) return
      if (e !== null && e.estado !== 'EsperandoPago') error = e.estado === 'Aprobado' ? 'Ese cobro ya se registró.' : 'La espera se canceló.'
      poner(e)
    } catch {
      /* se vuelve a consultar en el próximo turno */
    }
  }

  async function con(accion: () => Promise<void>): Promise<void> {
    if (enviando) return
    enviando = true
    error = null
    try {
      await accion()
    } catch (e) {
      error = mensajeError(e)
      if (e instanceof ErrorApi && e.codigo === 'no_disponible') sinAuto = true
      if (clasificarError(e, true) !== 'incierto') clave = null
    } finally {
      enviando = false
    }
  }

  /** Confirma con el PIN del Dueño, que no se guarda. null si se canceló. */
  function confirmarConPin(id: number, esperaId: number, pago: number, vistas: readonly string[]): Promise<ResultadoCobroCC | null> {
    return new Promise((resolver, rechazar) => {
      const abierta = pedirPin({
        para: '',
        que: '',
        linea: LINEA_PIN.transferenciaDeOtro,
        enviar: async (pin) => {
          try {
            resolver(await api.confirmarEsperaCC(id, esperaId, pago, vistas, pin))
          } catch (e) {
            if (e instanceof ErrorApi && esErrorDePin(e.codigo)) return resultadoErrorPin(e.codigo, e.message)
            rechazar(e)
          }
          return { listo: true }
        },
        alCancelar: () => resolver(null),
      })
      if (!abierta) resolver(null)
    })
  }

  async function decide<T>(abrir: () => Promise<T>): Promise<T> {
    decidiendo = true
    try {
      return await abrir()
    } finally {
      decidiendo = false
    }
  }

  /** null si no se cobró porque así se eligió: es la misma, o se canceló el PIN. */
  async function confirmarDecidiendo(id: number, e: EsperaCC, pago: number): Promise<ResultadoCobroCC | null> {
    let vistas: string[] = []
    let conPin = false
    for (;;) {
      try {
        return await (conPin ? decide(() => confirmarConPin(id, e.id, pago, vistas)) : api.confirmarEsperaCC(id, e.id, pago, vistas))
      } catch (err) {
        const parecidas = parecidasDe(err)
        if (parecidas !== null) {
          if (!(await decide(() => preguntar({ parecidas, montoCentavos: e.montoCentavos })))) return null
          vistas = parecidas.map((p) => p.clave)
        } else if (!conPin && err instanceof ErrorApi && err.codigo === 'pin_requerido') conPin = true
        else throw err
      }
    }
  }

  return {
    get espera() { return espera },
    get elegida() { return elegida },
    get enviando() { return enviando },
    /** Hay una llamada en curso: el cobro no se puede cerrar. */
    get enviandoRed() { return enviando && !decidiendo },
    get error() { return error },
    get sinAuto() { return sinAuto },
    elegir(id: number): void {
      elegida = id
    },
    detener,
    /** Al elegir el cliente: si quedó una espera abierta, se retoma y se devuelve (null = no hay). */
    async reanudar(id: number): Promise<EsperaCC | null> {
      detener()
      espera = null
      error = null
      clave = null
      clienteId = id
      try {
        const e = await api.verEsperaCC(id)
        if (clienteId !== id) return null
        poner(e)
        return espera
      } catch {
        return null // sin red: queda el formulario
      }
    },
    async iniciar(id: number, p: Omit<PedidoEsperaCC, 'claveSolicitud'>): Promise<void> {
      await con(async () => {
        clienteId = id
        clave ??= claveNueva()
        poner(await api.iniciarEsperaCC(id, { ...p, claveSolicitud: clave }))
      })
    },
    async confirmar(): Promise<void> {
      const e = espera
      const pago = elegida
      if (e === null || pago === null) return
      await con(async () => {
        const r = await confirmarDecidiendo(clienteId, e, pago)
        if (r === null) return
        clave = null
        poner(null)
        await alAprobar(clienteId, r, e)
      })
    },
    async cancelar(): Promise<void> {
      const e = espera
      if (e === null) return
      await con(async () => {
        await api.cancelarEsperaCC(clienteId, e.id)
        clave = null
        poner(null)
      })
    },
    async revisar(): Promise<void> {
      const e = espera
      if (e === null) return
      await con(async () => poner(await api.revisarEsperaCC(clienteId, e.id)))
    },
    /** «Ya pagó: cargar a mano»: se deja de mirar; el cobro a mano cancela la espera en el backend. */
    dejar(): void {
      detener()
      espera = null
      elegida = null
      clave = null
    },
  }
}
