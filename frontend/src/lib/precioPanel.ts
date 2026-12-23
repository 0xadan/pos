// Pie de precio del botón de producto (T-DIS-07 D3). Centavos enteros.
import { formatearPantalla } from './dinero'
import type { ProductoPanel } from './panel'

export function piePrecio(p: Pick<ProductoPanel, 'tipo' | 'precioKgCentavos' | 'precioVentaCentavos'>): string {
  if (p.tipo === 'PESABLE') {
    if (p.precioKgCentavos === null || p.precioKgCentavos <= 0) return 'Sin precio/kg'
    // Lienzo 64be: solo el $/kg (el $/100 g queda en la etiqueta y en la ficha).
    return `${formatearPantalla(p.precioKgCentavos)}/kg`
  }
  if (p.tipo === 'PRECIO_LIBRE') return 'Importe libre'
  return p.precioVentaCentavos !== null ? formatearPantalla(p.precioVentaCentavos) : ''
}
