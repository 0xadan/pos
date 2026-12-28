// Búsqueda por nombre en la cola de etiquetas (T-DIS-14, RF-15, RF-87). El campo «Sumar» acepta nombre o código:
// con letras busca como la caja (la misma búsqueda tolerante y con sinónimos, por el consultor que no pide turno);
// con solo dígitos es un código y Enter lo suma como siempre (y el lector, RN-15, no pasa por acá).
import type { FilaBusqueda } from './busqueda'
import { formatearPantalla, precioElKilo } from './dinero'

/** Hay al menos una letra: es un nombre, no un código. */
export function esBusquedaPorNombre(texto: string): boolean {
  return /\p{L}/u.test(texto)
}

/** Precio que se muestra en el resultado: el del kilo en los pesables. */
export function precioResultado(f: FilaBusqueda): string {
  if (f.tipo === 'PESABLE') return f.precioKgCentavos != null ? precioElKilo(f.precioKgCentavos) : 'Sin precio'
  return f.precioVentaCentavos != null ? formatearPantalla(f.precioVentaCentavos) : 'Sin precio'
}
