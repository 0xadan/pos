// El renglón «ofertas que terminan» de Hoy (RF-14, propuesta 0146). Puro, sin DOM.
import type { Oferta } from './ofertasApi'
import { venceEn, vigentes } from './ofertasVista'

export interface ResumenTerminan {
  titulo: string
  detalle: string
  /** Es una sola: el botón va derecho a su ficha. */
  unica: number | null
}

/** Las que rigen y terminan hoy o mañana: hoy primero. null si no hay ninguna. */
export function resumenTerminan(ofertas: readonly Oferta[], ahora: Date): ResumenTerminan | null {
  const de = (dia: 'hoy' | 'manana'): Oferta[] => vigentes(ofertas, ahora).filter((o) => Date.parse(o.vigenciaDesde) <= ahora.getTime() && venceEn(o, ahora) === dia)
  const hoy = de('hoy')
  const manana = de('manana')
  const n = hoy.length + manana.length
  if (n === 0) return null
  const cuando = manana.length === 0 ? 'hoy' : hoy.length === 0 ? 'mañana' : 'entre hoy y mañana'
  if (n === 1) return { titulo: `Termina ${cuando} la oferta ${[...hoy, ...manana][0].titulo}.`, detalle: 'Para que siga, cambiale la fecha «Hasta».', unica: [...hoy, ...manana][0].id }
  const mezcla = hoy.length > 0 && manana.length > 0
  const nombres = [...hoy.map((o) => `${o.titulo}${mezcla ? ' (hoy)' : ''}`), ...manana.map((o) => `${o.titulo}${mezcla ? ' (mañana)' : ''}`)]
  return { titulo: `${n} ofertas terminan ${cuando}.`, detalle: `${nombres.slice(0, 3).join(', ')}${n > 3 ? ` y ${n - 3} más` : ''}.`, unica: null }
}
