// Avisos de salud en pantalla (RF-75; T-PC4-04). Puro: sin DOM ni red. Decisiones del Dueño: en la caja las
// facturas trabadas no van (ya está el chip «sin facturar»); en el Cierre Z sí. Siempre una línea con el primero
// de la API (el más grave) y «Ver los N» para la lista.
import type { Aviso, NivelAviso } from './saludApi'

/** Los avisos de la banda de la caja: sin PENDIENTE_CAE, en el orden de la API. */
export function avisosParaCaja(avisos: readonly Aviso[]): Aviso[] {
  return avisos.filter((a) => a.codigo !== 'PENDIENTE_CAE')
}

/** El aviso que se ve en la línea (el primero de la API, el más grave), o null. */
export function principal(avisos: readonly Aviso[]): Aviso | null {
  return avisos[0] ?? null
}

/** «Ver los N» desde 2 avisos; con 1 o ninguno, null (no hay lista que abrir). */
export function textoVerLos(cantidad: number): string | null {
  return Number.isSafeInteger(cantidad) && cantidad >= 2 ? `Ver los ${cantidad}` : null
}

/** Clave de localStorage del descarte de la banda: por turno, vuelve en el próximo. */
export function claveDescarteSalud(turnoId: number): string {
  return `pos.salud.descarte.${turnoId}`
}

export function iconoNivel(nivel: NivelAviso): string {
  return nivel === 'grave' ? '✕' : '!'
}
