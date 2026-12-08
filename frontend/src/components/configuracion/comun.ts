// Tipos y textos compartidos por las secciones de Configuración. T-PC1-24.
import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
import type { NombreSeccion } from '../../lib/configuracionApi'

export const GUARDADO = 'Guardado.'
export const SIN_CAMBIOS = 'No hay cambios para guardar.'

/** Pide el PIN y ejecuta; false si se canceló. */
export type PedirPin = (accion: (pin: string) => Promise<unknown>) => Promise<boolean>

/** Guarda las claves cambiadas de una sección; devuelve el mensaje ('' si se canceló). */
export type GuardarSeccion = (nombre: NombreSeccion, cambios: Record<string, unknown>) => Promise<string>

export function mensajeDe(e: unknown): string {
  return e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
}

export const CLASE_SECCION = 'mt-6 rounded-xl bg-white p-5 shadow'
export const CLASE_TITULO = 'text-xl font-bold text-slate-900'
export const CLASE_CAMPO = 'mt-1 w-full rounded-lg border border-slate-400 px-3 py-2 disabled:bg-slate-100 disabled:text-slate-500'
export const CLASE_BOTON = 'rounded-lg bg-slate-900 px-4 py-2 font-semibold text-white disabled:opacity-60'
export const CLASE_BOTON_SUAVE = 'rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-800 hover:bg-slate-50'
export const AVISO_REINICIO = 'Se aplica al reiniciar el programa.'
