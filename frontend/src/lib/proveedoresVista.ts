// Lista y panel de Proveedores (lienzo 00f4: ProvListaPanel, ProvFichaPanel). Puro, sin DOM.
import { formatearPantalla } from './dinero'
import type { PagoPendiente } from './agendaApi'
import type { FichaProveedor, ProductoDeProveedor } from './proveedores'

export type ChipProveedores = 'todos' | 'por-pagar' | 'bajas'

export const CHIPS_PROVEEDORES: readonly { id: ChipProveedores; texto: string }[] = [
  { id: 'todos', texto: 'Todos' },
  { id: 'por-pagar', texto: 'Por pagar' },
  { id: 'bajas', texto: 'Dados de baja' },
]

export interface DeudaProveedor {
  /** La peor situación de los pagos pendientes: vencido, vence hoy o vence mañana (null: nada urgente). */
  situacion: 'VENCIDO' | 'VENCE_HOY' | 'VENCE_MANANA' | null
  /** Suma de los pagos pendientes en esa situación. */
  urgenteCentavos: number
  /** Suma de todos los pagos pendientes. */
  pendienteCentavos: number
  /** Cantidad de pagos pendientes. */
  cantidad: number
  /** De esos, cuántos están vencidos y cuántos no vienen de una compra. */
  vencidos: number
  aMano: number
}

const ORDEN = { VENCIDO: 0, VENCE_HOY: 1, VENCE_MANANA: 2 } as const

/** Lo que se le debe a cada proveedor (pagos PENDIENTES de la agenda, RF-43). */
export function deudasPorProveedor(pagos: readonly PagoPendiente[]): Map<number, DeudaProveedor> {
  const r = new Map<number, DeudaProveedor>()
  for (const p of pagos) {
    if (p.estado !== 'PENDIENTE') continue
    const d = r.get(p.proveedorId) ?? { situacion: null, urgenteCentavos: 0, pendienteCentavos: 0, cantidad: 0, vencidos: 0, aMano: 0 }
    d.pendienteCentavos += p.montoCentavos
    d.cantidad += 1
    if (p.situacion === 'VENCIDO') d.vencidos += 1
    if (p.compraId === null) d.aMano += 1
    const s = p.situacion === 'VENCIDO' || p.situacion === 'VENCE_HOY' || p.situacion === 'VENCE_MANANA' ? p.situacion : null
    if (s !== null && (d.situacion === null || ORDEN[s] < ORDEN[d.situacion])) {
      d.situacion = s
      d.urgenteCentavos = 0
    }
    if (s !== null && s === d.situacion) d.urgenteCentavos += p.montoCentavos
    r.set(p.proveedorId, d)
  }
  return r
}

/** El chip de la fila: «! Vencido $150.000», «! Vence hoy $62.300», «Vence mañana $84.500». Sin urgencia, vacío. */
export function chipDeuda(d: DeudaProveedor | undefined): string {
  if (!d || d.situacion === null) return ''
  const monto = formatearPantalla(d.urgenteCentavos)
  if (d.situacion === 'VENCIDO') return `! Vencido ${monto}`
  if (d.situacion === 'VENCE_HOY') return `! Vence hoy ${monto}`
  return `Vence mañana ${monto}`
}

/** Renglón de detalle de la fila: «Martes y viernes · Carlos»; sin días ni contacto, el teléfono. */
export function subProveedor(p: Pick<FichaProveedor, 'diasVisita' | 'contacto' | 'telefono'>): string {
  const partes = [p.diasVisita, p.contacto].map((t) => (t ?? '').trim()).filter((t) => t !== '')
  if (partes.length > 0) return partes.join(' · ')
  return (p.telefono ?? '').trim() || 'Sin datos de visita'
}

function sinTildes(t: string): string {
  return t.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()
}

/** Filtra la lista: el chip y el buscador (nombre o teléfono). `todos` no incluye las bajas. */
export function filtrarProveedores(lista: readonly FichaProveedor[], chip: ChipProveedores, texto: string, deudas: ReadonlyMap<number, DeudaProveedor>): FichaProveedor[] {
  const q = sinTildes(texto.trim())
  const digitos = texto.replace(/\D/g, '')
  return lista.filter((p) => {
    if (chip === 'bajas' ? p.activo : !p.activo) return false
    if (chip === 'por-pagar' && (deudas.get(p.id)?.cantidad ?? 0) === 0) return false
    if (q === '') return true
    if (sinTildes(p.nombre).includes(q)) return true
    return digitos.length >= 3 && (p.telefono ?? '').replace(/\D/g, '').includes(digitos)
  })
}

/** Subtítulo del panel de un proveedor abierto, con la deuda que tiene. */
export function subDeuda(d: DeudaProveedor | undefined): { texto: string; urgente: boolean } {
  if (!d || d.cantidad === 0) return { texto: 'Sin pagos pendientes', urgente: false }
  if (d.situacion === 'VENCIDO') return { texto: `! Le debés ${formatearPantalla(d.urgenteCentavos)} vencido · ver agenda de pagos`, urgente: true }
  if (d.situacion === 'VENCE_HOY') return { texto: `! Le debés ${formatearPantalla(d.urgenteCentavos)}, vence hoy · ver agenda de pagos`, urgente: true }
  if (d.situacion === 'VENCE_MANANA') return { texto: `Le debés ${formatearPantalla(d.urgenteCentavos)}, vence mañana · ver agenda de pagos`, urgente: true }
  return { texto: `Le debés ${formatearPantalla(d.pendienteCentavos)} · ver agenda de pagos`, urgente: false }
}

/**
 * Pedido mínimo escrito en pesos («$80.000», «80000», «80.000,50») → centavos; vacío = null; ilegible = undefined.
 * El punto solo vale como separador de miles: «80000.50» no se adivina (se leería cien veces más).
 */
export function centavosDePedidoMinimo(texto: string): number | null | undefined {
  const limpio = texto.replace(/[$\s]/g, '')
  if (limpio === '') return null
  const m = /^(\d{1,3}(?:\.\d{3})+|\d{1,10})(?:,(\d{1,2}))?$/.exec(limpio)
  if (m === null) return undefined
  const pesos = m[1].replace(/\./g, '')
  if (pesos.length > 10) return undefined
  return Number(pesos) * 100 + (m[2] === undefined ? 0 : Number(m[2].padEnd(2, '0')))
}

/** «$80.000» para el campo «Pedido mínimo» (pesos enteros); sin mínimo, vacío. */
export function textoPedidoMinimo(centavos: number | null): string {
  return centavos === null ? '' : formatearPantalla(centavos)
}

function diasEntre(desde: string, hasta: string): number | null {
  const a = Date.parse(`${desde}T00:00:00Z`)
  const b = Date.parse(`${hasta}T00:00:00Z`)
  return Number.isNaN(a) || Number.isNaN(b) ? null : Math.round((b - a) / 86_400_000)
}

/** «Cada 20 días · última hace 24 días · $890» (ficha del proveedor, «Lo que le comprás»). */
export function detalleProductoDeProveedor(p: Pick<ProductoDeProveedor, 'cadaDias' | 'ultimaCompra' | 'costoCentavos'>, hoy: string): string {
  const partes: string[] = []
  if (p.cadaDias !== null) partes.push(p.cadaDias === 1 ? 'Todos los días' : `Cada ${p.cadaDias} días`)
  const d = diasEntre(p.ultimaCompra, hoy)
  if (d !== null) partes.push(d <= 0 ? 'última hoy' : d === 1 ? 'última ayer' : `última hace ${d} días`)
  partes.push(formatearPantalla(p.costoCentavos))
  return partes.join(' · ')
}

/** «Quedan 4», «Quedan 2,5», «Queda 1», «Sin stock»; sin control de stock, «—». */
export function stockProductoDeProveedor(milesimas: number | null): string {
  if (milesimas === null) return '—'
  if (milesimas <= 0) return 'Sin stock'
  const entero = Math.trunc(milesimas / 1000)
  const resto = milesimas % 1000
  const texto = resto === 0 ? String(entero) : `${entero},${String(resto).padStart(3, '0').replace(/0+$/, '')}`
  return milesimas === 1000 ? 'Queda 1' : `Quedan ${texto}`
}
