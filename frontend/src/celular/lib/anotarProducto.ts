// «Se acabó», «Queda poco» y «Pedir etiqueta» sin conexión (RN-29): las usan las fichas y la cámara.
import { ErrorApi } from '../../lib/api'
import type { NivelFaltante } from '../../lib/faltantesApi'
import type { Anotaciones } from '../stores/anotaciones.svelte'
import { YA_SUBIO, type Avisar } from './avisos'

export type ColaDeProductos = Pick<Anotaciones, 'anotar' | 'deshacer' | 'tiene' | 'nivelAnotado'>
export type TipoDeProducto = 'FALTANTE' | 'ETIQUETA'

export const seCorto = (e: unknown): boolean => e instanceof ErrorApi && e.codigo === 'sin_conexion'

/** Devuelve cómo deshacerlo. */
export async function anotarProducto(cola: ColaDeProductos, tipo: TipoDeProducto, p: { id: number; nombre: string }, nivel?: NivelFaltante): Promise<() => Promise<boolean>> {
  const clave = await cola.anotar({ tipo, nombre: p.nombre, datos: { producto_id: p.id, ...(tipo === 'FALTANTE' && nivel === 'POCO' ? { nivel } : {}) } })
  return () => cola.deshacer(clave)
}

export function deshacerCon(avisar: Avisar, deshacer: () => Promise<boolean>): () => void {
  return () => void deshacer().then((bien) => bien || avisar(YA_SUBIO))
}
