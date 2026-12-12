// Lógica pura de la Nota de Crédito en Alt+T (RF-38, CP-11, T-PC3-07): candidatos y elección por medio,
// bloqueos deducidos de los estados, textos y armado de tramos. El backend valida igual. Importes en centavos.
import type { ComprobanteVenta, EstadoComprobante } from './comprobantesApi'
import { formatearPantalla } from './dinero'
import type { TramoDevolucion } from './devolucionesApi'

export interface CandidatoNC {
  comprobanteId: number
  pagoId: number | null
  montoCentavos: number
  saldoCentavos: number
}

export type ModoEleccion = 'ninguna' | 'automatica' | 'elegir'

export interface EleccionMedio {
  medio: string
  modo: ModoEleccion
  candidatos: CandidatoNC[]
  puedeSinNotaCredito: boolean
  maxSinNotaCreditoCentavos: number
}

const DIGITALES = ['TRANSFERENCIA', 'QR', 'TARJETA']

function conSaldo(c: ComprobanteVenta): boolean {
  return (
    c.tipoCbte === 11 &&
    (c.estado === 'FacturadaCAE' || c.estado === 'ConNCParcial') &&
    c.saldoCentavos !== null &&
    c.saldoCentavos > 0
  )
}

export function eleccionDelMedio(p: {
  medio: string
  pagos: Array<{ id: number; medio: string; montoCentavos: number; estado: string }>
  comprobantes: ComprobanteVenta[]
  disponibleCentavos: number
}): EleccionMedio {
  const digital = DIGITALES.includes(p.medio)
  const pagosAprobados = p.pagos.filter((x) => x.medio === p.medio && x.estado === 'APROBADO' && x.montoCentavos > 0).length
  const candidatos: CandidatoNC[] = p.comprobantes
    .filter((c) =>
      conSaldo(c) &&
      (digital ? c.medio === p.medio : c.medio === null && c.pagoId === null && c.cbteAsociadoId === null),
    )
    .map((c) => ({
      comprobanteId: c.id,
      pagoId: c.pagoId,
      montoCentavos: c.montoCentavos,
      saldoCentavos: c.saldoCentavos ?? 0,
    }))
  const modo: ModoEleccion =
    candidatos.length === 0 ? 'ninguna' : digital && pagosAprobados > 1 ? 'elegir' : 'automatica'
  const sumaSaldos = candidatos.reduce((a, c) => a + c.saldoCentavos, 0)
  const max = modo === 'elegir' ? Math.max(0, p.disponibleCentavos - sumaSaldos) : 0
  return {
    medio: p.medio,
    modo,
    candidatos,
    puedeSinNotaCredito: modo === 'elegir' && pagosAprobados > candidatos.length && max > 0,
    maxSinNotaCreditoCentavos: max,
  }
}

export interface BloqueoVenta {
  codigo: 'comprobante_pendiente' | 'comprobante_rechazado' | 'nc_pendiente'
  mensaje: string
}

const MENSAJES_BLOQUEO: Record<BloqueoVenta['codigo'], string> = {
  comprobante_pendiente: 'Esta venta tiene una factura esperando el CAE de ARCA. Probá de nuevo cuando esté autorizada.',
  comprobante_rechazado: 'Esta venta tiene un comprobante rechazado por ARCA. Hay que resolverlo antes de devolver.',
  nc_pendiente: 'La nota de crédito anterior de esta venta todavía espera el CAE. Probá de nuevo en un rato.',
}

export function bloqueoDeVenta(comprobantes: ComprobanteVenta[]): BloqueoVenta | null {
  const codigo: BloqueoVenta['codigo'] | null = comprobantes.some((c) => c.tipoCbte === 11 && c.estado === 'PendienteCAE')
    ? 'comprobante_pendiente'
    : comprobantes.some((c) => c.estado === 'RechazadaARCA')
      ? 'comprobante_rechazado'
      : comprobantes.some((c) => c.tipoCbte === 13 && c.estado === 'PendienteCAE')
        ? 'nc_pendiente'
        : null
  return codigo === null ? null : { codigo, mensaje: MENSAJES_BLOQUEO[codigo] }
}

const TEXTO_ESTADO: Record<EstadoComprobante, string> = {
  FacturadaCAE: 'Autorizada',
  ConNCParcial: 'Con NC parcial',
  AnuladaConNC: 'Anulada con NC',
  PendienteCAE: 'En trámite',
  RechazadaARCA: 'Rechazada',
  Descartado: 'Descartada',
}

export function textoEstadoFactura(estado: EstadoComprobante | string): string {
  return TEXTO_ESTADO[estado as EstadoComprobante] ?? estado
}

export function resumenNotasCredito(notas: Array<{ montoCentavos: number }>): string | null {
  if (notas.length === 0) return null
  const total = notas.reduce((a, n) => a + n.montoCentavos, 0)
  return `Se pidió la nota de crédito por ${formatearPantalla(total)}`
}

export function armarTramos(
  entradas: Array<{ medio: string; montoCentavos: number; comprobanteId?: number | null; sinNotaCredito?: boolean }>,
): TramoDevolucion[] {
  return entradas.map((e) => {
    const t: TramoDevolucion = { medio: e.medio, montoCentavos: e.montoCentavos }
    const conFactura = e.comprobanteId !== undefined && e.comprobanteId !== null
    if (conFactura && e.sinNotaCredito) throw new Error('Elegí una factura o "Sin nota de crédito", no las dos.')
    if (conFactura) t.comprobanteId = e.comprobanteId as number
    if (e.sinNotaCredito) t.sinNotaCredito = true
    return t
  })
}
