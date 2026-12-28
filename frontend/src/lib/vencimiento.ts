// Fecha de vencimiento de un producto (RF-36, propuesta 0143): un día «AAAA-MM-DD» o null. Puro, sin DOM.

import { fechaCorta } from './fechaAR'
/** La misma ventana que el backend (dominio.DiasPorVencer): vencido o vence en hasta 7 días. */
export const DIAS_POR_VENCER = 7
export const MENSAJE_FECHA_INVALIDA = 'Esa fecha de vencimiento no es válida.'
export const MENSAJE_FECHA_INCOMPLETA = 'Completá la fecha: día, mes y año.'

/** «2027-01-20» → «20/01/2027»; null = «—». */
export function fechaVence(venceEl: string | null): string {
  return venceEl === null || venceEl === '' ? '—' : fechaCorta(venceEl)
}

/** «Venció el 24/12» si ya pasó; null si no tiene fecha o todavía no venció (la insignia y el aviso de la caja). */
export function textoVencido(venceEl: string | null | undefined, hoy: string): string | null {
  const a = avisoVence(venceEl ?? null, hoy)
  return a?.vencido === true ? a.texto : null
}

/** Días desde `hoy` hasta el vencimiento; negativo si ya venció. */
export function diasHasta(venceEl: string, hoy: string): number {
  return Math.round((Date.parse(`${venceEl}T00:00:00Z`) - Date.parse(`${hoy}T00:00:00Z`)) / 86_400_000)
}

/**
 * «Venció el 20/12», «Vence hoy», «Vence mañana», «Vence el 02/01»; null si no tiene fecha o falta más de una semana.
 * `corto` va al lado del campo, donde la fecha ya se ve: «vencido», «hoy», «mañana», «en 5 días».
 */
export function avisoVence(venceEl: string | null, hoy: string): { texto: string; corto: string; vencido: boolean } | null {
  if (venceEl === null) return null
  const dias = diasHasta(venceEl, hoy)
  if (Number.isNaN(dias) || dias > DIAS_POR_VENCER) return null
  const [a, m, d] = venceEl.split('-')
  const fecha = a === hoy.slice(0, 4) || dias >= 0 ? `${d}/${m}` : `${d}/${m}/${a}`
  if (dias < 0) return { texto: `Venció el ${fecha}`, corto: 'vencido', vencido: true }
  return { texto: dias === 0 ? 'Vence hoy' : dias === 1 ? 'Vence mañana' : `Vence el ${fecha}`, corto: dias === 0 ? 'hoy' : dias === 1 ? 'mañana' : `en ${dias} días`, vencido: false }
}
