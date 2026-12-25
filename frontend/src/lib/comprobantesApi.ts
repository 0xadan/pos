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
  /** Medio del pago que facturó (null en la C y en las notas de crédito). T-PC3-07. */
  medio: MedioFacturado | null
  pagoId: number | null
  /** Solo en la nota de crédito: la factura que anula. */
  cbteAsociadoId: number | null
  asociado: AsociadoComprobante | null
  /** Suma de las NC con CAE de esta factura (0 en una NC). */
  ncConCaeCentavos: number
  /** Monto menos NC con CAE; null en una NC. */
  saldoCentavos: number | null
  /** La factura es del cobro recibido unido a la venta: ya estaba, no sale otra. Solo con `conCobro`. */
  delCobroRecibido?: boolean
}

export type MedioFacturado = 'TRANSFERENCIA' | 'QR' | 'TARJETA'

/** Lo que necesita la ventana de la nota de crédito. En un cobro de cuenta no se conoce el saldo (null). */
export type FacturaNC = Pick<ComprobanteVenta, 'id' | 'puntoVenta' | 'numero' | 'montoCentavos' | 'saldoCentavos' | 'ncConCaeCentavos' | 'medio'>

export interface AsociadoComprobante {
  tipoCbte: number
  puntoVenta: number
  numero: number
}

export interface ClienteComprobantes {
  /** `conCobro` suma la factura que ya tenía el cobro recibido unido a la venta (RN-23.3). */
  listar(ventaId: number, opciones?: { conCobro?: boolean }): Promise<ComprobanteVenta[]>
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
  medio?: MedioFacturado | null
  pago_id?: number | null
  cbte_asociado_id?: number | null
  asociado?: { tipo_cbte: number; punto_venta: number; numero: number } | null
  nc_con_cae_centavos?: number | null
  saldo_centavos?: number | null
  del_cobro_recibido?: boolean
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
    medio: c.medio ?? null,
    pagoId: c.pago_id ?? null,
    cbteAsociadoId: c.cbte_asociado_id ?? null,
    asociado: c.asociado
      ? { tipoCbte: c.asociado.tipo_cbte, puntoVenta: c.asociado.punto_venta, numero: c.asociado.numero }
      : null,
    ncConCaeCentavos: c.nc_con_cae_centavos ?? 0,
    saldoCentavos: c.saldo_centavos ?? null,
    ...(c.del_cobro_recibido === true ? { delCobroRecibido: true } : {}),
  }
}

function exigirId(n: number, que: string): void {
  if (!Number.isSafeInteger(n) || n <= 0) throw new ErrorApi('datos_invalidos', `${que} no es válida.`, 0)
}

export function crearClienteComprobantes(api: Api): ClienteComprobantes {
  return {
    async listar(ventaId, opciones) {
      exigirId(ventaId, 'Esa venta')
      const r = await api.pedir<ComprobanteJSON[]>('GET', `/api/fiscal/comprobantes?venta_id=${ventaId}${opciones?.conCobro === true ? '&con_cobro=1' : ''}`)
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
