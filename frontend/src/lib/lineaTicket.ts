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
export function controlesLinea(it: LineaMinima): 'pasos' | 'quitar' {
  return puedeSumar(it) ? 'pasos' : 'quitar'
}
