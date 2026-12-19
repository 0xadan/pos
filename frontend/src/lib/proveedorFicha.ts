// Ficha de proveedor (T-DIS-21): el selector segmentado de «Cómo pasa los precios» sobre el mismo EstadoCosto del
// resto de la app (RF-92). Solo presentación: «Ya incluidos» = precio final; «+ IVA 21 %» y «+ IVA 10,5 %» = falta
// sumar con ese IVA; «Otros %» se suma aparte (con otros y sin IVA, el modo es «falta sumar» con IVA 0).
import type { Compra } from './comprasApi'
import { otrosPbDeTexto, type EstadoCosto } from './costoImpuestos'

export type SegmentoImpuestos = 'incluidos' | 'iva21' | 'iva105'

export const SEGMENTOS_IMPUESTOS: readonly { id: SegmentoImpuestos; texto: string }[] = [
  { id: 'incluidos', texto: 'Ya incluidos' },
  { id: 'iva21', texto: '+ IVA 21 %' },
  { id: 'iva105', texto: '+ IVA 10,5 %' },
]

/** Segmento marcado; null si el IVA es «Sin IVA» (solo otros impuestos). */
export function segmentoDe(e: EstadoCosto): SegmentoImpuestos | null {
  if (e.modo === 'FINAL') return 'incluidos'
  if (e.ivaPb === 2100) return 'iva21'
  if (e.ivaPb === 1050) return 'iva105'
  return null
}

export function elegirSegmento(e: EstadoCosto, s: SegmentoImpuestos): EstadoCosto {
  if (s === 'incluidos') return { ...e, modo: 'FINAL', otros: '0' }
  return { ...e, modo: 'SUMAR', ivaPb: s === 'iva21' ? 2100 : 1050 }
}

/** Tipear «Otros %» con «Ya incluidos» marcado pasa a «falta sumar» sin IVA; dejarlo en 0 no cambia nada. */
export function escribirOtros(e: EstadoCosto, texto: string): EstadoCosto {
  if (e.modo === 'FINAL' && otrosPbDeTexto(texto) !== 0) return { ...e, modo: 'SUMAR', ivaPb: 0, otros: texto }
  return { ...e, otros: texto }
}

/** Las últimas `n` compras (más nuevas primero), para la tarjeta de la ficha. */
export function ultimasCompras(compras: readonly Compra[], n = 10): Compra[] {
  return [...compras].sort((a, b) => (a.fecha === b.fecha ? b.id - a.id : a.fecha < b.fecha ? 1 : -1)).slice(0, n)
}

/** «2026-12-15» → «15/12/26». */
export function fechaCorta(fecha: string): string {
  const [a, m, d] = fecha.split('-')
  return `${d}/${m}/${(a ?? '').slice(2)}`
}

/** Subruta de `#/compras/proveedores/<…>`: la ficha de uno, el alta o nada (la lista). */
export function fichaProveedorDeRuta(partes: readonly string[]): 'nuevo' | number | null {
  if (partes[0] !== 'proveedores' || partes.length !== 2) return null
  const p = partes[1]
  if (p === 'nuevo') return 'nuevo'
  if (p === undefined || !/^[0-9]{1,15}$/.test(p)) return null
  const n = Number(p)
  return n > 0 ? n : null
}
