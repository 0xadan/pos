// Datos extra de la ficha del consultor de precios (lienzo C-Consultor): stock, grupo de precio y oferta vigente
// (GET /api/caja/consultor/{codigo}/extra, ADR 0086). `origen` es el mismo de la consulta (RN-20).
import type { Api } from './api'
import type { OrigenConsulta } from './busqueda'

export interface FichaExtraConsultor {
  /** «18» o «3,400 kg»; null si el producto no controla stock. */
  stock: string | null
  /** Nombre del grupo de precio (RF-93); null si no está en uno. */
  grupo: string | null
  /** «2 × $5.800 hasta el 31/12»; null sin oferta vigente. */
  oferta: string | null
}

export async function consultarFichaExtra(api: Api, codigo: string, origen: OrigenConsulta): Promise<FichaExtraConsultor> {
  const q = new URLSearchParams({ origen })
  const r = await api.pedir<{ stock?: string | null; grupo?: string | null; oferta?: string | null }>(
    'GET',
    `/api/caja/consultor/${encodeURIComponent(codigo)}/extra?${q}`,
  )
  return { stock: r.stock ?? null, grupo: r.grupo ?? null, oferta: r.oferta ?? null }
}

/** La oferta de una escalera trae un tramo por escalón, separados por « · »: va uno por renglón. */
export function tramosOferta(texto: string): string[] {
  return texto.split(' · ')
}

/** Renglones de la ficha: cada uno solo si hay algo que decir (auditoría U-034; propuesta 0161-3 para el grupo). */
export function renglonesFicha(e: FichaExtraConsultor): [string, string][] {
  const l: [string, string][] = []
  if (e.stock !== null) l.push(['Stock', `Quedan ${e.stock}`])
  if (e.oferta !== null) l.push(['Oferta vigente', e.oferta])
  if (e.grupo !== null) l.push(['Grupo de precio', e.grupo])
  return l
}
