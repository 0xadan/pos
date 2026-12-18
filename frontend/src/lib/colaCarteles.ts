// Lógica pura de las filas de «Carteles» en Alt+E (RF-16, ADR 0068; plan de pantalla T-PC6-18). Sin plata: copias,
// textos y estados vienen del backend. La hora se muestra en America/Argentina/Buenos_Aires.
import type { Cartel, EstadoCartel } from './cartelesApi'
import { textoErrorCartel } from './cartelesApi'

export const AVISO_PUDO_SALIR = 'Puede haber salido: revisá la impresora.'
export const MENSAJE_COLA_VACIA = 'No hay carteles pendientes.'
export const MENSAJE_COLA_ERROR = 'No se pudieron cargar los carteles.'

/** Códigos de 409 tras los cuales el cartel ya no se puede reintentar (solo descartar). */
const SIN_REINTENTO = ['cartel_desactualizado', 'oferta_no_imprimible']

export interface AccionesFila {
  reintentar: boolean
  descartar: boolean
}

/** Botones de la fila: solo los pendientes los llevan; tras un 409 de versión o estado, solo «Descartar». */
export function accionesFila(c: Cartel, codigoError: string | null): AccionesFila {
  if (c.estado !== 'PENDIENTE') return { reintentar: false, descartar: false }
  return { reintentar: codigoError === null || !SIN_REINTENTO.includes(codigoError), descartar: true }
}

/** «Pendientes · 3» (sin número si no hay), «Impresos», «Descartados»: solo «Pendientes» lleva cantidad. */
export function etiquetaChip(estado: EstadoCartel, pendientes: number): string {
  if (estado === 'PENDIENTE') return pendientes > 0 ? `Pendientes · ${pendientes}` : 'Pendientes'
  return estado === 'IMPRESA' ? 'Impresos' : 'Descartados'
}

const ZONA = 'America/Argentina/Buenos_Aires'

function partes(d: Date): { dia: string; hora: string } {
  const f = new Intl.DateTimeFormat('en-GB', { timeZone: ZONA, year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
  const p = Object.fromEntries(f.formatToParts(d).map((x) => [x.type, x.value]))
  return { dia: `${p.year}-${p.month}-${p.day}`, hora: `${p.hour}:${p.minute}` }
}

/** «hoy 10:42», «ayer 18:32» u «12/12 11:05», con el día y la hora de Buenos Aires. */
export function textoFechaFila(iso: string, ahora: Date = new Date()): string {
  const f = partes(new Date(iso))
  const hoy = partes(ahora).dia
  if (f.dia === hoy) return `hoy ${f.hora}`
  if (f.dia === partes(new Date(ahora.getTime() - 86_400_000)).dia) return `ayer ${f.hora}`
  const [, mes, dia] = f.dia.split('-')
  return `${dia}/${mes} ${f.hora}`
}

/** «2 copias · hoy 10:42»; los impresos llevan la hora de impresión, el resto la de alta. */
export function textoDetalleFila(c: Cartel, ahora: Date = new Date()): string {
  const copias = c.copias === 1 ? '1 copia' : `${c.copias} copias`
  const cuando = c.estado === 'IMPRESA' && c.impresa_en !== null ? c.impresa_en : c.created_at
  return `${copias} · ${textoFechaFila(cuando, ahora)}`
}

export const textoErrorFila = textoErrorCartel

/** «Carteles · 3» / «Etiquetas · 4» en el segmentado; sin número cuando no hay nada. */
export function textoPestana(nombre: string, n: number): string {
  return n > 0 ? `${nombre} · ${n}` : nombre
}
