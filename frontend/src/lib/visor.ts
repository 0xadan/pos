// Visor del cliente (RF-52, HU-13, CP-16): lógica pura de la segunda pantalla, sin DOM. El backend arma
// lo que se ve (items, total, descuento y recargo); acá solo se decide el texto de cada fila, el aviso
// del QR y cuántas filas entran. Importes siempre en centavos enteros. T-PC5-05.
import { formatearCantidadEntera, formatearPantalla, formatearConMenos, precioElKilo } from './dinero'

export type EstadoVisor = 'vacio' | 'en_curso' | 'esperando_pago'

export interface VisorItem {
  descripcion: string
  cantidadMilesimas: number
  precioUnitarioCentavos: number
  importeCentavos: number
}

export interface VisorQR {
  ventaId: number
  /** QR, TRANSFERENCIA o POINT. */
  medio: string
  /** Alias (o CVU) mientras se espera una transferencia; si no, vacío. */
  destino: string
  montoCentavos: number
  estado: string
  venceEn: string
}

export interface VisorTicket {
  estado: EstadoVisor
  items: VisorItem[]
  totalCentavos: number
  /** ≤ 0 */
  descuentoCentavos: number
  /** ≥ 0 */
  recargoCentavos: number
  cobroQR: VisorQR | null
}

export const TICKET_VACIO: VisorTicket = {
  estado: 'vacio',
  items: [],
  totalCentavos: 0,
  descuentoCentavos: 0,
  recargoCentavos: 0,
  cobroQR: null,
}

/** Estados del cobro en que el cliente tiene que pagar (como `PENDIENTES` de lib/cobroQR). */
const QR_EN_ESPERA: ReadonlySet<string> = new Set(['Creado', 'EsperandoPago', 'Timeout'])

/** Altura mínima de una fila en em de la base de la pantalla (3em de fila × 1,5em de letra). */
const ALTO_FILA_EM = 4.5

function entero(v: unknown): number {
  return typeof v === 'number' && Number.isSafeInteger(v) ? v : 0
}

function texto(v: unknown): string {
  return typeof v === 'string' ? v : ''
}

function registro(v: unknown): Record<string, unknown> | null {
  return typeof v === 'object' && v !== null && !Array.isArray(v) ? (v as Record<string, unknown>) : null
}

function itemDeJSON(v: unknown): VisorItem | null {
  const r = registro(v)
  if (r === null) return null
  return {
    descripcion: texto(r.descripcion),
    cantidadMilesimas: entero(r.cantidad_milesimas),
    precioUnitarioCentavos: entero(r.precio_unitario_centavos),
    importeCentavos: entero(r.importe_centavos),
  }
}

/** `VisorTicket` del backend (GET y mensaje `ticket_visor`); lo malformado queda como ticket vacío. */
export function ticketDeJSON(v: unknown): VisorTicket {
  const r = registro(v)
  if (r === null) return TICKET_VACIO
  const estado: EstadoVisor = r.estado === 'en_curso' || r.estado === 'esperando_pago' ? r.estado : 'vacio'
  const items = Array.isArray(r.items) ? r.items.map(itemDeJSON).filter((i): i is VisorItem => i !== null) : []
  return {
    estado,
    items,
    totalCentavos: entero(r.total_centavos),
    descuentoCentavos: entero(r.descuento_centavos),
    recargoCentavos: entero(r.recargo_centavos),
    cobroQR: qrDeJSON(r.cobro_qr),
  }
}

/** `cobro_qr` del ticket o `datos` de `cobro_visor`; null si no es un cobro. */
export function qrDeJSON(v: unknown): VisorQR | null {
  const r = registro(v)
  if (r === null) return null
  return {
    ventaId: entero(r.venta_id),
    medio: texto(r.medio),
    destino: texto(r.destino),
    montoCentavos: entero(r.monto_centavos),
    estado: texto(r.estado),
    venceEn: texto(r.vence_en),
  }
}

const esEntera = (milesimas: number): boolean => milesimas % 1000 === 0

export interface FilaVisor {
  /** Columna de la izquierda: «1», «3». Un pesable siempre «1». */
  cantidad: string
  /** Segunda línea chica: «$1.100 c/u» o «0,250 kg × $12.000 el kilo»; null si no hace falta. */
  detalle: string | null
}

export function detalleFila(it: VisorItem): FilaVisor {
  if (!esEntera(it.cantidadMilesimas)) {
    return { cantidad: '1', detalle: `${formatearCantidadEntera(it.cantidadMilesimas)} × ${precioElKilo(it.precioUnitarioCentavos)}` }
  }
  const n = it.cantidadMilesimas / 1000
  return { cantidad: String(n), detalle: n > 1 ? `${formatearPantalla(it.precioUnitarioCentavos)} c/u` : null }
}

/** Unidades enteras suman su cantidad; un pesable cuenta 1. */
export function contarArticulos(items: readonly VisorItem[]): number {
  let n = 0
  for (const it of items) n += esEntera(it.cantidadMilesimas) ? it.cantidadMilesimas / 1000 : 1
  return n
}

export function textoArticulos(n: number): string {
  return n === 1 ? '1 artículo' : `${n} artículos`
}

export interface AvisoQR {
  icono: 'qr' | 'transferencia' | 'tarjeta'
  texto: string
  /** Alias o CVU al que hay que transferir; null si no es una transferencia o la cuenta no lo tiene cargado. */
  destino: string | null
  /** Monto del cobro, solo si no es el total del ticket (pago mixto); null si no hay que repetirlo. */
  monto: string | null
}

/** Qué tiene que hacer el cliente mientras el cobro sigue en espera (QR, transferencia o Point); null si no corresponde. */
export function avisoQR(t: VisorTicket): AvisoQR | null {
  const q = t.cobroQR
  if (q === null || !QR_EN_ESPERA.has(q.estado)) return null
  const importe = formatearPantalla(q.montoCentavos)
  if (q.medio === 'TRANSFERENCIA') {
    const destino = q.destino || null
    return { icono: 'transferencia', texto: destino === null ? `Transferí ${importe}` : `Transferí ${importe} a`, destino, monto: null }
  }
  const monto = q.montoCentavos === t.totalCentavos ? null : importe
  if (q.medio === 'POINT') return { icono: 'tarjeta', texto: 'Pasá la tarjeta', destino: null, monto }
  return { icono: 'qr', texto: 'Escaneá el QR de la caja', destino: null, monto }
}

/** `cobro_visor`: el estado ya no es de espera (Vencido, Cancelado, Rechazado, Aprobado). */
export function qrEnEspera(estado: string): boolean {
  return QR_EN_ESPERA.has(estado)
}

/** Hay algo que mostrar del ticket: ítems, un importe (solo ajustes) o un cobro QR; si no, «¡Bienvenido!». */
export function hayTicketVisible(t: VisorTicket): boolean {
  return t.items.length > 0 || t.totalCentavos !== 0 || t.cobroQR !== null
}

/** Cuántas filas enteras entran en `alturaPx` con la letra base de `basePx`; al menos 1. */
export function capacidadFilas(alturaPx: number, basePx: number, altoFilaEm: number = ALTO_FILA_EM): number {
  if (!(alturaPx > 0) || !(basePx > 0)) return 1
  return Math.max(1, Math.floor(alturaPx / (altoFilaEm * basePx)))
}

/** Las últimas `capacidad` filas (sin barra de desplazamiento). */
export function filasVisibles<T>(items: readonly T[], capacidad: number): T[] {
  const c = Math.max(1, Math.floor(capacidad))
  return items.length > c ? items.slice(items.length - c) : [...items]
}

export function textoPagaste(montoCentavos: number): string {
  return `Pagaste ${formatearPantalla(montoCentavos)}`
}

export function textoVuelto(centavos: number): string {
  return `Tu vuelto: ${formatearPantalla(centavos)}`
}

/** `venta_visor`: una venta cobrada con algo de efectivo; null si no se entiende. */
export function ventaDeJSON(datos: unknown): { pagadoCentavos: number; vueltoCentavos: number } | null {
  const d = (typeof datos === 'object' && datos !== null ? datos : {}) as Record<string, unknown>
  const { pagado_centavos: pagado, vuelto_centavos: vuelto } = d
  if (typeof pagado !== 'number' || typeof vuelto !== 'number' || !Number.isSafeInteger(pagado) || !Number.isSafeInteger(vuelto)) return null
  return { pagadoCentavos: pagado, vueltoCentavos: vuelto }
}

export function textoDescuento(centavos: number): string {
  return `Descuento ${formatearConMenos(centavos)}`
}

export function textoRecargo(centavos: number): string {
  return `Recargo ${formatearPantalla(centavos)}`
}
