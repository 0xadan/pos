// Tipos y textos compartidos por las secciones de Configuración. T-PC1-24.
// T-DIS-06 tanda 0: las clases pasan a los tokens y piezas de gestión (app.css, guía §3); el PIN pide su motivo.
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

export type PedirPin = (accion: (pin: string) => Promise<unknown>, motivo?: MotivoPin, confirmar?: ConfirmarAccion) => Promise<boolean>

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
  /** Valida y devuelve lo que cambia; `'invalido'` si algo no está bien (el aviso queda en su tarjeta). */
  preparar(): ParteGuardado | 'invalido'
  /** Muestra el resultado del guardado compartido. */
  terminar(estado: string, error: string): void
}

export function mensajeDe(e: unknown): string {
  return e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
}

/** Tarjeta blanca de la sección (relleno 20, separación 14, radio 12, borde; sin sombra). */
export const CLASE_SECCION = 'tarjeta-gestion'
/** h2 de sección: 20/700. */
export const CLASE_TITULO = 'm-0 text-[1.25em] leading-[normal] font-bold text-tinta'
/** Campo de 52 (17 px, borde fuerte, foco azul con halo), 6 px bajo su etiqueta. */
export const CLASE_CAMPO = 'campo-gestion mt-[0.3529em]'
/** Primario de gestión: 48, negro, 15/700. */
export const CLASE_BOTON = 'boton-gestion-primario'
/** Botón chico de fila o tarjeta: 44, blanco con borde, 14/600. */
export const CLASE_BOTON_SUAVE = 'boton-fila'
export const AVISO_REINICIO = 'Se aplica al reiniciar el programa.'

/** Confirmación de «Quitar Mercado Pago» (lista de cuentas y ventana de conexión). */
export function confirmarQuitarMP(nombre: string): ConfirmarAccion {
  return { titulo: `¿Quitar Mercado Pago de ${nombre}?`, texto: 'La cuenta deja de cobrar con QR, Point y transferencias automáticas. Para volver a usarla hay que conectarla de nuevo.', boton: 'Quitar Mercado Pago', peligro: true }
}
