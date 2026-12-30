// Las cinco secciones de la barra.
import type { NombreIcono } from './iconos'

export const SECCIONES = [
  { id: 'inicio', texto: 'Inicio', icono: 'inicio' },
  { id: 'productos', texto: 'Productos', icono: 'caja' },
  { id: 'compras', texto: 'Compras', icono: 'carro' },
  { id: 'imprimir', texto: 'Imprimir', icono: 'imprimir' },
  { id: 'mas', texto: 'Más', icono: 'mas' },
] as const satisfies ReadonlyArray<{ id: string; texto: string; icono: NombreIcono }>

export type IdSeccion = (typeof SECCIONES)[number]['id']

export function seccionDe(hash: string): IdSeccion {
  // Ofertas y Pedidos entran por Compras (lámina 04f).
  if (/^#\/(ofertas|pedidos)(\/|$)/.test(hash)) return 'compras'
  return SECCIONES.find((s) => hash === `#/${s.id}` || hash.startsWith(`#/${s.id}/`))?.id ?? 'inicio'
}
