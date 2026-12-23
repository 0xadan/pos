// «Descartar» un ticket en espera (lienzo C-En-espera, función nueva N1). El backend lo anula con el motivo y
// responde 409 si tiene un cobro abierto o un pago.
// «Deshacer» usa `recuperar`: falta el backend (docs/tareas/BACKEND-PENDIENTE.md).
import type { Api } from './api'
import type { MotivoCancelar } from './cancelarTicket'

export async function descartarEnEspera(api: Api, ventaId: number, motivo: MotivoCancelar): Promise<void> {
  await api.pedir<void>('POST', `/api/ventas/${ventaId}/descartar`, { motivo })
}

export async function recuperarDescartado(api: Api, ventaId: number): Promise<void> {
  await api.pedir<void>('POST', `/api/ventas/${ventaId}/recuperar`, {})
}
