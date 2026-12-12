// Facturación de cobros recibidos sin venta (RF-81, RN-23, RN-21, CP-48 a CP-50).
// Lógica pura y cliente HTTP. El backend decide; acá solo se habilitan botones y textos.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import type { EstadoComprobante } from './comprobantesApi'

export type EstadoCobro = 'Recibido' | 'ARevisar' | 'AFacturar' | 'NoEsVenta'
export type MotivoARevisar = 'MONTO_DESDE_TOPE' | 'MAS_DE_5_DIAS' | 'RUBRO_NO_HABILITADO'

export interface ComprobanteCobro {
  id: number
  estado: EstadoComprobante
  numero: number | null
  montoCentavos: number
  cobroRecibidoId: number | null
}

export interface CobroConFactura {
  id: number
  estado: EstadoCobro
  pagoId: number | null
  comprobante: ComprobanteCobro | null
  motivoARevisar: MotivoARevisar | null
  ncPendiente?: boolean
}

export interface CuentaFacturacion {
  facturarAutomatico: boolean
  facturarDesde: string | null
  rubroId: number | null
  pausada: boolean
}

export interface AccionesCobro {
  facturar: boolean
  noEsVenta: boolean
  volverARevisar: boolean
  notaCredito: boolean
  aviso: string | null
}

const ESTADOS: readonly EstadoComprobante[] = [
  'PendienteCAE',
  'FacturadaCAE',
  'RechazadaARCA',
  'ConNCParcial',
  'AnuladaConNC',
  'Descartado',
]

function invalido(): never {
  throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) invalido()
  return v
}

export function comprobanteCobroDeJSON(v: unknown): ComprobanteCobro | null {
  if (v === undefined || v === null) return null
  if (typeof v !== 'object' || Array.isArray(v)) invalido()
  const o = v as Record<string, unknown>
  const estado = ESTADOS.find((e) => e === o.estado)
  if (estado === undefined) invalido()
  return {
    id: entero(o.id),
    estado,
    numero: o.numero === undefined || o.numero === null ? null : entero(o.numero),
    montoCentavos: entero(o.monto_centavos),
    cobroRecibidoId: o.cobro_recibido_id === undefined || o.cobro_recibido_id === null ? null : entero(o.cobro_recibido_id),
  }
}

export function motivoARevisarDeJSON(v: unknown): MotivoARevisar | null {
  return v === 'MONTO_DESDE_TOPE' || v === 'MAS_DE_5_DIAS' || v === 'RUBRO_NO_HABILITADO' ? v : null
}

export function etiquetaMotivoARevisar(m: MotivoARevisar): string {
  switch (m) {
    case 'MONTO_DESDE_TOPE':
      return 'El monto llega al tope: se factura a mano'
    case 'MAS_DE_5_DIAS':
      return 'Pasaron más de 5 días desde el cobro'
    case 'RUBRO_NO_HABILITADO':
      return 'El rubro no está habilitado para este CUIT'
  }
}

export function etiquetaFiscalCobro(cobro: CobroConFactura): string | null {
  const c = cobro.comprobante
  if (c === null) return null
  const fact = c.numero === null ? 'Factura C' : `Factura C N° ${c.numero}`
  switch (c.estado) {
    case 'PendienteCAE':
      return 'Factura en trámite'
    case 'RechazadaARCA':
      return 'Factura rechazada por ARCA'
    case 'Descartado':
      return 'Factura descartada: revisar a mano'
    case 'FacturadaCAE':
      return fact
    case 'ConNCParcial':
      return `${fact} · con nota de crédito parcial`
    case 'AnuladaConNC':
      return `${fact} · anulada con nota de crédito`
  }
}

export function accionesCobro(cobro: CobroConFactura, cuenta: Pick<CuentaFacturacion, 'rubroId'>): AccionesCobro {
  const libre = (cobro.estado === 'Recibido' || cobro.estado === 'ARevisar') && cobro.pagoId === null && cobro.comprobante === null
  const c = cobro.comprobante
  const autorizada = c !== null && (c.estado === 'FacturadaCAE' || c.estado === 'ConNCParcial')
  const delCobro = c !== null && c.cobroRecibidoId === cobro.id
  let aviso: string | null = null
  if (libre && cuenta.rubroId === null) aviso = 'Elegí el rubro de facturación de la cuenta en Configuración.'
  if (autorizada && !delCobro) aviso = 'La factura es de la venta: la nota de crédito sale por la devolución.'
  return {
    facturar: libre && cuenta.rubroId !== null,
    noEsVenta: libre,
    volverARevisar: cobro.estado === 'NoEsVenta',
    notaCredito: autorizada && delCobro && cobro.ncPendiente !== true,
    aviso,
  }
}

export function estadoFacturacionCuenta(c: CuentaFacturacion): 'APAGADA' | 'ACTIVA' | 'PAUSADA' {
  // El backend marca «pausada» a una cuenta con rubro y facturación apagada (rutas.go).
  if (c.pausada) return 'PAUSADA'
  return c.facturarAutomatico ? 'ACTIVA' : 'APAGADA'
}

export function accionesCuenta(c: CuentaFacturacion): { activar: boolean; pausar: boolean; reanudar: boolean } {
  const e = estadoFacturacionCuenta(c)
  return { activar: e === 'APAGADA', pausar: e === 'ACTIVA', reanudar: e === 'PAUSADA' }
}

export function crearClienteCobrosFacturacion(api: Api) {
  return {
    async configurarFacturacion(id: number, d: { activo: boolean; rubroId: number | null; pin: string }): Promise<void> {
      await api.pedir('PUT', `/api/cuentas-cobro/${id}/facturacion`, { activo: d.activo, rubro_id: d.rubroId, pin: d.pin })
    },
    async facturar(id: number): Promise<void> {
      await api.pedir('POST', `/api/cobros-recibidos/${id}/facturar`)
    },
    async noEsVenta(id: number): Promise<void> {
      await api.pedir('POST', `/api/cobros-recibidos/${id}/no-es-venta`)
    },
    async volverARevisar(id: number): Promise<void> {
      await api.pedir('POST', `/api/cobros-recibidos/${id}/volver-a-revisar`)
    },
    async notaCredito(id: number, d: { montoCentavos?: number; pin: string }): Promise<void> {
      if (d.montoCentavos !== undefined && !Number.isSafeInteger(d.montoCentavos)) {
        throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      }
      const cuerpo: Record<string, unknown> = { pin: d.pin }
      if (d.montoCentavos !== undefined) cuerpo.monto_centavos = d.montoCentavos
      await api.pedir('POST', `/api/fiscal/cobros-recibidos/${id}/nota-credito`, cuerpo)
    },
  }
}

export type ClienteCobrosFacturacion = ReturnType<typeof crearClienteCobrosFacturacion>
