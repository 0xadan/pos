// «Se acabó» y «Pedir etiqueta» sin conexión (RN-29): las usan las fichas y la cámara.
import { ErrorApi } from '../../lib/api'
import type { Anotaciones } from '../stores/anotaciones.svelte'
import { YA_SUBIO, type Avisar } from './avisos'

export type ColaDeProductos = Pick<Anotaciones, 'anotar' | 'deshacer' | 'tiene'>
export type TipoDeProducto = 'FALTANTE' | 'ETIQUETA'

export const seCorto = (e: unknown): boolean => e instanceof ErrorApi && e.codigo === 'sin_conexion'

/** Devuelve cómo deshacerlo. */
export async function anotarProducto(cola: ColaDeProductos, tipo: TipoDeProducto, p: { id: number; nombre: string }): Promise<() => Promise<boolean>> {
  const clave = await cola.anotar({ tipo, nombre: p.nombre, datos: { producto_id: p.id } })
  return () => cola.deshacer(clave)
}

export function deshacerCon(avisar: Avisar, deshacer: () => Promise<boolean>): () => void {
  return () => void deshacer().then((bien) => bien || avisar(YA_SUBIO))
}
