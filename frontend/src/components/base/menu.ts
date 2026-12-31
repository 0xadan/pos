// Ítem del Menú del sistema (base/Menu.svelte).
import type { NombreIcono } from './iconos'

export interface ItemMenu {
  id: string
  texto: string
  icono?: NombreIcono
  /** Enlace o acción. */
  href?: string
  onElegir?: () => void
  deshabilitado?: boolean
  peligro?: boolean
  /** Dato a la derecha del texto. */
  detalle?: string
  /** Tecla que se ve al mantener Alt. */
  atajo?: string
  /** Línea separadora antes del ítem. */
  separador?: boolean
  testid?: string
  /** Solo en la lista de un campo: dato en gris pegado al texto. */
  nota?: string
  /** Solo en la lista de un campo: es el que está en uso; lleva tilde y esta palabra. */
  marca?: string
}
