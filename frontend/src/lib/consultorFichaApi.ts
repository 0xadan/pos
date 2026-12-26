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
