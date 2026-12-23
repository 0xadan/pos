// Lo que otra pantalla deja tildado al abrir «Etiquetas» (T-DIS-18, propuesta 0061; lienzo 00f4): la ficha de un producto
// pide una etiqueta; una oferta o la selección de Ofertas piden carteles (pestaña «Carteles de oferta»); el asistente, un cartel. Es un pedido de una
// sola vez: la pantalla lo consume al montarse y queda vacío.
import { irA } from './ruta.svelte'

const pedido = $state<{ productos: number[]; ofertas: number[] }>({ productos: [], ofertas: [] })

/** Productos para tildar en «Etiquetas de góndola» (se suman a la cola y salen tildados). */
export function pedirEtiquetasDeProductos(ids: readonly number[]): void {
  pedido.productos = [...ids]
  pedido.ofertas = []
  irA('#/etiquetas')
}

/** Ofertas para tildar en «Etiquetas › Carteles de oferta» (desde Ofertas, su ficha o el asistente). */
export function pedirCartelesDeOfertas(ids: readonly number[]): void {
  pedido.ofertas = [...ids]
  pedido.productos = []
  irA('#/etiquetas/carteles')
}

/** Devuelve lo pedido y lo borra. */
export function tomarProductosPedidos(): number[] {
  const r = pedido.productos
  pedido.productos = []
  return r
}

export function tomarOfertasPedidas(): number[] {
  const r = pedido.ofertas
  pedido.ofertas = []
  return r
}
