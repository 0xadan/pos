// RF-38 ADR 0044 T-DIS-04 (carril D, lienzo Devolución): el recuadro le dice al cajero cuánto devolver y por qué
// medio («Devolvele $X por <medio>», nunca un reintegro automático) y contra qué factura sale la NC.
import { describe, expect, it } from 'vitest'
import type { ComprobanteVenta } from './comprobantesApi'
import { renglonesResumen, seDevuelveRepite } from './devolucionResumen'
import type { EleccionMedio } from './notaCredito'

const texto = (r: { antes: string; negrita: string; despues: string }[]) => r.map((x) => x.antes + x.negrita + x.despues)
const FACTURA = { id: 7, numero: 412, puntoVenta: 1 } as ComprobanteVenta
const AUTO: EleccionMedio = { medio: 'QR', modo: 'automatica', candidatos: [{ comprobanteId: 7, pagoId: 1, montoCentavos: 830_000, saldoCentavos: 830_000 }], puedeSinNotaCredito: false, maxSinNotaCreditoCentavos: 0 }

describe('renglonesResumen', () => {
  it('sin nada elegido, pide elegir', () => {
    expect(texto(renglonesResumen({ montoCentavos: 0, porMedio: [], elecciones: {}, eleccionNC: {}, comprobantes: [] }))).toEqual(['Elegí con − y + qué vuelve.'])
  })
  it('QR facturado: devolvele por QR y la NC contra su factura (como el lienzo, sin «a la cuenta del cliente»)', () => {
    const r = renglonesResumen({ montoCentavos: 450_000, porMedio: [{ medio: 'QR', montoCentavos: 450_000 }], elecciones: { QR: AUTO }, eleccionNC: {}, comprobantes: [FACTURA] })
    expect(r[0]).toEqual({ antes: 'Devolvele ', negrita: '$4.500 por QR', despues: '.' })
    expect(texto(r)).toEqual(['Devolvele $4.500 por QR.', 'Sale la Nota de Crédito C por $4.500 contra la factura 00001-00000412.'])
    expect(texto(r).join(' ')).not.toMatch(/cuenta del cliente|se reintegra/)
  })
  it('efectivo sin factura y fiado', () => {
    expect(texto(renglonesResumen({ montoCentavos: 100_000, porMedio: [{ medio: 'EFECTIVO', montoCentavos: 100_000 }], elecciones: {}, eleccionNC: {}, comprobantes: [] }))).toEqual(['Devolvele $1.000 en efectivo.'])
    expect(texto(renglonesResumen({ montoCentavos: 100_000, porMedio: [{ medio: 'FIADO', montoCentavos: 100_000 }], elecciones: {}, eleccionNC: {}, comprobantes: [] }))).toEqual(['Se descuentan $1.000 de la cuenta del cliente.'])
  })
  it('a elegir: sin factura elegida no promete NC; con la elegida, sí (tope el saldo)', () => {
    const elegir: EleccionMedio = { ...AUTO, medio: 'TRANSFERENCIA', modo: 'elegir', candidatos: [{ comprobanteId: 7, pagoId: 1, montoCentavos: 300_000, saldoCentavos: 300_000 }] }
    const base = { montoCentavos: 450_000, porMedio: [{ medio: 'TRANSFERENCIA', montoCentavos: 450_000 }], elecciones: { TRANSFERENCIA: elegir }, comprobantes: [FACTURA] }
    expect(texto(renglonesResumen({ ...base, eleccionNC: {} }))).toEqual(['Devolvele $4.500 por Transferencia.'])
    expect(texto(renglonesResumen({ ...base, eleccionNC: { TRANSFERENCIA: { comprobanteId: 7, sin: false } } }))[1]).toBe(
      'Sale la Nota de Crédito C por $3.000 contra la factura 00001-00000412.',
    )
  })
  it('mixto sin reparto todavía: el total a secas', () => {
    expect(texto(renglonesResumen({ montoCentavos: 100_000, porMedio: [], elecciones: {}, eleccionNC: {}, comprobantes: [] }))).toEqual(['Se devuelven $1.000.'])
  })
  // T-DIS-04 F4 (ADR 0044): en la devolución total (o «Anular venta») el backend emite una NC por cada factura con
  // saldo del medio, aunque haya que elegir en la parcial: la vista previa las lista todas.
  it('devolución total con varias facturas del mismo medio: una NC por cada una con saldo', () => {
    const F2 = { id: 8, numero: 413, puntoVenta: 1 } as ComprobanteVenta
    const elegir: EleccionMedio = {
      ...AUTO,
      medio: 'QR',
      modo: 'elegir',
      candidatos: [
        { comprobanteId: 7, pagoId: 1, montoCentavos: 300_000, saldoCentavos: 300_000 },
        { comprobanteId: 8, pagoId: 2, montoCentavos: 200_000, saldoCentavos: 150_000 },
      ],
    }
    const r = renglonesResumen({
      montoCentavos: 450_000,
      porMedio: [{ medio: 'QR', montoCentavos: 450_000 }],
      elecciones: { QR: elegir },
      eleccionNC: {},
      comprobantes: [FACTURA, F2],
      total: true,
    })
    expect(texto(r)).toEqual([
      'Devolvele $4.500 por QR.',
      'Sale la Nota de Crédito C por $3.000 contra la factura 00001-00000412.',
      'Sale la Nota de Crédito C por $1.500 contra la factura 00001-00000413.',
    ])
  })
})

// Propuesta 0161-8: el recuadro «Se devuelve» sobra cuando el único medio ya dice ese mismo importe.
describe('seDevuelveRepite', () => {
  const m = (medio: string, montoCentavos: number) => ({ medio, montoCentavos })
  it('un solo medio por el total: repite', () => {
    expect(seDevuelveRepite([m('EFECTIVO', 690_000)], 690_000)).toBe(true)
  })
  it('pago mixto, sin medio o distinto del total: se queda', () => {
    expect(seDevuelveRepite([m('EFECTIVO', 690_000), m('QR', 0)], 690_000)).toBe(false)
    expect(seDevuelveRepite([], 690_000)).toBe(false)
    expect(seDevuelveRepite([m('EFECTIVO', 689_999)], 690_000)).toBe(false)
  })
})
