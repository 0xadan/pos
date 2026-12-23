// Mensaje y error de las funciones que el lienzo dibuja y el backend todavía no tiene (docs/tareas/BACKEND-PENDIENTE.md):
// cada cliente con funciones así los comparte y devuelve «Todavía no está disponible.» sin tocar la red.
import { ErrorApi } from './api'

export const MENSAJE_NO_DISPONIBLE = 'Todavía no está disponible.'

/** Texto de un error de estas llamadas (el aviso ámbar de la pantalla). */
export function mensajePendiente(e: unknown): string {
  return e instanceof ErrorApi ? e.message : MENSAJE_NO_DISPONIBLE
}
