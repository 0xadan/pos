import { describe, expect, it } from 'vitest'
import type { Compra } from './comprasApi'
import type { EstadoCosto } from './costoImpuestos'
import { elegirSegmento, escribirOtros, fechaCorta, fichaProveedorDeRuta, segmentoDe, ultimasCompras } from './proveedorFicha'

const FINAL: EstadoCosto = { modo: 'FINAL', ivaPb: 2100, otros: '0', neto: '' }

describe('ficha de proveedor: impuestos segmentados (RF-92)', () => {
  it('elegir un IVA pasa a «falta sumar» y «Ya incluidos» vuelve al precio final sin otros', () => {
    const s = elegirSegmento(FINAL, 'iva105')
    expect(s).toMatchObject({ modo: 'SUMAR', ivaPb: 1050 })
    expect(segmentoDe(s)).toBe('iva105')
    const f = elegirSegmento({ ...s, otros: '3' }, 'incluidos')
    expect(f).toMatchObject({ modo: 'FINAL', otros: '0' })
  })
  it('otros con «Ya incluidos» pasa a falta sumar sin IVA; sin segmento marcado', () => {
    const e = escribirOtros(FINAL, '3')
    expect(e).toMatchObject({ modo: 'SUMAR', ivaPb: 0, otros: '3' })
    expect(segmentoDe(e)).toBeNull()
    expect(escribirOtros(FINAL, '0').modo).toBe('FINAL')
    expect(escribirOtros(elegirSegmento(FINAL, 'iva21'), '2,5')).toMatchObject({ modo: 'SUMAR', ivaPb: 2100, otros: '2,5' })
  })
})

describe('ficha de proveedor: compras y ruta', () => {
  const c = (id: number, fecha: string): Compra => ({ id, proveedorId: 1, fecha, numeroComprobante: null, totalCentavos: 100, pedidoId: null, items: [] })
  it('las últimas 10, más nuevas primero', () => {
    const todas = Array.from({ length: 12 }, (_, i) => c(i + 1, `2026-12-${String(i + 1).padStart(2, '0')}`))
    const r = ultimasCompras(todas)
    expect(r).toHaveLength(10)
    expect(r[0]?.id).toBe(12)
    expect(fechaCorta('2026-12-15')).toBe('15/12/26')
  })
  it('rutas de la ficha', () => {
    expect(fichaProveedorDeRuta(['proveedores', 'nuevo'])).toBe('nuevo')
    expect(fichaProveedorDeRuta(['proveedores', '12'])).toBe(12)
    expect(fichaProveedorDeRuta(['proveedores'])).toBeNull()
    expect(fichaProveedorDeRuta(['proveedores', 'x'])).toBeNull()
    expect(fichaProveedorDeRuta(['12'])).toBeNull()
  })
})
