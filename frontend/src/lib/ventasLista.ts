// Consultar ventas como el lienzo (T-DIS-04 carril D; RF-33, RF-47, HU-17). Puro, sin DOM.
// Buscador único «Número o importe»: un texto con $, coma o punto es importe; un entero busca por número Y por
// importe (dos consultas a GET /api/ventas que se unen). Importes en centavos enteros, sin float.
import type { FacturaVentaListado, VentaResumen } from './devolucionesApi'
import { MAX_IMPORTE_CENTAVOS } from './dinero'
import { nombreMedio } from './devolucionForm'

export type BusquedaVenta =
  | { tipo: 'vacia' }
  | { tipo: 'invalida' }
  | { tipo: 'buscar'; numero: number | null; totalCentavos: number | null }

function centavosDe(pesos: string, decimales: string): number | null {
  const n = BigInt(pesos) * 100n + BigInt(decimales.padEnd(2, '0'))
  if (n <= 0n || n > BigInt(MAX_IMPORTE_CENTAVOS)) return null
  return Number(n)
}

/** Interpreta el texto del buscador. «1500» → número 1500 o $1.500; «$1.500», «1.500», «1500,50» → importe. */
export function interpretarBusqueda(texto: string): BusquedaVenta {
  const t = texto.trim()
  if (t === '') return { tipo: 'vacia' }
  if (/^[0-9]{1,12}$/.test(t)) {
    const n = Number(t)
    if (n <= 0) return { tipo: 'invalida' }
    return { tipo: 'buscar', numero: n, totalCentavos: centavosDe(t, '') }
  }
  const s = t.replace(/^\$\s*/, '')
  let m = /^([0-9]{1,3}(?:\.[0-9]{3})+|[0-9]+)(?:,([0-9]{1,2}))?$/.exec(s)
  if (m) {
    const c = centavosDe(m[1].replace(/\./g, ''), m[2] ?? '')
    return c === null ? { tipo: 'invalida' } : { tipo: 'buscar', numero: null, totalCentavos: c }
  }
  // «12.5» o «12.50»: punto decimal (sin miles posibles).
  m = /^([0-9]+)\.([0-9]{1,2})$/.exec(s)
  if (m) {
    const c = centavosDe(m[1], m[2])
    return c === null ? { tipo: 'invalida' } : { tipo: 'buscar', numero: null, totalCentavos: c }
  }
  return { tipo: 'invalida' }
}

/** Une las dos listas sin repetir, de la más nueva a la más vieja (por id). */
export function unirVentas(a: readonly VentaResumen[], b: readonly VentaResumen[]): VentaResumen[] {
  const porId = new Map<number, VentaResumen>()
  for (const v of [...a, ...b]) if (!porId.has(v.id)) porId.set(v.id, v)
  return [...porId.values()].sort((x, y) => y.id - x.id)
}

/** «0087»: número de ticket con 4 dígitos como mínimo. */
export function numeroVenta(n: number): string {
  return String(n).padStart(4, '0')
}

/** «Efectivo», «Efectivo y QR», «Efectivo, QR y Tarjeta»; sin medios, «—». */
export function textoMedios(medios: readonly string[] | undefined): string {
  const n = (medios ?? []).map(nombreMedio)
  if (n.length === 0) return '—'
  if (n.length === 1) return n[0]
  return `${n.slice(0, -1).join(', ')} y ${n[n.length - 1]}`
}

export type TonoInsignia = 'gris' | 'exito' | 'info' | 'aviso' | 'error'

/** Insignia de la columna Factura: siempre ícono + texto (no solo color). */
export function insigniaFactura(f: FacturaVentaListado | undefined): { texto: string; tono: TonoInsignia } {
  switch (f) {
    case 'FACTURADA':
      return { texto: '✓ Facturada', tono: 'exito' }
    case 'EN_TRAMITE':
      return { texto: '… En trámite', tono: 'info' }
    case 'REINTENTANDO':
      return { texto: '! Reintentando', tono: 'aviso' }
    case 'CON_ERROR':
      return { texto: '✕ Con error', tono: 'error' }
    case 'RECHAZADA':
      return { texto: '✕ Rechazada', tono: 'error' }
    default:
      return { texto: 'Sin factura', tono: 'gris' }
  }
}

const INSIGNIA_OMITIDA = { texto: '! Sin facturar (omitida)', tono: 'aviso' } as const

/**
 * Insignias de la columna Factura con el aviso `factura_omitida` (algún pago quedó sin factura a propósito): sin
 * otro estado, reemplaza a «Sin factura»; con otro, va al lado.
 */
export function insigniasFactura(f: FacturaVentaListado | undefined, omitida: boolean | undefined): Array<{ texto: string; tono: TonoInsignia }> {
  if (!omitida) return [insigniaFactura(f)]
  if (f === undefined || f === 'SIN') return [{ ...INSIGNIA_OMITIDA }]
  return [insigniaFactura(f), { ...INSIGNIA_OMITIDA }]
}

/** Estado de la venta solo cuando no es la normal (no se puede devolver dos veces). */
export function insigniaEstadoVenta(estado: string): string | null {
  if (estado === 'Anulada') return 'Anulada'
  if (estado === 'DevueltaParcial') return 'Dev. parcial'
  return null
}

/** Clases de tokens por tono (las lee Tailwind de acá). */
export const CLASE_TONO: Record<TonoInsignia, string> = {
  gris: 'bg-superficie-2 text-tinta-suave',
  exito: 'bg-exito-fondo text-exito-texto',
  info: 'bg-info-fondo text-info-texto',
  aviso: 'bg-aviso-fondo text-aviso-texto',
  error: 'bg-error-fondo text-error-texto',
}

/** «3 artículos» / «1 artículo» (líneas de la venta). */
export function textoArticulos(n: number): string {
  return n === 1 ? '1 artículo' : `${n} artículos`
}

/** Número de comprobante «00001-00000412». */
export function numeroComprobante(puntoVenta: number, numero: number): string {
  return `${String(puntoVenta).padStart(5, '0')}-${String(numero).padStart(8, '0')}`
}

/** «1.283»: número de venta para pantalla (lienzo «POS desde cero»). */
export function numeroVentaCorto(n: number): string {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, '.')
}

/** «Efectivo + Transferencia»; sin medios, «—». */
export function mediosConMas(medios: readonly string[] | undefined): string {
  return (medios ?? []).map(nombreMedio).join(' + ') || '—'
}

const ZONA_VENTAS = 'America/Argentina/Buenos_Aires'
const horaCorta = new Intl.DateTimeFormat('es-AR', { timeZone: ZONA_VENTAS, hour: '2-digit', minute: '2-digit', hour12: false })
const diaISO = new Intl.DateTimeFormat('en-CA', { timeZone: ZONA_VENTAS })

export function horaVenta(fechaHora: string): string {
  return horaCorta.format(new Date(fechaHora))
}

/** «Hoy 10:35» o «21/12 10:35»; `hoy` en AAAA-MM-DD (Buenos Aires). */
export function cuandoVenta(fechaHora: string, hoy: string): string {
  const [, mes, dia] = diaISO.format(new Date(fechaHora)).split('-')
  return `${diaISO.format(new Date(fechaHora)) === hoy ? 'Hoy' : `${dia}/${mes}`} ${horaVenta(fechaHora)}`
}
