// Cliente HTTP del visor del cliente (RF-52): GET /api/visor/ticket. 404 `visor_apagado` = flag apagado
// (RNF-10). T-PC5-05.
import { ErrorApi, type Api } from './api'
import { ticketDeJSON, type VisorTicket } from './visor'

export type RespuestaVisor = { apagado: false; ticket: VisorTicket } | { apagado: true }

export async function leerTicketVisor(api: Api): Promise<RespuestaVisor> {
  try {
    const r = await api.pedir<unknown>('GET', '/api/visor/ticket')
    return { apagado: false, ticket: ticketDeJSON(r) }
  } catch (e) {
    if (e instanceof ErrorApi && e.estado === 404 && e.codigo === 'visor_apagado') return { apagado: true }
    throw e
  }
}
