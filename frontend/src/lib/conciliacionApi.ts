// Conciliación del mes (RF-89, HU-12, CP-68, CP-69; ADR 0056): cliente de solo lectura de
// GET /api/fiscal/conciliacion y de las descargas del contador. Importes en centavos enteros; las listas
// faltantes llegan como [] y el backend nunca manda null en ellas.
import type { Api } from './api'
import { descargarArchivo } from './descarga'
import type { NivelTope } from './topeVista'

export type AccionConciliacion = 'facturar' | 'marcar_no_es_venta' | 'revisar'
export type PantallaConciliacion = 'comprobantes' | 'contingencia' | 'cobros_recibidos' | 'devoluciones'
export type EstadoNC = 'con_cae' | 'en_tramite' | 'trabada'

export interface TopeCuit {
  topeAnualCentavos: number | null
  facturado12MesesCentavos: number
  enTramiteCentavos: number
  nivel: NivelTope
  porcentajePb: number | null
}

export interface TotalesCuit {
  cuit: string
  razonSocial: string
  facturasCentavos: number
  notasCreditoCentavos: number
  facturadoCentavos: number
  facturadoPorCCentavos: number
  cobradoDigitalCentavos: number
  facturasCantidad: number
  notasCreditoCantidad: number
  tope: TopeCuit | null
}

export interface Inconsistencia {
  tipo: string
  cuit: string
  fecha: string
  /** Momento exacto, cuenta y medio del cobro (T-NUE-49); vacíos si la fila no los trae. */
  fechaHora?: string
  cuentaNombre?: string
  medio?: string
  nombrePagador?: string
  detalle: string
  montoCentavos: number
  montoComprobanteCentavos: number | null
  acciones: string[]
  pantalla: string
  pagoId: number | null
  ventaId: number | null
  ventaNumero: number | null
  cobroRecibidoId: number | null
  comprobanteId: number | null
  devolucionId: number | null
  notaCredito: boolean
}

export interface FacturadoOtroMes {
  cuit: string
  pagoId: number | null
  montoCentavos: number
  comprobanteId: number
  fechaComprobante: string
}

export interface NotaCreditoMes {
  comprobanteId: number
  cuit: string
  fechaComprobante: string
  numero: string
  facturaAsociada: string
  montoCentavos: number
}

export interface DevolucionMes {
  id: number
  ventaId: number
  ventaNumero: number | null
  cuit: string
  fechaHora: string
  montoCentavos: number
  digitalDevueltoCentavos: number
  pagoFacturado: boolean
  notasCredito: number
  notaCreditoEstado: EstadoNC | null
}

export interface ConsultaCuenta {
  cuentaId: number
  cuit: string
  nombre: string
  ultimaConsultaEn: string
  estadoConsulta: string
}

/** Fila de N10 «por medio de pago»: TRANSFERENCIA, QR, TARJETA_POINT, TARJETA_MANUAL y a veces OTRO. */
export interface MedioMes {
  medio: string
  cobros: number
  cobradoCentavos: number
  facturadoCentavos: number
}

/** Un cobro de cuenta anulado en el mes cuya plata Mercado Pago había confirmado (ADR 0126). */
export interface CobroAnulado {
  pagoId: number
  clienteId: number
  clienteNombre: string
  cuit: string
  cuentaNombre: string
  medio: string
  montoCentavos: number
  cobroFechaHora: string
  anuladoFechaHora: string
}

export interface Conciliacion {
  mes: string
  cuit: string
  aclaracionTope: string
  cuits: TotalesCuit[]
  inconsistencias: Inconsistencia[]
  facturadoEnOtroMes: FacturadoOtroMes[]
  notasCredito: NotaCreditoMes[]
  devoluciones: DevolucionMes[]
  ultimaConsultaCuentas: ConsultaCuenta[]
  medios: MedioMes[]
  cobrosAnulados: CobroAnulado[]
}

type J = Record<string, unknown>
const obj = (v: unknown): J => (typeof v === 'object' && v !== null ? (v as J) : {})
const lista = (v: unknown): J[] => (Array.isArray(v) ? v.map(obj) : [])
const txt = (v: unknown): string => (typeof v === 'string' ? v : '')
const num = (v: unknown): number => (typeof v === 'number' && Number.isFinite(v) ? v : 0)
const numONull = (v: unknown): number | null => (typeof v === 'number' && Number.isFinite(v) ? v : null)
// El backend omite los ids en cero: «sin dato» es null.
const idONull = (v: unknown): number | null => (typeof v === 'number' && v > 0 ? v : null)

function aTope(v: unknown): TopeCuit | null {
  if (typeof v !== 'object' || v === null) return null
  const t = v as J
  return {
    topeAnualCentavos: numONull(t.tope_anual_centavos),
    facturado12MesesCentavos: num(t.facturado_12_meses_centavos),
    enTramiteCentavos: num(t.en_tramite_centavos),
    nivel: (txt(t.nivel) || 'sin_tope') as NivelTope,
    porcentajePb: numONull(t.porcentaje_pb),
  }
}

export function parsearConciliacion(json: unknown): Conciliacion {
  const j = obj(json)
  return {
    mes: txt(j.mes),
    cuit: txt(j.cuit),
    aclaracionTope: txt(j.aclaracion_tope),
    cuits: lista(j.cuits).map((c) => ({
      cuit: txt(c.cuit),
      razonSocial: txt(c.razon_social),
      facturasCentavos: num(c.facturas_centavos),
      notasCreditoCentavos: num(c.notas_credito_centavos),
      facturadoCentavos: num(c.facturado_centavos),
      facturadoPorCCentavos: num(c.facturado_por_c_centavos),
      cobradoDigitalCentavos: num(c.cobrado_digital_centavos),
      facturasCantidad: num(c.facturas_cantidad),
      notasCreditoCantidad: num(c.notas_credito_cantidad),
      tope: aTope(c.tope),
    })),
    inconsistencias: lista(j.inconsistencias).map((i) => ({
      tipo: txt(i.tipo),
      cuit: txt(i.cuit),
      fecha: txt(i.fecha),
      ...(typeof i.fecha_hora === 'string' ? { fechaHora: i.fecha_hora } : {}),
      ...(typeof i.cuenta_nombre === 'string' ? { cuentaNombre: i.cuenta_nombre } : {}),
      ...(typeof i.medio === 'string' ? { medio: i.medio } : {}),
      ...(typeof i.nombre_pagador === 'string' && i.nombre_pagador !== '' ? { nombrePagador: i.nombre_pagador } : {}),
      detalle: txt(i.detalle),
      montoCentavos: num(i.monto_centavos),
      montoComprobanteCentavos: numONull(i.monto_comprobante_centavos),
      acciones: Array.isArray(i.acciones) ? i.acciones.filter((a): a is string => typeof a === 'string') : [],
      pantalla: txt(i.pantalla),
      pagoId: idONull(i.pago_id),
      ventaId: idONull(i.venta_id),
      ventaNumero: idONull(i.venta_numero),
      cobroRecibidoId: idONull(i.cobro_recibido_id),
      comprobanteId: idONull(i.comprobante_id),
      devolucionId: idONull(i.devolucion_id),
      notaCredito: i.nota_credito === true,
    })),
    facturadoEnOtroMes: lista(j.facturado_en_otro_mes).map((o) => ({
      cuit: txt(o.cuit),
      pagoId: idONull(o.pago_id),
      montoCentavos: num(o.monto_centavos),
      comprobanteId: num(o.comprobante_id),
      fechaComprobante: txt(o.fecha_comprobante),
    })),
    notasCredito: lista(j.notas_credito).map((n) => ({
      comprobanteId: num(n.comprobante_id),
      cuit: txt(n.cuit),
      fechaComprobante: txt(n.fecha_comprobante),
      numero: txt(n.numero),
      facturaAsociada: txt(n.factura_asociada),
      montoCentavos: num(n.monto_centavos),
    })),
    devoluciones: lista(j.devoluciones).map((d) => {
      const e = txt(d.nota_credito_estado)
      return {
        id: num(d.id),
        ventaId: num(d.venta_id),
        ventaNumero: idONull(d.venta_numero),
        cuit: txt(d.cuit),
        fechaHora: txt(d.fecha_hora),
        montoCentavos: num(d.monto_centavos),
        digitalDevueltoCentavos: num(d.digital_devuelto_centavos),
        pagoFacturado: d.pago_facturado === true,
        notasCredito: num(d.notas_credito),
        notaCreditoEstado: e === 'con_cae' || e === 'en_tramite' || e === 'trabada' ? e : null,
      }
    }),
    medios: lista(j.medios).map((m) => ({
      medio: txt(m.medio),
      cobros: num(m.cobros),
      cobradoCentavos: num(m.cobrado_centavos),
      facturadoCentavos: num(m.facturado_centavos),
    })),
    cobrosAnulados: lista(j.cobros_anulados).map((a) => ({
      pagoId: num(a.pago_id),
      clienteId: num(a.cliente_id),
      clienteNombre: txt(a.cliente_nombre),
      cuit: txt(a.cuit),
      cuentaNombre: txt(a.cuenta_nombre),
      medio: txt(a.medio),
      montoCentavos: num(a.monto_centavos),
      cobroFechaHora: txt(a.cobro_fecha_hora),
      anuladoFechaHora: txt(a.anulado_fecha_hora),
    })),
    ultimaConsultaCuentas: lista(j.ultima_consulta_cuentas).map((c) => ({
      cuentaId: num(c.cuenta_id),
      cuit: txt(c.cuit),
      nombre: txt(c.nombre),
      ultimaConsultaEn: txt(c.ultima_consulta_en),
      estadoConsulta: txt(c.estado_consulta),
    })),
  }
}

export function urlConciliacion(mes: string, cuit?: string): string {
  const p = new URLSearchParams({ mes })
  if (cuit) p.set('cuit', cuit)
  return `/api/fiscal/conciliacion?${p.toString()}`
}

export function urlCsvComprobantes(mes: string, cuit: string): string {
  return `/api/fiscal/exportacion/comprobantes?${new URLSearchParams({ mes, cuit }).toString()}`
}

export function urlPaquete(mes: string, cuit?: string): string {
  const p = new URLSearchParams({ mes })
  if (cuit) p.set('cuit', cuit)
  return `/api/fiscal/exportacion/paquete?${p.toString()}`
}

export interface ClienteConciliacion {
  obtener(mes: string, cuit?: string, signal?: AbortSignal): Promise<Conciliacion>
}

export function crearClienteConciliacion(api: Api): ClienteConciliacion {
  return {
    async obtener(mes, cuit, signal) {
      const r = await api.pedir<unknown>('GET', urlConciliacion(mes, cuit), undefined, signal ? { signal } : undefined)
      return parsearConciliacion(r)
    },
  }
}

/** Baja el archivo del contador. Una respuesta que no es 2xx tira `ErrorApi`. */
export function descargarPaquete(f: typeof fetch, url: string): Promise<{ blob: Blob; nombre: string }> {
  return descargarArchivo(f, url, 'paquete-contador.zip')
}
