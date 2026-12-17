// Lógica pura de las notas para el turno siguiente (T-PC4-08; RF-91, CP-72). Sin DOM ni stores.
import type { NotaTurno } from './notasTurnoApi'

export type { NotaTurno }

export const TOPE_NOTA = 200

const ZONA = 'America/Argentina/Buenos_Aires'
const formato = new Intl.DateTimeFormat('en-GB', {
  timeZone: ZONA,
  year: 'numeric',
  month: 'numeric',
  day: 'numeric',
  hour: 'numeric',
  minute: '2-digit',
  hourCycle: 'h23',
})

function partes(d: Date) {
  const p: Record<string, number> = {}
  for (const x of formato.formatToParts(d)) if (x.type !== 'literal') p[x.type] = Number(x.value)
  return { a: p.year, m: p.month, d: p.day, h: p.hour, min: p.minute }
}

/** «hoy H:MM», «ayer H:MM», «D/M H:MM» o «D/M/AAAA H:MM» (otro año), en hora de Buenos Aires. */
export function cuandoNota(iso: string, ahora: Date): string {
  const n = partes(new Date(iso))
  const h = partes(ahora)
  const hora = `${n.h}:${String(n.min).padStart(2, '0')}`
  const dias = Math.round((Date.UTC(h.a, h.m - 1, h.d) - Date.UTC(n.a, n.m - 1, n.d)) / 86_400_000)
  if (dias === 0) return `hoy ${hora}`
  if (dias === 1) return `ayer ${hora}`
  return n.a === h.a ? `${n.d}/${n.m} ${hora}` : `${n.d}/${n.m}/${n.a} ${hora}`
}

/** «Dueño · ayer 21:05» (pendiente) o «✓ Ana · hoy 8:12» (hecha). */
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
export const pendientesMenu = (n: number): string => (n <= 0 ? '' : n === 1 ? '1 pendiente' : `${n} pendientes`)
export const claveCierre = (turnoId: number): string => `pos.notas.cerradas.turno=${turnoId}`
