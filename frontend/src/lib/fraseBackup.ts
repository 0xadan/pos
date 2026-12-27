// Frase del backup en Configuración (T-PC6-14 tanda 1; RNF-04, RN-21, CP-44): lógica pura, sin DOM.
// Textos de docs/tareas/T-PC6-14/diseno.md. La frase y el PIN no se guardan ni se registran acá.
import { ErrorApi } from './api'

export const TEXTO_FRASE_VACIA = 'Escribí la contraseña.'
export const TEXTO_FRASES_DISTINTAS = 'Las dos contraseñas no coinciden.'
export const TEXTO_FRASE_INVALIDA = 'Sin espacios al principio o al final y hasta 200 caracteres.'
export const AVISO_SIN_FRASE = 'Sin ella no se arma ninguna.'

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
