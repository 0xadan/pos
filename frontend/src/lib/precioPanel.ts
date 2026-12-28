// Pie de precio del botón de producto. Centavos enteros. Los fiambres se muestran cada 100 g (RF-63).
import { formatearPantalla, precioCada100g, precioElKilo } from './dinero'
import type { ProductoPanel } from './panel'
import { normalizarNombre } from './rubros'

export function piePrecio(p: Pick<ProductoPanel, 'tipo' | 'precioKgCentavos' | 'precioVentaCentavos'> & { rubroNombre?: string }): string {
  if (p.tipo === 'PESABLE') {
    if (p.precioKgCentavos === null || p.precioKgCentavos <= 0) return 'Sin precio por kilo'
    if (p.rubroNombre !== undefined && normalizarNombre(p.rubroNombre) === 'fiambreria') return `${formatearPantalla(precioCada100g(p.precioKgCentavos))} los 100 g`
    return precioElKilo(p.precioKgCentavos)
  }
  if (p.tipo === 'PRECIO_LIBRE') return 'Importe libre'
  return p.precioVentaCentavos !== null ? formatearPantalla(p.precioVentaCentavos) : ''
}
