// Textos de una línea del ticket como el diseño (T-DIS-05, tanda 2). Solo presentación: los importes
// los calcula el backend; acá se arma el texto con la aritmética entera de `dinero`.
import { formatearCantidadEntera, formatearKg, formatearPantalla } from './dinero'
import type { ItemTicket } from './ticket'

type LineaMinima = Pick<ItemTicket, 'tipo' | 'cantidadMilesimas' | 'unidadesPorPack' | 'precioUnitarioCentavos' | 'productoId'>

/** Columna de cantidad como el dibujo: siempre el número («1», «3»); en pesables, kilos con tres decimales y coma («0,250»). Sin «×». */
export function cantidadVisible(it: LineaMinima): string {
  if (it.tipo === 'PESABLE') return formatearKg(it.cantidadMilesimas).replace(/ kg$/, '')
  return formatearCantidadEntera(it.cantidadMilesimas)
}

/** Segunda línea, solo cuando aporta. */
export function detalleLinea(it: LineaMinima): string {
  if (it.tipo === 'PESABLE') return `${formatearKg(it.cantidadMilesimas)} × ${formatearPantalla(it.precioUnitarioCentavos)}/kg`
  if (it.tipo === 'GENERICO') return 'Importe libre'
  const masDeUno = formatearCantidadEntera(it.cantidadMilesimas) !== '1'
  if (it.unidadesPorPack > 1) {
    return masDeUno ? `Pack de ${it.unidadesPorPack} · ${formatearPantalla(it.precioUnitarioCentavos)} c/u` : `Pack de ${it.unidadesPorPack}`
  }
  return masDeUno && it.tipo === 'PRODUCTO' ? `${formatearPantalla(it.precioUnitarioCentavos)} c/u` : ''
}

/** El «+» solo existe en productos comunes y packs (el backend lo valida igual). */
export function puedeSumar(it: LineaMinima): boolean {
  return it.tipo === 'PRODUCTO' && it.productoId !== null
}

/** T-DIS-07 (D5): el renglón elegido lleva «− cantidad +» en comunes y packs, y «Quitar» en el resto. */
export function controlesLinea(it: LineaMinima & Pick<ItemTicket, 'ofertaId'>): 'pasos' | 'quitar' | 'ninguno' {
  if (esAjusteOferta(it)) return 'ninguno'
  return puedeSumar(it) ? 'pasos' : 'quitar'
}

/** El ajuste que una oferta pone sobre su línea (RF-84): no se quita a mano. */
export function esAjusteOferta(it: Pick<ItemTicket, 'tipo' | 'ofertaId'>): boolean {
  return it.tipo === 'AJUSTE' && it.ofertaId != null
}

/**
 * La línea lleva la palabra «Oferta» (propuesta 0130): está a un precio de oferta, por unidad o por kilo. Si dos ofertas
 * se pisan, el precio de la línea es el normal y el descuento va en el ajuste que tiene encima.
 */
export function llevaOferta(it: ItemTicket, items: readonly ItemTicket[]): boolean {
  if (it.tipo === 'AJUSTE') return false
  return it.ofertaTipo === 'PRECIO' || items.some((a) => a.tipo === 'AJUSTE' && a.itemAjustadoId === it.id && a.ofertaTipo === 'PRECIO' && a.cantidadMilesimas !== 0)
}

/** Orden de dibujo: cada ajuste de oferta pegado debajo de su línea; el resto conserva su orden. Descarta el AJUSTE anulado, de cantidad 0 (AD-8). */
export function ordenarTicket(items: readonly ItemTicket[]): ItemTicket[] {
  const vivos = items.filter((i) => !(i.tipo === 'AJUSTE' && i.cantidadMilesimas === 0))
  const ids = new Set(vivos.map((i) => i.id))
  const porLinea = new Map<number, ItemTicket[]>()
  const movidos = new Set<number>()
  for (const it of vivos) {
    if (esAjusteOferta(it) && it.itemAjustadoId != null && ids.has(it.itemAjustadoId)) {
      const l = porLinea.get(it.itemAjustadoId) ?? []
      l.push(it)
      porLinea.set(it.itemAjustadoId, l)
      movidos.add(it.id)
    }
  }
  const salida: ItemTicket[] = []
  for (const it of vivos) {
    if (movidos.has(it.id)) continue
    salida.push(it, ...(porLinea.get(it.id) ?? []))
  }
  return salida
}
