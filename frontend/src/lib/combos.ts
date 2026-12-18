// Combos sugeridos (RF-85, RN-25, RN-17, HU-11; T-PC5-12 tanda 1): lógica pura de la lista. Los importes llegan en
// centavos del backend y se muestran solo con `formatearPantalla`; la frecuencia llega en puntos básicos y se pasa a
// texto con aritmética entera. Nada se recalcula acá y al aceptar nunca se mandan montos.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import type { Sugerencia } from './combosApi'
import { formatearPantalla } from './dinero'

export const SIN_DATO = '—'
export const MENSAJE_VACIO_COMBOS = 'Todavía no hay combos para sugerir.'
export const MENSAJE_ERROR_COMBOS = 'No se pudieron cargar los combos sugeridos.'
export const MENSAJE_BORRADOR_CREADO = 'Borrador creado.'

/** Entero con miles con punto: 1234 → «1.234». */
export function textoMiles(n: number): string {
  if (!Number.isSafeInteger(n)) throw new RangeError(`no entero: ${n}`)
  const signo = n < 0 ? '-' : ''
  return signo + String(Math.abs(n)).replace(/\B(?=(\d{3})+(?!\d))/g, '.')
}

/**
 * Frecuencia con un decimal, entera, mitad lejos de cero sobre la décima: 2916 → «29,2 %», 0 → «0,0 %».
 * Nunca «100,0 %» si el grupo tuvo menos tickets que los disparadores: tope «99,9 %».
 */
export function textoFrecuencia(pb: number, ticketsGrupo?: number, ticketsDisparadores?: number): string {
  if (!Number.isSafeInteger(pb)) throw new RangeError(`puntos básicos no enteros: ${pb}`)
  let d = Math.floor((Math.abs(pb) + 5) / 10)
  if (d >= 1000 && ticketsGrupo !== undefined && ticketsDisparadores !== undefined && ticketsGrupo < ticketsDisparadores) d = 999
  const cuerpo = `${Math.floor(d / 10)},${d % 10} %`
  return pb < 0 ? `− ${cuerpo}` : cuerpo
}

/** «35 de 120»; con miles, «1.234 de 5.678». */
export function textoTickets(grupo: number, disparadores: number): string {
  return `${textoMiles(grupo)} de ${textoMiles(disparadores)}`
}

export function textoFrecuenciaSugerencia(s: Pick<Sugerencia, 'frecuenciaPb' | 'ticketsGrupo' | 'ticketsDisparadores'>): string {
  return textoFrecuencia(s.frecuenciaPb, s.ticketsGrupo, s.ticketsDisparadores)
}

/** «—» si no hay descuento propuesto (< 1 centavo). */
export function textoPropuesto(s: Pick<Sugerencia, 'descuentoPropuestoCentavos'>): string {
  return s.descuentoPropuestoCentavos < 1 ? SIN_DATO : formatearPantalla(s.descuentoPropuestoCentavos)
}

/** «Máximo seguro» siempre con importe («$0» sin margen). */
export function textoMaximo(s: Pick<Sugerencia, 'descuentoMaximoSeguroCentavos'>): string {
  return formatearPantalla(s.descuentoMaximoSeguroCentavos)
}

/** «Tickets · 90 días»; 90 por defecto antes de cargar. */
export function encabezadoTickets(dias?: number): string {
  return `Tickets · ${dias ?? 90} días`
}

/** Ids de disparadores ordenados + `>` + complemento: clave del `each` y de los cambios locales. */
export function claveSugerencia(s: Pick<Sugerencia, 'disparadores' | 'complemento'>): string {
  const ids = s.disparadores.map((d) => d.productoId).sort((a, b) => a - b)
  return `${ids.join(',')}>${s.complemento.productoId}`
}

export type AccionSugerencia = { tipo: 'ver'; id: number } | { tipo: 'sin-margen' } | { tipo: 'crear' }

/** Precedencia: creada acá o ya existente > solapada > sin margen > crear. */
export function accionSugerencia(s: Sugerencia, creadas: ReadonlyMap<string, number>): AccionSugerencia {
  const creada = creadas.get(claveSugerencia(s))
  if (creada !== undefined) return { tipo: 'ver', id: creada }
  if (s.ofertaExistenteId !== null) return { tipo: 'ver', id: s.ofertaExistenteId }
  if (s.solapaConOfertaId !== null) return { tipo: 'ver', id: s.solapaConOfertaId }
  if (s.descuentoPropuestoCentavos < 1 || !s.aceptable) return { tipo: 'sin-margen' }
  return { tipo: 'crear' }
}

export interface InsigniaCombo {
  tono: 'aviso' | 'neutra'
  texto: string
}

/** «Ya está en otra oferta» (solo si solapa y no hay existente) y «Costo estimado», en ese orden. Nunca la frase `aviso`. */
export function insignias(s: Sugerencia, creadas: ReadonlyMap<string, number> = new Map()): InsigniaCombo[] {
  const r: InsigniaCombo[] = []
  const creada = creadas.has(claveSugerencia(s))
  if (s.solapaConOfertaId !== null && s.ofertaExistenteId === null && !creada) r.push({ tono: 'aviso', texto: 'Ya está en otra oferta' })
  if (s.costoEstimado) r.push({ tono: 'neutra', texto: 'Costo estimado' })
  return r
}

/** Cuerpo del POST: solo ids que vinieron en la sugerencia (el servidor recalcula). */
export function cuerpoAceptar(s: Sugerencia): { disparadores: number[]; complemento_id: number } {
  return { disparadores: s.disparadores.map((d) => d.productoId), complemento_id: s.complemento.productoId }
}

/** Error del POST aceptar: `sugerencia_vencida` lleva «Actualizar»; los demás, el mensaje tal cual. */
export function errorAceptar(e: unknown): { texto: string; actualizar: boolean; codigo: string } {
  if (e instanceof ErrorApi) {
    if (e.codigo === 'sin_conexion') return { texto: MENSAJE_SIN_CONEXION, actualizar: false, codigo: e.codigo }
    if (e.estado === 409 || e.estado === 400) return { texto: e.message, actualizar: e.codigo === 'sugerencia_vencida', codigo: e.codigo }
    return { texto: MENSAJE_GENERICO, actualizar: false, codigo: e.codigo }
  }
  return { texto: MENSAJE_GENERICO, actualizar: false, codigo: 'error_interno' }
}

/** Después de sin conexión y de todo 409 se vuelve a pedir la lista en silencio (condición 5). */
export function pideRefrescar(codigo: string, estado?: number): boolean {
  return codigo === 'sin_conexion' || estado === 409
}

/** El `descuento_centavos` del borrador creado, para avisar si difiere del de la fila (condición 4). */
export function textoBorradorCreado(
  fila: Pick<Sugerencia, 'descuentoPropuestoCentavos' | 'costoEstimado'>,
  creada: { descuentoCentavos: number | null; evaluacion: { costoEstimado: boolean } },
): { texto: string; resto?: string } {
  const d = creada.descuentoCentavos
  const partes: string[] = []
  if (d !== null) partes.push(`Descuento ${formatearPantalla(d)}.`)
  if (d !== null && d !== fila.descuentoPropuestoCentavos) partes.push(`No es el de la lista (${textoPropuesto(fila)}): se recalculó.`)
  if (creada.evaluacion.costoEstimado && !fila.costoEstimado) partes.push('Pasó a costo estimado.')
  return partes.length === 0 ? { texto: MENSAJE_BORRADOR_CREADO } : { texto: MENSAJE_BORRADOR_CREADO, resto: partes.join(' ') }
}
