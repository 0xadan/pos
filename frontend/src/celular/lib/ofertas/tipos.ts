// El ticket de una venta sin sistema (RF-95). El renglón es el mismo del lote que recibe la PC al pasar la venta
// (renglonLote en backend/internal/pos/adaptadores/http/contingencia.go).

export type TipoRenglon = 'PRODUCTO' | 'GENERICO' | 'PESABLE' | 'AJUSTE'

export interface Renglon {
  tipo: TipoRenglon
  producto_id: number | null
  oferta_id: number | null
  /** En un descuento de oferta, la posición (desde 0) del renglón que descuenta. */
  ajusta_a: number | null
  descripcion: string
  cantidad_milesimas: number
  unidades_por_pack: number
  precio_unitario_centavos: number
  importe_centavos: number
  /** Pesable cargado por importe (RN-06). */
  por_importe: boolean
}

/** Un renglón mientras se calcula: con identidad propia, para que no dependa de su posición. */
export interface Linea extends Omit<Renglon, 'ajusta_a'> {
  id: number
  ajustado: number | null
}

/** Un mensaje para quien vende: el ticket no cambió. */
export class ErrorTicket extends Error {}
