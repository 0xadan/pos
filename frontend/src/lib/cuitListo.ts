// RF-10 (auditoría U-090): ¿hay algún CUIT listo para facturar el ticket abierto? Lo dice la aptitud del backend
// (GET /api/caja/ticket/aptitud-cobro). Ante la duda no se apaga nada: el backend rechaza igual.
import type { Api } from './api'

export async function sinCuitListo(api: Api): Promise<boolean> {
  try {
    const r = await api.pedir<{ cuits?: unknown[] | null }>('GET', '/api/caja/ticket/aptitud-cobro')
    return Array.isArray(r.cuits) && r.cuits.length === 0
  } catch {
    return false
  }
}
