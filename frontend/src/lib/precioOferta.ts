// Precio de oferta en la caja (RF-14, RF-30, RF-63, propuesta 0130): las consultas traen el precio normal de siempre y,
// aparte, el de la oferta de precio que rige (por unidad o por kilo). El importe final lo pone el backend.
import { formatearPantalla } from './dinero'
import type { TipoProductoPanel } from './panel'

export interface PrecioOferta {
  /** Precio de la oferta vigente, por unidad o por kilo según el tipo; null si no hay. */
  precioOfertaCentavos?: number | null
  ofertaId?: number | null
  /** Oferta por cantidad que le gana al precio de hoy (propuesta 0146). */
  porCantidad?: { cantidad: number; precioCentavos: number }
}

export interface PrecioOfertaJSON {
  precio_oferta_centavos?: number | null
  oferta_id?: number | null
  oferta_cantidad?: { oferta_id: number; cantidad: number; precio_centavos: number } | null
}

export function mapearPrecioOferta(j: PrecioOfertaJSON): PrecioOferta {
  const c = j.oferta_cantidad
  return {
    ...(typeof j.precio_oferta_centavos === 'number' ? { precioOfertaCentavos: j.precio_oferta_centavos, ofertaId: j.oferta_id ?? null } : {}),
    ...(c && Number.isSafeInteger(c.cantidad) && c.cantidad > 1 && Number.isSafeInteger(c.precio_centavos) && c.precio_centavos > 0 ? { porCantidad: { cantidad: c.cantidad, precioCentavos: c.precio_centavos } } : {}),
  }
}

/** «2 por $3.500»; null si no hay oferta por cantidad. */
export function textoPorCantidad(p: PrecioOferta): string | null {
  return p.porCantidad ? `${p.porCantidad.cantidad} por ${formatearPantalla(p.porCantidad.precioCentavos)}` : null
}

/** El mismo producto con el precio de la oferta en lugar del normal, para dibujarlo igual; null sin oferta. */
export function enOferta<T extends PrecioOferta & { tipo: TipoProductoPanel; precioKgCentavos: number | null; precioVentaCentavos: number | null }>(p: T): T | null {
  const c = p.precioOfertaCentavos ?? null
  if (c === null || c <= 0 || p.tipo === 'PRECIO_LIBRE') return null
  return p.tipo === 'PESABLE' ? { ...p, precioKgCentavos: c } : { ...p, precioVentaCentavos: c }
}
