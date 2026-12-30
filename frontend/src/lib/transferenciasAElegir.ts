// Pagos anotados a mano (transferencia, QR o tarjeta; venta o cobro de cuenta) cuya factura espera que se elija con
// qué cobro recibido corresponde, o «ninguno» (RN-23.3, ADR 0084 y 0114). El candidato puede ser de otra cuenta.
import type { Api } from './api'
import { detalleCobro } from './cobrosRecibidosVista'

export interface TransferenciaCandidata {
  id: number
  operacionId: string
  fechaPago: string
  /** «Transferencia de Juan P.», «Pago con QR». */
  detalle: string
  montoCentavos: number
  /** Nombre de la cuenta si no es la del pago; vacío si es la misma. */
  otraCuenta: string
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
  /** De una venta hecha sin sistema (RN-28.5): sin candidatos todavía no apareció su cobro. */
  sinSistema: boolean
}

interface CandidataJSON {
  id: number
  operacion_id: string
  fecha_pago: string
  estado: string
  comprobante: { estado: string } | null
  tipo?: string
  medio?: string
  nombre_pagador?: string
  monto_centavos?: number
  cuenta_nombre?: string
  factura_pedida?: boolean
}

function textoFactura(c: CandidataJSON): string {
  switch (c.comprobante?.estado) {
    case 'Descartado':
      return 'Su factura se descartó: no se hace otra'
    case 'AnuladaConNC':
      return 'Factura anulada con nota de crédito'
    case undefined:
      return c.estado === 'AFacturar' || c.factura_pedida === true ? 'Factura pedida' : 'Todavía sin factura'
    default:
      return 'Ya facturada'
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
        sin_sistema?: boolean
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
    sinSistema: t.sin_sistema === true,
    candidatos: (t.candidatos ?? []).map((c) => ({
      id: c.id,
      operacionId: c.operacion_id,
      fechaPago: c.fecha_pago,
      detalle: detalleCobro({
        tipo: c.tipo === 'ENVIO_MP' || c.tipo === 'OTRO_INGRESO' ? c.tipo : 'TRANSFERENCIA_CVU',
        ...(c.medio === 'qr' || c.medio === 'point' ? { medio: c.medio } : {}),
        ...(c.nombre_pagador ? { nombrePagador: c.nombre_pagador } : {}),
      }),
      montoCentavos: c.monto_centavos ?? t.monto_centavos,
      otraCuenta: c.cuenta_nombre !== undefined && c.cuenta_nombre !== t.cuenta_nombre ? c.cuenta_nombre : '',
      factura: textoFactura(c),
    })),
  }))
}

/** Operando un Cajero la pantalla no ofrece elegir y lo dice (B-024, F-018; el backend corta con 403). */
export const AVISO_ELIGE_DUENO = 'Elegir cuál es lo hace el Dueño.'

/**
 * `cobroId` null = «Ninguna de estas»: el pago se factura aparte. Solo el Dueño, con su PIN en el mismo pedido
 * (RN-21; ADR 0084, enmienda); vacío con el Dueño verificado.
 */
export async function elegirTransferencia(api: Api, pagoId: number, cobroId: number | null, pin: string): Promise<void> {
  await api.pedir('POST', `/api/transferencias-a-elegir/${pagoId}`, { ...(cobroId === null ? { ninguna: true } : { cobro_id: cobroId }), pin })
}

export function tituloTransferencia(t: TransferenciaAElegir): string {
  if (t.numeroTicket !== null) return `Ticket ${t.numeroTicket}`
  return t.cliente === '' ? 'Pago de cuenta' : `Pago de cuenta de ${t.cliente}`
}

export interface TextosElegir {
  titulo: string
  frase: string
  ninguna: string
  /** Al confirmar «ninguna». */
  aparte: string
}

export function textosElegir(t: TransferenciaAElegir): TextosElegir {
  const quien = tituloTransferencia(t)
  if (!t.sinSistema) {
    return {
      titulo: `${quien}: ¿cuál es su cobro?`,
      frase: 'Esta plata puede ser un cobro que ya se facturó. Elegí cuál es, o “Ninguna de estas” si es otra plata.',
      ninguna: 'Ninguna de estas (es otra plata: se factura aparte)',
      aparte: 'Listo. Este cobro se factura aparte.',
    }
  }
  const aparte = 'Listo. Esta venta se factura aparte.'
  return t.candidatos.length > 0
    ? { titulo: `${quien}, vendido sin sistema: ¿cuál es su cobro?`, frase: 'Su factura va a ser la del cobro que elijas.', ninguna: 'Ninguno de estos: se factura aparte', aparte }
    : {
        titulo: `${quien}, vendido sin sistema: no apareció su cobro`,
        frase: 'Queda sin factura. Si el cobro llega, aparece acá para elegirlo.',
        ninguna: 'Facturarla igual: la plata entró y no figura entre los cobros',
        aparte,
      }
}
