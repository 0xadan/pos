// Qué dice la franja: si hay conexión y de cuándo son los datos guardados (RF-24, láminas 04g).
import { horaDeInstante } from '../../lib/fechaAR'
import { cuando } from './fichaCelular'

export const COPIA_VIEJA_MS = 24 * 60 * 60 * 1000
const AL_DIA_MS = 15 * 60 * 1000

/** «hoy 08:10», «ayer 19:40», «el 22/12 10:00». */
export function momento(d: Date, ahora: Date): string {
  const iso = d.toISOString()
  return `${cuando(iso, ahora)} ${horaDeInstante(iso)}`
}
const de = (d: Date, ahora: Date): string => `de ${momento(d, ahora)}`.replace('de el ', 'del ')

export const precioDeCopia = (d: Date, ahora: Date = new Date()): string => `Precio de la copia ${de(d, ahora)}`
export const preciosDeCopia = (d: Date, ahora: Date = new Date()): string => `Precios ${de(d, ahora)}`
/** Lámina 04k. */
export const preciosDeLaCopia = (d: Date, ahora: Date = new Date()): string => `Precios de la copia ${de(d, ahora)}`

export interface TextoFranja {
  tono: 'bien' | 'sin_red' | 'aten'
  texto: string
}

export function textoFranja(estado: 'conectado' | 'sin_red', copia: Date | null, ahora: Date, que: 'datos' | 'precios' = 'datos'): TextoFranja {
  const sinRed = estado === 'sin_red'
  if (copia === null) return sinRed ? { tono: 'sin_red', texto: 'Sin conexión con el local' } : { tono: 'bien', texto: 'Conectado con el local' }
  const edad = ahora.getTime() - copia.getTime()
  if (edad > COPIA_VIEJA_MS) {
    return sinRed
      ? { tono: 'aten', texto: que === 'precios' ? `Sin conexión. Precios ${de(copia, ahora)}: pueden haber cambiado.` : `Sin conexión. Datos ${de(copia, ahora)}: los precios pueden haber cambiado.` }
      : { tono: 'aten', texto: `Conectado. Los datos guardados son ${de(copia, ahora)}.` }
  }
  if (sinRed) return { tono: 'sin_red', texto: `Sin conexión · ${que} ${de(copia, ahora)}` }
  if (edad >= AL_DIA_MS) return { tono: 'bien', texto: `Conectado · ${que} ${de(copia, ahora)}` }
  const minutos = Math.floor(Math.max(edad, 0) / 60_000)
  return { tono: 'bien', texto: minutos === 0 ? `Al día · ${que} de recién` : `Al día · ${que} de hace ${minutos} min` }
}
