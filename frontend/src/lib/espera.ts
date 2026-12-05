// Cliente HTTP y helpers puros de tickets en espera (RF-02, RF-05, RNF-03,
// RNF-09, RNF-12, RNF-15). Sin reintentos automáticos en POST. Plan T-PC1-14.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { formatearCantidadEntera, formatearKg } from './dinero'
import { mapearVenta, type ItemTicket, type VentaJSON, type VentaTicket } from './ticket'

export interface ResultadoListarEspera {
  tickets: VentaTicket[]
  cantidad: number
}

export interface ResultadoPausa {
  pausada: VentaTicket
  enEspera: number
}

export interface ResultadoRetoma {
  venta: VentaTicket
  autoPausada: VentaTicket | null
  enEspera: number
}

export interface ClienteEspera {
  listar(): Promise<ResultadoListarEspera>
  pausar(): Promise<ResultadoPausa>
  retomar(ventaId: number): Promise<ResultadoRetoma>
}

interface RespuestaListarEsperaJSON {
  tickets: VentaJSON[]
  cantidad: number
}

interface RespuestaPausarJSON {
  venta: VentaJSON | null
  pausada: VentaJSON | null
  en_espera: number
}

interface RespuestaRetomarJSON {
  venta: VentaJSON | null
  auto_pausada: VentaJSON | null
  en_espera: number
}

export function crearClienteEspera(api: Api): ClienteEspera {
  return {
    async listar() {
      const r = await api.pedir<RespuestaListarEsperaJSON>('GET', '/api/caja/espera')
      return {
        tickets: r.tickets.map(mapearVenta),
        cantidad: r.cantidad,
      }
    },

    async pausar() {
      const r = await api.pedir<RespuestaPausarJSON>('POST', '/api/caja/ticket/espera')
      if (r.pausada === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return {
        pausada: mapearVenta(r.pausada),
        enEspera: r.en_espera,
      }
    },

    async retomar(ventaId) {
      if (!Number.isSafeInteger(ventaId) || ventaId <= 0) {
        throw new ErrorApi('datos_invalidos', 'Ese ticket no es válido.', 0)
      }
      const r = await api.pedir<RespuestaRetomarJSON>('POST', `/api/caja/espera/${ventaId}/retomar`)
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return {
        venta: mapearVenta(r.venta),
        autoPausada: r.auto_pausada === null ? null : mapearVenta(r.auto_pausada),
        enEspera: r.en_espera,
      }
    },
  }
}

const FORMATO_BA = new Intl.DateTimeFormat('es-AR', {
  timeZone: 'America/Argentina/Buenos_Aires',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

interface PartesFechaBA {
  year: string
  month: string
  day: string
  hour: string
  minute: string
}

function partesBA(fecha: Date): PartesFechaBA {
  const partes = FORMATO_BA.formatToParts(fecha)
  let year = ''
  let month = ''
  let day = ''
  let hour = '00'
  let minute = '00'
  for (const p of partes) {
    if (p.type === 'year') year = p.value
    else if (p.type === 'month') month = p.value
    else if (p.type === 'day') day = p.value
    else if (p.type === 'hour') hour = p.value === '24' ? '00' : p.value
    else if (p.type === 'minute') minute = p.value
  }
  return { year, month, day, hour, minute }
}

/**
 * Formatea una fecha ISO UTC en hora de America/Argentina/Buenos_Aires:
 * "HH:mm" si corresponde al mismo día BA que `ahora`; "dd/MM HH:mm" si es de otro día.
 */
export function formatearHoraEspera(fechaHoraIso: string, ahora: Date = new Date()): string {
  const fecha = new Date(fechaHoraIso)
  if (Number.isNaN(fecha.getTime()) || Number.isNaN(ahora.getTime())) return ''
  const f = partesBA(fecha)
  const h = partesBA(ahora)
  if (f.year === h.year && f.month === h.month && f.day === h.day) {
    return `${f.hour}:${f.minute}`
  }
  return `${f.day}/${f.month} ${f.hour}:${f.minute}`
}

/**
 * Resumen corto de los ítems de un ticket en espera (sin floats, pesables en
 * "0,250 kg") truncado con "+N más".
 */
export function resumenItemsEspera(items: readonly ItemTicket[], max = 3): string {
  if (items.length === 0) return ''
  const limite = Number.isFinite(max) ? Math.max(0, Math.trunc(max)) : 3
  const visibles = items.slice(0, limite)
  const partes: string[] = []
  for (const it of visibles) {
    if (it.tipo === 'PESABLE') {
      partes.push(`${it.descripcion} (${formatearKg(it.cantidadMilesimas)})`)
    } else if (it.cantidadMilesimas !== 1000) {
      partes.push(`${formatearCantidadEntera(it.cantidadMilesimas)}× ${it.descripcion}`)
    } else {
      partes.push(it.descripcion)
    }
  }
  const restantes = items.length - visibles.length
  if (restantes > 0) {
    return partes.length > 0 ? `${partes.join(', ')}, +${restantes} más` : `+${restantes} más`
  }
  return partes.join(', ')
}
