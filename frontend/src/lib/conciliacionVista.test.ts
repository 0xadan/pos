// HU-12 @PC-5, RF-89, CP-68: textos y destinos de la pantalla de conciliación.
import { describe, expect, it, vi } from 'vitest'
import type { Inconsistencia } from './conciliacionApi'
import {
  anchoBarra,
  cuitConGuiones,
  destinoAccion,
  diaCorto,
  estadoConsulta,
  estadoDevolucion,
  fechaHoraBA,
  mesPorDefecto,
  nombreMedio,
  opcionesMes,
  textoInconsistencia,
  textoMes,
  textoNC,
  textoTopeMontos,
  queFalta,
  textoDestino,
} from './conciliacionVista'

function inc(p: Partial<Inconsistencia> = {}): Inconsistencia {
  return {
    tipo: 'sin_comprobante', cuit: '20123456789', fecha: '2026-11-18', detalle: 'detalle del backend', montoCentavos: 1320000,
    montoComprobanteCentavos: null, acciones: ['facturar'], pantalla: 'comprobantes', pagoId: null, ventaId: null, ventaNumero: null,
    cobroRecibidoId: null, comprobanteId: null, devolucionId: null, notaCredito: false, ...p,
  }
}

describe('mes por defecto (decisión 2 del Dueño)', () => {
  it('hasta el día 10 de BA da el mes anterior; después, el en curso', () => {
    expect(mesPorDefecto(new Date('2026-12-11T02:59:00Z'))).toBe('2026-11') // 10/12 23:59 en BA
    expect(mesPorDefecto(new Date('2026-12-11T03:00:00Z'))).toBe('2026-12') // 11/12 00:00 en BA
    expect(mesPorDefecto(new Date('2027-01-05T15:00:00Z'))).toBe('2026-12')
    expect(mesPorDefecto(new Date('2026-03-01T15:00:00Z'))).toBe('2026-02')
  })
})

describe('meses', () => {
  it('ofrece 24 meses, del más nuevo al más viejo', () => {
    const o = opcionesMes(new Date('2026-12-17T15:00:00Z'))
    expect(o).toHaveLength(24)
    expect(o[0]).toEqual({ id: '2026-12', texto: 'Diciembre 2026' })
    expect(o[1].id).toBe('2026-11')
    expect(o[12].id).toBe('2025-12')
    expect(o[23].id).toBe('2025-01')
  })
  it('un mes elegido que quedó afuera se suma en su lugar; uno inválido no', () => {
    const o = opcionesMes(new Date('2026-12-17T15:00:00Z'), '2023-05')
    expect(o).toHaveLength(25)
    expect(o[24]).toEqual({ id: '2023-05', texto: 'Mayo 2023' })
    expect(opcionesMes(new Date('2026-12-17T15:00:00Z'), '2026-13')).toHaveLength(24)
    expect(opcionesMes(new Date('2026-12-17T15:00:00Z'), '2026-11')).toHaveLength(24)
  })
  it('textoMes', () => {
    expect(textoMes('2026-11')).toBe('Noviembre 2026')
    expect(textoMes('2026-13')).toBe('2026-13')
  })
})

describe('inconsistencias (CP-68)', () => {
  it('título por tipo y por Nota de Crédito, incluidos los dos de T-PC6-13', () => {
    const t = (tipo: string, nc = false) => textoInconsistencia(inc({ tipo, notaCredito: nc })).titulo
    expect(t('sin_comprobante')).toBe('Pago sin factura')
    expect(t('pendiente_vencido')).toBe('Factura en trámite hace más de 24 h')
    expect(t('pendiente_vencido', true)).toBe('Nota de Crédito en trámite hace más de 24 h')
    expect(t('rechazado')).toBe('Factura rechazada por ARCA')
    expect(t('rechazado', true)).toBe('Nota de Crédito rechazada por ARCA')
    expect(t('descartado')).toBe('Factura descartada por el Dueño')
    expect(t('cobro_sin_factura')).toBe('Cobro recibido sin factura')
    expect(t('monto_distinto')).toBe('Factura por otro monto')
    expect(t('devolucion_sin_nc')).toBe('Devolución sin Nota de Crédito')
    expect(t('doble_comprobante')).toBe('Pago con dos facturas')
    expect(t('cuit_distinto')).toBe('Factura de otro CUIT')
    expect(t('anulada_sin_rehacer')).toBe('Factura anulada y sin rehacer')
    expect(t('algo_nuevo')).toBe('detalle del backend')
  })
  it('el detalle es la venta; en monto_distinto suma el monto de la factura; sin venta no hay detalle', () => {
    expect(textoInconsistencia(inc({ ventaNumero: 412 })).detalle).toBe('Venta 0412')
    expect(textoInconsistencia(inc({ tipo: 'monto_distinto', ventaNumero: 388, montoComprobanteCentavos: 900000 })).detalle).toBe('Venta 0388 · factura por $9.000')
    expect(textoInconsistencia(inc()).detalle).toBe('')
  })
})

describe('destino de los botones (solo navegan)', () => {
  it('contingencia va a Facturación pendiente', () => {
    expect(destinoAccion(inc({ pantalla: 'contingencia', ventaId: 5 }))).toBe('#/facturacion-pendiente')
  })
  it('U-085: una factura de Facturación pendiente abre esa factura', () => {
    expect(destinoAccion(inc({ tipo: 'rechazado', pantalla: 'contingencia', ventaId: 5, comprobanteId: 33 }))).toBe('#/facturacion-pendiente/33')
    expect(textoDestino('#/facturacion-pendiente/33')).toBe('Ir a Facturas')
  })
  it('HU-12: el cobro recibido de $5.000 va a Cobros recibidos en ese cobro', () => {
    expect(destinoAccion(inc({ tipo: 'cobro_sin_factura', pantalla: 'cobros_recibidos', cobroRecibidoId: 17, montoCentavos: 500000 }))).toBe('#/cobros-recibidos/17')
  })
  it('comprobantes o devoluciones con venta abren Alt+T con esa venta', () => {
    expect(destinoAccion(inc({ pantalla: 'comprobantes', ventaId: 388 }))).toEqual({ caja: { ventaId: 388, dia: '2026-11-18' } })
    expect(destinoAccion(inc({ pantalla: 'devoluciones', ventaId: 362 }))).toEqual({ caja: { ventaId: 362, dia: '2026-11-18' } })
  })
  it('comprobantes sin venta y con cobro recibido va a Cobros recibidos', () => {
    expect(destinoAccion(inc({ pantalla: 'comprobantes', cobroRecibidoId: 9 }))).toBe('#/cobros-recibidos/9')
  })
  it('comprobantes sin venta ni cobro (cuenta corriente) abre Alt+T sin venta', () => {
    expect(destinoAccion(inc({ pantalla: 'comprobantes' }))).toEqual({ caja: null })
  })
})

describe('tarjeta por CUIT', () => {
  it('barra del tope sin float: 9600 da 96, 12000 da 100, null no hay', () => {
    expect(anchoBarra(9600)).toBe(96)
    expect(anchoBarra(6350)).toBe(63)
    expect(anchoBarra(12000)).toBe(100)
    expect(anchoBarra(-5)).toBe(0)
    expect(anchoBarra(null)).toBeNull()
  })
  it('montos del tope', () => {
    const t = { topeAnualCentavos: 1020000000, facturado12MesesCentavos: 642000000, enTramiteCentavos: 0, nivel: 'normal' as const, porcentajePb: 6300 }
    expect(textoTopeMontos(t)).toBe('$6.420.000 de $10.200.000')
    expect(textoTopeMontos({ ...t, topeAnualCentavos: null })).toBe('')
  })
  it('NC con signo menos, sin espacio', () => {
    expect(textoNC(2600000)).toBe('−$26.000')
    expect(textoNC(450000)).toBe('−$4.500')
  })
  it('CUIT con guiones', () => {
    expect(cuitConGuiones('20123456789')).toBe('20-12345678-9')
    expect(cuitConGuiones('')).toBe('—')
    expect(cuitConGuiones('123')).toBe('123')
  })
})

describe('devoluciones y cuentas', () => {
  it('los 5 estados de la devolución', () => {
    expect(estadoDevolucion({ notaCreditoEstado: 'con_cae', pagoFacturado: true })).toEqual({ texto: '✓ Con Nota de Crédito', tono: 'exito' })
    expect(estadoDevolucion({ notaCreditoEstado: 'trabada', pagoFacturado: true })).toEqual({ texto: '! Nota de Crédito trabada', tono: 'aviso' })
    expect(estadoDevolucion({ notaCreditoEstado: 'en_tramite', pagoFacturado: true })).toEqual({ texto: '… Nota de Crédito en trámite', tono: 'info' })
    expect(estadoDevolucion({ notaCreditoEstado: null, pagoFacturado: true })).toEqual({ texto: '! Sin Nota de Crédito', tono: 'aviso' })
    expect(estadoDevolucion({ notaCreditoEstado: null, pagoFacturado: false })).toEqual({ texto: 'Sin factura', tono: 'neutra' })
  })
  it('los 4 estados de la última consulta', () => {
    const ult = '2026-12-16T13:41:00Z'
    // Reloj fijo: la fecha lleva el año cuando no es la del año en curso.
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date('2026-12-28T15:00:00Z'))
    const ok = estadoConsulta({ ultimaConsultaEn: ult, estadoConsulta: 'OK' })
    vi.useRealTimers()
    expect(ok).toEqual({ texto: '✓ Al día', tono: 'exito', fecha: '16/12 10:41' })
    expect(estadoConsulta({ ultimaConsultaEn: ult, estadoConsulta: 'SIN_CONEXION' }).texto).toBe('! Sin internet')
    expect(estadoConsulta({ ultimaConsultaEn: ult, estadoConsulta: 'TOKEN_RECHAZADO' })).toMatchObject({ texto: '✕ Hay que reconectarla', tono: 'error' })
    expect(estadoConsulta({ ultimaConsultaEn: '', estadoConsulta: '' })).toEqual({ texto: 'Todavía no consultó', tono: 'neutra', fecha: '—' })
  })
})

describe('fechas', () => {
  it('diaCorto', () => {
    expect(diaCorto('2026-11-03')).toBe('03/11')
    expect(diaCorto('')).toBe('—')
  })
  it('fechaHoraBA respeta UTC−3 (borde a las 03:00Z)', () => {
    const ahora = new Date('2026-12-28T15:00:00Z')
    expect(fechaHoraBA('2026-11-09T13:42:00Z', ahora)).toBe('09/11 10:42')
    expect(fechaHoraBA('2026-11-10T02:59:00Z', ahora)).toBe('09/11 23:59')
    expect(fechaHoraBA('2026-11-10T03:00:00Z', ahora)).toBe('10/11 00:00')
    expect(fechaHoraBA('2026-12-28T13:00:00Z', ahora)).toBe('Hoy 10:00')
    expect(fechaHoraBA('')).toBe('—')
  })
})

// RF-89, N10: nombres de los medios y el botón único por fila.
describe('nombreMedio, queFalta y textoDestino', () => {
  it('los medios en llano', () => {
    expect(['TRANSFERENCIA', 'QR', 'TARJETA_POINT', 'TARJETA_MANUAL', 'OTRO'].map(nombreMedio)).toEqual([
      'Transferencia', 'QR', 'Tarjeta con Point', 'Tarjeta a mano', 'Otros ingresos',
    ])
  })
  it('qué falta y a dónde lleva el botón', () => {
    expect(queFalta({ tipo: 'cobro_sin_factura', notaCredito: false, montoComprobanteCentavos: null })).toBe('Cobrado y sin facturar')
    expect(queFalta({ tipo: 'monto_distinto', notaCredito: false, montoComprobanteCentavos: 900_000 })).toBe('Facturada por $9.000')
    expect(queFalta({ tipo: 'anulada_sin_rehacer', notaCredito: false, montoComprobanteCentavos: null })).toBe('Falta hacerla de nuevo')
    expect(textoDestino('#/cobros-recibidos/17')).toBe('Ir a Cobros')
    expect(textoDestino('#/facturacion-pendiente')).toBe('Ir a Facturas')
    expect(textoDestino({ caja: null })).toBe('Ir a la venta')
  })
})
