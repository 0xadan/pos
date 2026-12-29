// Las cinco secciones de la barra. El contenido llega en T-AND1-02.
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
  return SECCIONES.find((s) => `#/${s.id}` === hash)?.id ?? 'inicio'
}
