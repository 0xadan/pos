// Frase del backup en Configuración (T-PC6-14 tanda 1; RNF-04, RN-21, CP-44): lógica pura, sin DOM.
// Textos de docs/tareas/T-PC6-14/diseno.md. La frase y el PIN no se guardan ni se registran acá.
import { ErrorApi } from './api'
import type { EstadoFrase } from './backupsApi'
import type { InsigniaBackup } from './backupDrive'

export const TEXTO_FRASE_VACIA = 'Escribí la contraseña.'
export const TEXTO_FRASES_DISTINTAS = 'Las dos contraseñas no coinciden.'
export const TEXTO_FRASE_INVALIDA = 'Sin espacios al principio o al final y hasta 200 caracteres.'
export const AVISO_SIN_FRASE = 'Al cerrar el turno no se guarda ninguna copia.'
export const NOTA_ANOTALA = 'Anotala fuera de la computadora. Sin ella no se puede recuperar una copia.'
export const NOTA_FRASE_ANTERIOR = 'Las copias de antes se abren con la contraseña anterior.'
export const MOTIVO_PIN_CARGAR_FRASE = { para: '', que: 'Cargar la contraseña de las copias' } as const
export const MOTIVO_PIN_CAMBIAR_FRASE = { para: '', que: 'Cambiar la contraseña de las copias' } as const

export type CampoFrase = 'frase' | 'repetida'
export interface ErrorCampoFrase {
  campo: CampoFrase
  texto: string
}

/** Validación local, antes de abrir el PIN: vacía y distintas (la inválida la dice el backend). */
export function validarFrase(frase: string, repetida: string): ErrorCampoFrase | null {
  if (frase === '') return { campo: 'frase', texto: TEXTO_FRASE_VACIA }
  if (frase !== repetida) return { campo: 'repetida', texto: TEXTO_FRASES_DISTINTAS }
  return null
}

/** Error del backend que se dibuja bajo un campo; null si es otro (PIN, red…). */
export function errorDeFrase(e: unknown): ErrorCampoFrase | null {
  if (!(e instanceof ErrorApi)) return null
  switch (e.codigo) {
    case 'frase_vacia':
      return { campo: 'frase', texto: TEXTO_FRASE_VACIA }
    case 'frase_invalida':
      return { campo: 'frase', texto: TEXTO_FRASE_INVALIDA }
    case 'frases_distintas':
      return { campo: 'repetida', texto: TEXTO_FRASES_DISTINTAS }
    default:
      return null
  }
}

const formatoFecha = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', day: '2-digit', month: '2-digit', year: 'numeric' })

/** «15/12/2026» en Buenos Aires. */
export function fechaCargada(iso: string): string {
  return formatoFecha.format(new Date(iso))
}

export function tarjetaFrase(e: EstadoFrase): { insignia: InsigniaBackup; boton: string; detalle: string } {
  if (!e.cargada) return { insignia: { tono: 'error', texto: '✕ Sin cargar' }, boton: 'Cargar contraseña', detalle: '' }
  const detalle = e.cargadaEn === null ? '' : `Cargada el ${fechaCargada(e.cargadaEn)}`
  return { insignia: { tono: 'exito', texto: '✓ Cargada' }, boton: 'Cambiar', detalle }
}
