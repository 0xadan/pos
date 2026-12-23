// Pagos por transferencia cuya factura espera que se elija a cuál de varias transferencias iguales corresponde
// (RN-23.3, ADR 0084).
import type { Api } from './api'

export interface TransferenciaCandidata {
  id: number
  operacionId: string
  fechaPago: string
  /** Qué pasa con su factura, para el texto de la opción. */
  factura: string
}

export interface TransferenciaAElegir {
  pagoId: number
  numeroTicket: number | null
  cliente: string
  cuentaNombre: string
  montoCentavos: number
  creado: string
  candidatos: TransferenciaCandidata[]
}

interface CandidataJSON {
  id: number
  operacion_id: string
  fecha_pago: string
  estado: string
  comprobante: { estado: string } | null
}

function textoFactura(c: CandidataJSON): string {
  switch (c.comprobante?.estado) {
    case 'Descartado':
      return 'su factura se descartó: no se hace otra'
    case 'AnuladaConNC':
      return 'su factura se anuló con nota de crédito: no se hace otra'
    case undefined:
      return c.estado === 'AFacturar' ? 'su factura está por salir' : 'todavía sin factura'
    default:
      return 'ya tiene factura'
  }
}

interface ListadoJSON {
  transferencias:
    | {
        pago_id: number
        numero_ticket: number | null
        cliente: string
        cuenta_nombre: string
        monto_centavos: number
        creado: string
        candidatos: CandidataJSON[] | null
      }[]
    | null
}

export async function listarTransferenciasAElegir(api: Api): Promise<TransferenciaAElegir[]> {
  const r = await api.pedir<ListadoJSON>('GET', '/api/transferencias-a-elegir')
  return (r.transferencias ?? []).map((t) => ({
    pagoId: t.pago_id,
    numeroTicket: t.numero_ticket,
    cliente: t.cliente,
    cuentaNombre: t.cuenta_nombre,
    montoCentavos: t.monto_centavos,
    creado: t.creado,
    candidatos: (t.candidatos ?? []).map((c) => ({ id: c.id, operacionId: c.operacion_id, fechaPago: c.fecha_pago, factura: textoFactura(c) })),
  }))
}

/** `cobroId` null = «Ninguna de estas»: el pago se factura aparte. */
export async function elegirTransferencia(api: Api, pagoId: number, cobroId: number | null): Promise<void> {
  await api.pedir('POST', `/api/transferencias-a-elegir/${pagoId}`, cobroId === null ? { ninguna: true } : { cobro_id: cobroId })
}

export function tituloTransferencia(t: TransferenciaAElegir): string {
  if (t.numeroTicket !== null) return `Ticket ${t.numeroTicket}`
  return t.cliente === '' ? 'Pago de cuenta' : `Pago de cuenta de ${t.cliente}`
}
