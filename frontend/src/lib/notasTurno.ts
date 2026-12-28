// Lógica pura de las notas para el turno siguiente (T-PC4-08; RF-91, CP-72). Sin DOM ni stores.
import type { NotaTurno } from './notasTurnoApi'
import { cuandoVisible } from './fechaAR'

export type { NotaTurno }

export const TOPE_NOTA = 200

/** «Hoy 10:49», «28/12 10:49» o, de otro año, «28/12/2025 10:49», en hora de Buenos Aires. */
export function cuandoNota(iso: string, ahora: Date): string {
  return cuandoVisible(new Date(iso), ahora)
}

/** «Dueño · 27/12 21:05» (pendiente) o «✓ Ana · Hoy 08:12» (hecha). */
export function pieNota(n: NotaTurno, ahora: Date): string {
  if (n.hecha && n.hechaPor !== null && n.hechaEn !== null) return `✓ ${n.hechaPor} · ${cuandoNota(n.hechaEn, ahora)}`
  return `${n.creadaPor} · ${cuandoNota(n.creadaEn, ahora)}`
}

/** Largo en code points (como utf8.RuneCountInString). */
export function largoNota(texto: string): number {
  let c = 0
  for (const _ of texto) c++
  return c
}

export function recortarAlTope(texto: string, tope: number = TOPE_NOTA): string {
  return Array.from(texto).slice(0, tope).join('')
}

export function puedeDejar(texto: string): boolean {
  return texto.trim() !== ''
}

/** Los saltos de línea pasan a espacios: la banda es de una línea. */
export function unaLinea(texto: string): string {
  return texto.replace(/\r\n|\r|\n/g, ' ')
}

/** Solo las pendientes creadas antes de la apertura del turno, en el orden recibido. */
export function notasDeLaBanda(pendientes: readonly NotaTurno[], aperturaISO: string): NotaTurno[] {
  const t = Date.parse(aperturaISO)
  return pendientes.filter((n) => Date.parse(n.creadaEn) < t)
}

export function presentacion(a: { hayBanda: boolean; cerradaConX: boolean; conCliente: boolean }): 'banda' | 'boton' | null {
  if (!a.hayBanda) return null
  return a.cerradaConX || a.conCliente ? 'boton' : 'banda'
}

export const verLasN = (n: number): string => `Ver las ${n}`
export const botonNotas = (n: number): string => (n === 1 ? '1 nota' : `${n} notas`)
export const claveCierre = (turnoId: number): string => `pos.notas.cerradas.turno=${turnoId}`
