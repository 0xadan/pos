// La espera de un cobro de deuda con QR (T-NUE-124, propuesta 0131, ADR 0128; el Point usa la misma). Una clave de solicitud
// por cobro: se repite solo si no se supo si llegó, y «Cobrar de nuevo» lleva otra. Mercado Pago lo consulta el backend;
// acá se lee cada 2 s. Al aprobarse el backend ya lo registró: no hay nada que confirmar.
import { ErrorApi, mensajeError } from '../lib/api'
import { errorAlCancelar } from '../lib/estadoVisualEspera'
import type { ResultadoCobroCC } from '../lib/clientesApi'
import { claveNueva, clasificarError } from '../lib/cobroCuentaPendiente'
import { cobroCCAbierto, type ClienteCobroIntegradoCC, type CobroIntegradoCC, type PedidoIntegradoCC } from '../lib/cobroIntegradoCC'

export const INTERVALO_COBRO_CC_MS = 2000

export type ApiCobroIntegradoCC = Pick<ClienteCobroIntegradoCC, 'ver' | 'iniciar' | 'verificar' | 'cancelar' | 'pasarAMano'>

export function crearCobroIntegradoCC(api: ApiCobroIntegradoCC, alAprobar: (c: CobroIntegradoCC, r: ResultadoCobroCC) => Promise<void> | void) {
  /** El que espera, o el que terminó sin cobrar y todavía está a la vista. */
  let cobro = $state.raw<CobroIntegradoCC | null>(null)
  /** El que se pasó a mano y Mercado Pago todavía no resolvió: se anota a mano. */
  let manual = $state.raw<CobroIntegradoCC | null>(null)
  let enviando = $state(false)
  let error = $state<string | null>(null)
  /** Lo que se dice en el formulario después de cancelar. */
  let aviso = $state<string | null>(null)
  /** El QR integrado está apagado o la cuenta no lo tiene: queda anotar a mano. */
  let sinAuto = $state(false)
  let clienteId = 0
  let clave: string | null = null
  let reloj: ReturnType<typeof setInterval> | null = null

  function detener(): void {
    if (reloj !== null) clearInterval(reloj)
    reloj = null
  }

  async function poner(c: CobroIntegradoCC, cancelado = false): Promise<void> {
    if (cobroCCAbierto(c) && !c.pasadoManual) {
      cobro = c
      reloj ??= setInterval(() => void consultar(), INTERVALO_COBRO_CC_MS)
      return
    }
    detener()
    clave = null
    cobro = null
    if (cobroCCAbierto(c)) manual = c
    else if (c.resultado !== null) await alAprobar(c, c.resultado)
    else if (cancelado && c.estado === 'Cancelado') aviso = c.mensaje
    else cobro = c
  }

  async function consultar(): Promise<void> {
    const antes = cobro
    if (antes === null || enviando) return
    try {
      const c = await api.ver(clienteId)
      if (c !== null && !enviando && cobro === antes) await poner(c)
    } catch {
      /* se vuelve a leer en el próximo turno */
    }
  }

  async function con(accion: () => Promise<void>): Promise<void> {
    if (enviando) return
    enviando = true
    error = null
    aviso = null
    try {
      await accion()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      enviando = false
    }
  }

  /** Tras un error al abrir: si el cobro quedó abierto igual (se perdió la respuesta, o lo abrió otra pantalla), se muestra. */
  async function buscarAbierto(): Promise<boolean> {
    try {
      const c = await api.ver(clienteId)
      if (c === null || !cobroCCAbierto(c)) return false
      await poner(c)
      return true
    } catch {
      return false
    }
  }

  return {
    get cobro() { return cobro },
    get esperando() { return cobro !== null && cobroCCAbierto(cobro) },
    get manual() { return manual },
    get enviando() { return enviando },
    get error() { return error },
    get aviso() { return aviso },
    get sinAuto() { return sinAuto },
    detener,
    limpiarAviso(): void {
      aviso = null
      error = null
    },
    /** Al elegir el cliente: retoma el cobro que siga abierto y lo devuelve. Uno ya terminado no se muestra. */
    async reanudar(id: number): Promise<CobroIntegradoCC | null> {
      detener()
      cobro = null
      manual = null
      error = null
      aviso = null
      clave = null
      clienteId = id
      try {
        const c = await api.ver(id)
        if (clienteId !== id || c === null || !cobroCCAbierto(c)) return null
        await poner(c)
        return c
      } catch {
        return null // sin red: queda el formulario
      }
    },
    async iniciar(id: number, p: Omit<PedidoIntegradoCC, 'claveSolicitud'>): Promise<void> {
      await con(async () => {
        clienteId = id
        clave ??= claveNueva()
        try {
          await poner(await api.iniciar(id, { ...p, claveSolicitud: clave }))
        } catch (e) {
          const incierto = clasificarError(e, true) === 'incierto'
          const codigo = e instanceof ErrorApi ? e.codigo : ''
          if (codigo === 'no_disponible') sinAuto = true
          if (!incierto) clave = null
          if ((incierto || codigo === 'cobro_en_curso' || codigo === 'clave_repetida') && (await buscarAbierto())) return
          throw e
        }
      })
    },
    async revisar(): Promise<void> {
      const c = cobro
      if (c !== null) await con(async () => poner(await api.verificar(clienteId, c.id)))
    },
    /** El backend consulta después de cancelar: si ya habían pagado, vuelve aprobado y registrado. */
    async cancelar(): Promise<void> {
      const c = cobro
      if (c === null) return
      await con(async () => poner(await api.cancelar(clienteId, c.id), true))
      if (error !== null) error = errorAlCancelar(error, 'QR')
    },
    async pasarAMano(): Promise<void> {
      const c = cobro
      if (c !== null) await con(async () => poner(await api.pasarAMano(clienteId, c.id)))
    },
    /** «Elegir otro medio»: vuelve al formulario. */
    cerrar(): void {
      if (cobro !== null && cobroCCAbierto(cobro)) return
      cobro = null
    },
  }
}
