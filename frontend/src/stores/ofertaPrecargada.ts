// Una oferta nueva con algo ya puesto: la piden «Armar oferta» (Hoy, propuesta 0143; un grupo de precio, 0146) y
// «Repetir» (una terminada, 0146), y la toma la ficha al abrirse.
export type OfertaPrecargada =
  | {
      productoId: number
      /** Último día de la oferta, «AAAA-MM-DD»; sin la clave queda para completar. */
      hasta?: string
      /** Para todo su grupo de precio, si tiene más de un producto. */
      todoElGrupo?: boolean
    }
  | { repetirId: number }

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
