// Avisos de salud en pantalla (RF-75; T-PC4-04). Puro: sin DOM ni red. Decisiones del Dueño: en la caja las
// facturas trabadas no van (ya está el chip «sin facturar»); en el Cierre Z sí. Siempre una línea con el primero
// de la API (el más grave) y «Ver los N» para la lista.
import type { Aviso, NivelAviso } from './saludApi'

/** El turno sin cerrar aparece recién al otro día: tiene su propia ✕, porque la del turno pudo ser por otro aviso. */
export const TURNO_SIN_CERRAR = 'TURNO_SIN_CERRAR'

/** La hora sin confirmar aparece al prender la PC, quizá a mitad del turno: su ✕ vale hasta el próximo arranque y no se guarda. */
export const RELOJ_SIN_CONFIRMAR = 'RELOJ_SIN_CONFIRMAR'

/** Lo que falta cargar para el tope (ADR 0112), la comisión distinta de la cargada (RF-75, RN-26) y los lotes de tarjeta sin controlar (RN-22): se resuelven en «Hoy» y no salen ni en la caja ni en el Cierre Z. */
const SOLO_EN_HOY = ['TOPE_SIN_CARGAR', 'FACTURADO_AFUERA_SIN_CARGAR', 'COMISION_DISTINTA', 'LOTES_SIN_CONTROLAR']
/** En el Cierre Z tampoco van el turno sin cerrar (ya se está cerrando) ni la hora sin confirmar (no la arregla el cierre). */
const FUERA_DEL_CIERRE = new Set([TURNO_SIN_CERRAR, RELOJ_SIN_CONFIRMAR, ...SOLO_EN_HOY])
/** En la caja tampoco van las facturas trabadas: tienen su chip. */
const FUERA_DE_CAJA = new Set(['PENDIENTE_CAE', ...SOLO_EN_HOY])

/** Los avisos de la banda de la caja: sin los de FUERA_DE_CAJA, en el orden de la API. */
export function avisosParaCaja(avisos: readonly Aviso[]): Aviso[] {
  return avisos.filter((a) => !FUERA_DE_CAJA.has(a.codigo))
}

/** Los avisos del Cierre Z: con las facturas trabadas, sin los de FUERA_DEL_CIERRE. */
export function avisosParaCierre(avisos: readonly Aviso[]): Aviso[] {
  return avisos.filter((a) => !FUERA_DEL_CIERRE.has(a.codigo))
}

/** El aviso que se ve en la línea (el primero de la API, el más grave), o null. */
export function principal(avisos: readonly Aviso[]): Aviso | null {
  return avisos[0] ?? null
}

const FACTURAS = new Set(['PENDIENTE_CAE', 'FACTURA_RECHAZADA'])

/** La línea de «Para revisar» del Z (Z-Cierre-Z): los dos primeros avisos en negrita y qué está bien, o cuántos faltan. */
export function lineaAvisosCierre(avisos: readonly Aviso[]): { titulo: string; detalle: string } | null {
  const a = avisos[0]
  if (a === undefined) return null
  const b = avisos[1]
  let titulo = a.texto
  if (b !== undefined) {
    const segundo = b.texto.replace(/^(El|La|Los|Las|Hay|Falta|Faltan|Queda|Toca)\b/, (m) => m.toLowerCase())
    titulo = `${a.texto.replace(/\.$/, '')} y ${segundo}`
  }
  if (avisos.length > 2) {
    const n = avisos.length - 2
    return { titulo, detalle: n === 1 ? 'Y 1 aviso más.' : `Y ${n} avisos más.` }
  }
  const disco = !avisos.some((x) => x.codigo === 'DISCO_CASI_LLENO')
  const facturas = !avisos.some((x) => FACTURAS.has(x.codigo))
  const detalle = disco && facturas ? 'El disco y las facturas están bien.' : disco ? 'El disco está bien.' : facturas ? 'Las facturas están bien.' : ''
  return { titulo, detalle }
}

/** «Ver los N» desde 2 avisos; con 1 o ninguno, null (no hay lista que abrir). */
export function textoVerLos(cantidad: number): string | null {
  return Number.isSafeInteger(cantidad) && cantidad >= 2 ? `Ver los ${cantidad}` : null
}

/** Clave de localStorage del descarte de la banda: por turno, vuelve en el próximo. */
export function claveDescarteSalud(turnoId: number): string {
  return `pos.salud.descarte.${turnoId}`
}

export function claveDescarteTurnoSinCerrar(turnoId: number): string {
  return `${claveDescarteSalud(turnoId)}.sin-cerrar`
}

export function iconoNivel(nivel: NivelAviso): string {
  return nivel === 'grave' ? '✕' : '!'
}
