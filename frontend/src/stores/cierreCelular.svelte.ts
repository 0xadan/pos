// Cierre Z trabado por un celular (RF-20, RF-33, RN-21; T-AND1-02, láminas Z-Cierre-celular-*): la lista de lo que
// traba el cierre y la cancelación desde la PC. El cobro y la venta se cancelan en un solo pedido (ajuste 17); el
// backend consulta a Mercado Pago antes de tocar nada. Mientras la ventana está abierta, la lista se vuelve a pedir.
import { ErrorApi, mensajeError, type Api } from '../lib/api'
import { motivoCancelacion, type MotivoCancelar } from '../lib/cancelarTicket'

export interface TicketTrabado {
  ventaId: number
  dispositivo: string
  esCelular: boolean
  estado: string
  productos: number
  totalCentavos: number
  /** `medio` y `montoCentavos` vienen solo con un cobro en espera. */
  usuario: string | null
  desde: string | null
  medio: string | null
  montoCentavos: number | null
}

export const CADA_LISTA_MS = 3000

export type VistaCierreCelular = 'lista' | 'cancelar_venta' | 'cancelar_cobro' | 'sin_respuesta' | 'pago_llego'

const texto = (v: unknown): string | null => (typeof v === 'string' && v !== '' ? v : null)
const entero = (v: unknown): number | null => (typeof v === 'number' && Number.isSafeInteger(v) ? v : null)

/** Los `tickets` del 409; lo que no se entiende se deja afuera. */
export function leerTickets(crudo: unknown): TicketTrabado[] {
  if (!Array.isArray(crudo)) return []
  return crudo.flatMap((c) => {
    if (typeof c !== 'object' || c === null) return []
    const t = c as Record<string, unknown>
    const ventaId = entero(t.venta_id)
    if (ventaId === null) return []
    return [{
      ventaId,
      dispositivo: texto(t.dispositivo_nombre) ?? 'Celular',
      esCelular: t.es_celular === true,
      estado: texto(t.estado) ?? '',
      productos: entero(t.productos) ?? 0,
      totalCentavos: entero(t.total_centavos) ?? 0,
      usuario: texto(t.usuario_nombre),
      desde: texto(t.desde),
      medio: texto(t.medio),
      montoCentavos: entero(t.monto_centavos),
    }]
  })
}

export const hayCelular = (tickets: readonly TicketTrabado[]): boolean => tickets.some((t) => t.esCelular)

export const estaCobrando = (t: TicketTrabado): boolean => t.estado === 'EsperandoPago'

export function crearCierreCelular(op: {
  api: Api
  tickets: TicketTrabado[]
  /** No queda nada que trabe el cierre. */
  alResolver: () => void
  alEnviar?: (enviando: boolean) => void
  alFallar?: () => void
}) {
  let tickets = $state(op.tickets)
  let vista = $state<VistaCierreCelular>('lista')
  let ventaId = $state<number | null>(null)
  let elegido = $state<MotivoCancelar | null>(null)
  let otro = $state('')
  let error = $state<string | null>(null)
  /** En «sin respuesta», lo que dice el servidor si no es que Mercado Pago no contesta. */
  let aviso = $state<string | null>(null)
  let enviando = $state(false)
  /** Cambia con cada cancelación: una lista pedida antes ya no vale. */
  let envios = 0
  let resuelto = false

  const actual = (): TicketTrabado | null => tickets.find((t) => t.ventaId === ventaId) ?? null

  function irALista(): void {
    vista = 'lista'
    ventaId = null
    elegido = null
    otro = ''
    error = null
    aviso = null
  }

  function resolver(): void {
    if (resuelto) return
    resuelto = true
    op.alResolver()
  }

  /** El aviso de la venta se va; sin ninguno, se vuelve al cierre. */
  function sacar(): void {
    tickets = tickets.filter((t) => t.ventaId !== ventaId)
    irALista()
    if (tickets.length === 0) resolver()
  }

  async function actualizar(cortado: () => boolean): Promise<void> {
    const antes = envios
    let lista: unknown
    try {
      lista = (await op.api.pedir<{ tickets?: unknown }>('GET', '/api/caja/tickets-celular'))?.tickets
    } catch {
      return // queda lo que había
    }
    // Con «El pago llegó» a la vista, su venta ya no está en la lista: se espera a que lo cierren.
    if (cortado() || !Array.isArray(lista) || antes !== envios || enviando || vista === 'pago_llego') return
    // Sin cambios no se toca nada: rearmar la lista puede sacar el foco.
    const nuevos = leerTickets(lista)
    if (JSON.stringify(nuevos) !== JSON.stringify($state.snapshot(tickets))) tickets = nuevos
    if (tickets.length === 0) {
      irALista()
      resolver()
    } else if (ventaId !== null && actual() === null) irALista()
  }

  function cambiar(id: number, datos: Partial<TicketTrabado>): void {
    tickets = tickets.map((t) => (t.ventaId === id ? { ...t, ...datos } : t))
  }

  function marcar(v: boolean): void {
    enviando = v
    envios++
    op.alEnviar?.(v)
  }

  function fallar(mensaje: string): void {
    error = mensaje
    op.alFallar?.()
  }

  async function pedir(forzar: boolean): Promise<void> {
    const t = actual()
    if (enviando || t === null) return
    const r = motivoCancelacion(elegido, otro)
    if ('error' in r) return fallar(r.error)
    const cobro = vista !== 'cancelar_venta'
    error = null
    marcar(true)
    try {
      await op.api.pedir('POST', `/api/caja/tickets-celular/${t.ventaId}/cancelar`, {
        motivo: r.motivo,
        ...(cobro ? { cancelar_cobro: true } : {}),
        ...(forzar ? { cancelar_igual: true } : {}),
      })
      marcar(false)
      sacar()
    } catch (e) {
      marcar(false)
      const codigo = e instanceof ErrorApi ? e.codigo : ''
      if (codigo === 'venta_no_encontrada') sacar()
      else if (codigo === 'cobro_en_curso' && vista === 'cancelar_venta') {
        const d = (e as ErrorApi).detalle
        cambiar(t.ventaId, { estado: 'EsperandoPago', medio: texto(d.medio), montoCentavos: entero(d.monto_centavos) })
        vista = 'cancelar_cobro'
      } else if (codigo === 'venta_ya_cobrada') vista = 'pago_llego'
      else if (codigo === 'mp_no_contesta' || codigo === 'pago_no_coincide') {
        aviso = codigo === 'pago_no_coincide' ? mensajeError(e) : null
        vista = 'sin_respuesta'
        op.alFallar?.()
      } else fallar(mensajeError(e))
    }
  }

  return {
    /** Los celulares que no están cobrando van primero. */
    get tickets() {
      return [...tickets].sort((a, b) => Number(a.esCelular) - Number(b.esCelular) || Number(estaCobrando(a)) - Number(estaCobrando(b)))
    },
    get vista() {
      return vista
    },
    get actual() {
      return actual()
    },
    get elegido() {
      return elegido
    },
    get otro() {
      return otro
    },
    get error() {
      return error
    },
    get aviso() {
      return aviso
    },
    get enviando() {
      return enviando
    },
    /** Vuelve a pedir la lista cada 3 s, de a un pedido. Devuelve cómo cortarlo. */
    vigilar(): () => void {
      let cortado = false
      let reloj: ReturnType<typeof setTimeout> | undefined
      const programar = (): void => {
        reloj = setTimeout(async () => {
          await actualizar(() => cortado)
          if (!cortado && !resuelto) programar()
        }, CADA_LISTA_MS)
      }
      programar()
      return () => {
        cortado = true
        clearTimeout(reloj)
      }
    },
    abrir(id: number): void {
      irALista()
      ventaId = id
      const t = actual()
      if (t !== null) vista = estaCobrando(t) ? 'cancelar_cobro' : 'cancelar_venta'
    },
    elegirMotivo(id: MotivoCancelar): void {
      if (enviando) return
      elegido = id
      error = null
    },
    escribirOtro(v: string): void {
      otro = v
      error = null
    },
    seguir(): void {
      if (vista === 'pago_llego') sacar()
    },
    /** Enter: el botón principal de la ventana. En la lista no hace nada. */
    async confirmar(): Promise<void> {
      if (vista === 'pago_llego') sacar()
      else if (vista !== 'lista') await pedir(false)
    },
    async cancelarIgual(): Promise<void> {
      if (vista === 'sin_respuesta') await pedir(true)
    },
    /** «Volver» / Esc. False en la lista: ahí cierra la ventana. */
    volver(): boolean {
      if (enviando) return true
      if (vista === 'lista') return false
      if (vista === 'pago_llego') sacar()
      else irALista()
      return true
    },
  }
}

export type ControlCierreCelular = ReturnType<typeof crearCierreCelular>
