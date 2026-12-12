// Cliente HTTP de los comprobantes de una venta: listar, reimprimir la factura y registrar
// la entrega manual (RF-55, RN-13, 11.1). T-PC3-06. Sin documento del receptor.
import { ErrorApi, type Api } from './api'

export type Entrega = 'IMPRESO' | 'DIGITAL' | 'RECHAZADO'
export type EstadoComprobante =
  | 'PendienteCAE'
  | 'FacturadaCAE'
  | 'RechazadaARCA'
  | 'ConNCParcial'
  | 'AnuladaConNC'
  | 'Descartado'

export interface ComprobanteVenta {
  id: number
  tipoCbte: number
  puntoVenta: number
  numero: number | null
  fechaCbte: string | null
  montoCentavos: number
  estado: EstadoComprobante
  cae: string | null
  caeVto: string | null
  entrega: Entrega | null
  cuit: string
  razonSocial: string
  urlQr: string | null
}

export interface ClienteComprobantes {
  listar(ventaId: number): Promise<ComprobanteVenta[]>
  imprimir(ventaId: number, comprobanteId: number): Promise<{ numeroTicket: number }>
  registrarEntrega(comprobanteId: number, entrega: 'DIGITAL' | 'RECHAZADO'): Promise<ComprobanteVenta>
}

interface ComprobanteJSON {
  id: number
  tipo_cbte: number
  punto_venta: number
  numero: number | null
  fecha_cbte: string | null
  monto_centavos: number
  estado: EstadoComprobante
  cae: string | null
  cae_vto: string | null
  entrega: Entrega | null
  cuit: string
  razon_social: string
  url_qr: string | null
}

function mapear(c: ComprobanteJSON): ComprobanteVenta {
  return {
    id: c.id,
    tipoCbte: c.tipo_cbte,
    puntoVenta: c.punto_venta,
    numero: c.numero ?? null,
    fechaCbte: c.fecha_cbte ?? null,
    montoCentavos: c.monto_centavos,
    estado: c.estado,
    cae: c.cae ?? null,
    caeVto: c.cae_vto ?? null,
    entrega: c.entrega ?? null,
    cuit: c.cuit,
    razonSocial: c.razon_social,
    urlQr: c.url_qr ?? null,
  }
}

function exigirId(n: number, que: string): void {
  if (!Number.isSafeInteger(n) || n <= 0) throw new ErrorApi('datos_invalidos', `${que} no es válida.`, 0)
}

export function crearClienteComprobantes(api: Api): ClienteComprobantes {
  return {
    async listar(ventaId) {
      exigirId(ventaId, 'Esa venta')
      const r = await api.pedir<ComprobanteJSON[]>('GET', `/api/fiscal/comprobantes?venta_id=${ventaId}`)
      return (r ?? []).map(mapear)
    },
    async imprimir(ventaId, comprobanteId) {
      exigirId(ventaId, 'Esa venta')
      exigirId(comprobanteId, 'Esa factura')
      const r = await api.pedir<{ numero_ticket: number }>(
        'POST',
        `/api/ventas/${ventaId}/comprobantes/${comprobanteId}/imprimir`,
      )
      return { numeroTicket: r.numero_ticket }
    },
    async registrarEntrega(comprobanteId, entrega) {
      exigirId(comprobanteId, 'Esa factura')
      if (entrega !== 'DIGITAL' && entrega !== 'RECHAZADO') {
        throw new ErrorApi('datos_invalidos', 'Esa entrega no es válida.', 0)
      }
      return mapear(await api.pedir<ComprobanteJSON>('PUT', `/api/fiscal/comprobantes/${comprobanteId}/entrega`, { entrega }))
    },
  }
}
