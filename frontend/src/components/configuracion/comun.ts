// Tipos y textos compartidos por las secciones de Configuración. T-PC1-24.
// Rediseño «desde cero» (T-CERO-09): las clases usan los tokens de la base; el PIN pide su motivo.
import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
import type { NombreSeccion } from '../../lib/configuracionApi'
import type { MotivoPin } from '../../lib/pinGestion'

export type { MotivoPin }

export const GUARDADO = 'Guardado.'
export const SIN_CAMBIOS = 'No hay cambios para guardar.'

/** Pide el PIN y ejecuta; false si se canceló. `motivo`: para qué es (por defecto «Para guardar» / «los cambios»). */
/** Pregunta previa de una acción que no se deshace: con el Dueño ya verificado no aparece la ventana del PIN. */
export interface ConfirmarAccion {
  titulo: string
  texto: string
  boton: string
  peligro?: boolean
}

/** `siempre`: el backend exige el PIN aunque el Dueño esté verificado (p. ej. abrir el cajón). */
export type PedirPin = (accion: (pin: string) => Promise<unknown>, motivo?: MotivoPin, confirmar?: ConfirmarAccion, siempre?: boolean) => Promise<boolean>

/** Guarda las claves cambiadas de una sección; devuelve el mensaje ('' si se canceló). */
export type GuardarSeccion = (nombre: NombreSeccion, cambios: Record<string, unknown>) => Promise<string>

/** Una parte de una sección a guardar (`flags`, `atajos`…) con las claves que cambia. */
export interface ParteGuardado {
  nombre: NombreSeccion
  cambios: Record<string, unknown>
}

/** Guarda varias partes con un solo PIN, en orden: si una falla, las siguientes no se mandan y el error sale. T-DIS-19. */
export type GuardarVarias = (partes: ParteGuardado[]) => Promise<string>

/** Lo que Atajos le pide a la tarjeta de llaves que lo acompaña en «Caja y teclas» para guardar todo junto. */
export interface Acompanante {
  /** Hay algo sin guardar (para prender «Guardar»). */
  hayCambios?(): boolean
  /** Valida y devuelve lo que cambia; `'invalido'` si algo no está bien (el aviso queda en su tarjeta). */
  preparar(): ParteGuardado | 'invalido'
  /** Qué hay que revisar después de un `'invalido'`, nombrando el dato («Revisá el monto de «Aviso de retiro».»). */
  revisar(): string
  /** Muestra el resultado del guardado compartido. */
  terminar(estado: string, error: string): void
}

export function mensajeDe(e: unknown): string {
  return e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
}

/** Tarjeta blanca de la sección. */
export const CLASE_SECCION = 'flex flex-col gap-2.5 rounded-bloque border border-linea bg-superficie p-3'
/** h2 de sección. */
export const CLASE_TITULO = 'm-0 text-panel font-extrabold text-tinta'
/** Campo suelto (lo que no usa la pieza `Campo` de la base). */
export const CLASE_CAMPO = 'mt-0.75 h-8.5 w-full rounded-control border border-borde-control bg-superficie px-2.5 text-control font-medium'
/** Primario. */
export const CLASE_BOTON = 'h-9 cursor-pointer rounded-control border border-azul bg-azul px-3 text-control font-semibold text-white disabled:cursor-default disabled:opacity-45'
/** Botón chico de fila o tarjeta. */
export const CLASE_BOTON_SUAVE = 'h-7.5 cursor-pointer rounded-control border border-borde-control bg-superficie px-3 text-control font-semibold disabled:cursor-default disabled:opacity-45'
export const AVISO_REINICIO = 'Se aplica al reiniciar el programa.'

/** Confirmación de «Quitar Mercado Pago» (lista de cuentas y ventana de conexión). */
export function confirmarQuitarMP(nombre: string): ConfirmarAccion {
  return { titulo: `¿Quitar Mercado Pago de ${nombre}?`, texto: 'La cuenta deja de cobrar con QR, Point y transferencias automáticas. Para volver a usarla hay que conectarla de nuevo.', boton: 'Quitar Mercado Pago', peligro: true }
}
