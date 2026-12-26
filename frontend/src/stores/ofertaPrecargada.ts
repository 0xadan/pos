// Una oferta nueva con el producto ya puesto (propuesta 0143): la pide «Armar oferta» en Hoy y la toma la ficha al abrirse.
export interface OfertaPrecargada {
  productoId: number
  /** Último día de la oferta, «AAAA-MM-DD»: el día que vence. */
  hasta: string
}

let pedida: OfertaPrecargada | null = null

/** La deja lista; después hay que ir a «Oferta nueva». */
export function precargarOferta(o: OfertaPrecargada): void {
  pedida = o
}

/** La entrega una sola vez. */
export function tomarOfertaPrecargada(): OfertaPrecargada | null {
  const o = pedida
  pedida = null
  return o
}
