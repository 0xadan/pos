// Fechas y horas en Buenos Aires, en un solo lugar (F-106). Cada función lleva el formato en el nombre: las pantallas
// hoy no muestran todas lo mismo (con o sin cero adelante, año de 2 o 4 cifras) y unificarlo lo decide el Dueño.

export const ZONA_AR = 'America/Argentina/Buenos_Aires'

// Con una fecha rota tiran (`RangeError`), como cualquier `Intl`; ver `sinTirar`.
function formato(idioma: string, opciones: Intl.DateTimeFormatOptions): (d: Date) => string {
  const f = new Intl.DateTimeFormat(idioma, { timeZone: ZONA_AR, ...opciones })
  return (d) => f.format(d)
}

/** Para donde se usaba `toLocale…String`: con una fecha rota dice «Invalid Date» en vez de tirar. */
export function sinTirar(f: (d: Date) => string): (d: Date) => string {
  return (d) => (Number.isNaN(d.getTime()) ? 'Invalid Date' : f(d))
}

const DOS = '2-digit'

/** «2026-01-05». */
export const fechaEnAR = formato('en-CA', { year: 'numeric', month: DOS, day: DOS })
const DIAS_EN_PLURAL = ['lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábados', 'domingos']
/** «Martes y jueves», de los días elegidos de una oferta (1 = lunes … 7 = domingo). */
export function textoDiasElegidos(dias: readonly number[]): string {
  const n = dias.map((d) => DIAS_EN_PLURAL[d - 1] ?? String(d))
  const t = n.length > 1 ? `${n.slice(0, -1).join(', ')} y ${n[n.length - 1]}` : (n[0] ?? '')
  return t.charAt(0).toUpperCase() + t.slice(1)
}
/** «00:05». */
export const horaAR = formato('es-AR', { hour: DOS, minute: DOS, hourCycle: 'h23' })
/** «00:05:09». */
export const horaSegundosAR = formato('es-AR', { hour: DOS, minute: DOS, second: DOS, hourCycle: 'h23' })
/** «5/1»: `es-AR` sin año no completa con cero, aunque se pida de dos cifras. */
export const fechaDM = formato('es-AR', { day: DOS, month: DOS })
/** «5/1, 00:05». */
export const fechaDMHoraComa = formato('es-AR', { day: DOS, month: DOS, hour: DOS, minute: DOS, hourCycle: 'h23' })

/** «5/1 00:05»: como la anterior, sin la coma. */
export function fechaDMHoraSinCero(d: Date): string {
  return fechaDMHoraComa(d).replace(',', '')
}

/** «05/01/2026, 00:05» (objeto `Intl`: con una fecha rota tira). */
export const fechaHoraAR = new Intl.DateTimeFormat('es-AR', {
  timeZone: ZONA_AR,
  day: DOS,
  month: DOS,
  year: 'numeric',
  hour: DOS,
  minute: DOS,
  hour12: false,
})

export interface PartesAR {
  anio: string
  mes: string
  dia: string
  hora: string
  minuto: string
}

const PARTES = new Intl.DateTimeFormat('en-CA', { timeZone: ZONA_AR, year: 'numeric', month: DOS, day: DOS, hour: DOS, minute: DOS, hourCycle: 'h23' })

/** Las partes, siempre de dos cifras (el año, de cuatro). Con una fecha rota tira. */
export function partesAR(d: Date): PartesAR {
  const p = Object.fromEntries(PARTES.formatToParts(d).map((x) => [x.type, x.value]))
  return { anio: p.year, mes: p.month, dia: p.day, hora: p.hour, minuto: p.minute }
}

/** «05/01». */
export function fechaDM2(d: Date): string {
  const p = partesAR(d)
  return `${p.dia}/${p.mes}`
}

/** «05/01/26». */
export function fechaDMA2(d: Date): string {
  const p = partesAR(d)
  return `${p.dia}/${p.mes}/${p.anio.slice(-2)}`
}

/** «05/01/2026». */
export function fechaDMA4(d: Date): string {
  const p = partesAR(d)
  return `${p.dia}/${p.mes}/${p.anio}`
}

/** «05/01 00:05». */
export function fechaDMHora(d: Date): string {
  const p = partesAR(d)
  return `${p.dia}/${p.mes} ${p.hora}:${p.minuto}`
}

/** La hora de un instante del backend; vacío si no hay o no se entiende. */
export function horaDeInstante(iso: string | null): string {
  if (!iso) return ''
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? '' : horaAR(d)
}

/** Fecha de hoy en Argentina, «AAAA-MM-DD». */
export function hoyAR(): string {
  return fechaEnAR(new Date())
}

/** «2026-12-07» → «07/12» (una fecha de calendario, sin zona). */
export function diaMesDeFecha(fecha: string): string {
  return `${fecha.slice(8, 10)}/${fecha.slice(5, 7)}`
}

/** «2026-12-07» → «07/12/2026» (una fecha de calendario, sin zona). */
export function fechaCorta(fecha: string): string {
  return fecha.split('-').reverse().join('/')
}

/**
 * El día como lo muestran todas las pantallas: «Hoy», «28/12» o, si no es de este año, «28/12/2025».
 * Un instante roto o vacío da ''.
 */
export function diaVisible(d: Date, ahora: Date = new Date()): string {
  if (Number.isNaN(d.getTime())) return ''
  if (fechaEnAR(d) === fechaEnAR(ahora)) return 'Hoy'
  return fechaEnAR(d).slice(0, 4) === fechaEnAR(ahora).slice(0, 4) ? fechaDM2(d) : fechaDMA4(d)
}

/** Día y hora: «Hoy 10:40», «28/12 10:40», «28/12/2025 10:40». */
export function cuandoVisible(d: Date, ahora: Date = new Date()): string {
  const dia = diaVisible(d, ahora)
  return dia === '' ? '' : `${dia} ${horaAR(d)}`
}

/** Si el instante es del día de hoy en Argentina. */
export function esHoyAR(d: Date, ahora: Date = new Date()): boolean {
  return !Number.isNaN(d.getTime()) && fechaEnAR(d) === fechaEnAR(ahora)
}
