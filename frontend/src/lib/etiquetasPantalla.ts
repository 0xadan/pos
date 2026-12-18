// Pantalla «Etiquetas y carteles» (T-DIS-18, propuesta 0061, RF-15, RF-16): pestañas con subruta
// (#/etiquetas, #/etiquetas/carteles, #/etiquetas/modelos) y textos de los botones. Puro, sin DOM.
// Permisos como los de hoy (RN-21): el Cajero solo opera la cola de etiquetas; carteles y modelos son del Dueño.
import { pestanaDe, type RolGestion } from './gestion'

export type PestanaEtiquetas = 'etiquetas' | 'carteles' | 'modelos'

export const PESTANAS_ETIQUETAS: readonly { id: PestanaEtiquetas; nombre: string }[] = [
  { id: 'etiquetas', nombre: 'Etiquetas de góndola' },
  { id: 'carteles', nombre: 'Carteles de oferta' },
  { id: 'modelos', nombre: 'Mis modelos' },
]

export function pestanasEtiquetasPara(rol: RolGestion): readonly { id: PestanaEtiquetas; nombre: string }[] {
  return rol === 'CAJERO' ? PESTANAS_ETIQUETAS.filter((p) => p.id === 'etiquetas') : PESTANAS_ETIQUETAS
}

/** Pestaña que pide la ruta; una que el rol no ve (o desconocida) entra por «Etiquetas de góndola». */
export function pestanaEtiquetasPermitida(partes: readonly string[], rol: RolGestion): PestanaEtiquetas {
  return pestanaDe(
    partes,
    pestanasEtiquetasPara(rol).map((p) => p.id),
    'etiquetas',
  )
}

/** Hash de una pestaña: la primera es la raíz de la pantalla. */
export function hrefPestanaEtiquetas(p: PestanaEtiquetas): string {
  return p === 'etiquetas' ? '#/etiquetas' : `#/etiquetas/${p}`
}

/** «Etiquetas de góndola · 5»: sin número cuando no hay nada. */
export function textoPestanaConCuenta(nombre: string, n: number): string {
  return n > 0 ? `${nombre} · ${n}` : nombre
}

export function textoElegidos(n: number): string {
  return n === 1 ? '1 elegido' : `${n} elegidos`
}

export function textoElegidasOfertas(n: number): string {
  return n === 1 ? '1 elegida' : `${n} elegidas`
}

/** Los ids de `nuevos` que ya estaban en `previos` se conservan una sola vez. */
export function sumarIds(previos: readonly number[], nuevos: readonly number[]): number[] {
  return [...previos, ...nuevos.filter((n) => !previos.includes(n))]
}
