// Pie de precio del botón de producto (T-DIS-07 D3). Centavos enteros; el $/100 g sale de
// precioCada100g (misma aritmética que el backend, mitad lejos de cero).
import { formatearPantalla, precioCada100g } from './dinero'
import type { ProductoPanel } from './panel'

export function piePrecio(p: Pick<ProductoPanel, 'tipo' | 'precioKgCentavos' | 'precioVentaCentavos'>): string {
  if (p.tipo === 'PESABLE') {
    if (p.precioKgCentavos === null || p.precioKgCentavos <= 0) return 'Sin precio/kg'
    return `${formatearPantalla(p.precioKgCentavos)}/kg · ${formatearPantalla(precioCada100g(p.precioKgCentavos))}/100 g`
  }
  if (p.tipo === 'PRECIO_LIBRE') return 'Importe libre'
  return p.precioVentaCentavos !== null ? formatearPantalla(p.precioVentaCentavos) : ''
}
