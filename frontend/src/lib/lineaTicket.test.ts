// T-DIS-05 tanda 2: textos de la línea del ticket como el diseño (RF-60).
import { describe, expect, it } from 'vitest'
import { cantidadVisible, detalleLinea, puedeSumar } from './lineaTicket'

const base = { tipo: 'PRODUCTO', cantidadMilesimas: 1000, unidadesPorPack: 1, precioUnitarioCentavos: 110_000, productoId: 7 } as const

describe('lineaTicket', () => {
  it('cantidad: «3×» solo si es más de uno', () => {
    expect(cantidadVisible(base)).toBe('')
    expect(cantidadVisible({ ...base, cantidadMilesimas: 3000 })).toBe('3×')
    expect(cantidadVisible({ ...base, tipo: 'PESABLE', cantidadMilesimas: 250 })).toBe('')
  })
  it('detalle: solo cuando aporta', () => {
    expect(detalleLinea(base)).toBe('')
    expect(detalleLinea({ ...base, cantidadMilesimas: 3000 })).toBe('$1.100 c/u')
    expect(detalleLinea({ ...base, unidadesPorPack: 6, precioUnitarioCentavos: 400_000 })).toBe('Pack de 6')
    expect(detalleLinea({ ...base, tipo: 'GENERICO', productoId: null })).toBe('Importe libre')
    expect(detalleLinea({ ...base, tipo: 'PESABLE', cantidadMilesimas: 250, precioUnitarioCentavos: 1_200_000 })).toBe('0,250 kg × $12.000/kg')
  })
  it('+ solo en productos comunes y packs', () => {
    expect(puedeSumar(base)).toBe(true)
    expect(puedeSumar({ ...base, unidadesPorPack: 6 })).toBe(true)
    for (const tipo of ['PESABLE', 'GENERICO', 'AJUSTE', 'SENA', 'ENVASE'] as const) expect(puedeSumar({ ...base, tipo })).toBe(false)
  })
})
