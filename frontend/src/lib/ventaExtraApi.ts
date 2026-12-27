// Funciones nuevas de la caja sobre la venta en curso (rediseño «desde cero»): nota en el ticket (N3) y
// seña (RF-02). Contrato en BACKEND-PENDIENTE.md (N3); sin reintentos.
import type { Api } from './api'
import { mapearVenta, type VentaJSON, type VentaTicket } from './ticket'

export interface ClienteVentaExtra {
  /** PUT /api/ventas/{id}/nota (hasta 120 letras; vacía la borra). */
  guardarNota(ventaId: number, nota: string): Promise<VentaTicket>
  /** PUT /api/ventas/{id}/sena (hasta 30 letras; vacía la quita): el ticket abierto o uno en espera (RF-02). */
  guardarSena(ventaId: number, sena: string): Promise<VentaTicket>
}

export const MAX_NOTA_TICKET = 120
export const MAX_SENA_TICKET = 30

export function crearClienteVentaExtra(api: Api): ClienteVentaExtra {
  return {
    async guardarNota(ventaId, nota) {
      return mapearVenta((await api.pedir<{ venta: VentaJSON }>('PUT', `/api/ventas/${ventaId}/nota`, { nota })).venta)
    },
    async guardarSena(ventaId, sena) {
      return mapearVenta((await api.pedir<{ venta: VentaJSON }>('PUT', `/api/ventas/${ventaId}/sena`, { sena })).venta)
    },
  }
}
