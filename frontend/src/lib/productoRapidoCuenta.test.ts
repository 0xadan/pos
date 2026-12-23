import { describe, expect, it } from 'vitest'
import { costoFinalCentavos, margenPorcentaje, precioDesdeMargen } from './productoRapidoCuenta'

describe('productoRapidoCuenta', () => {
  it('costo final: incluido no cambia; con IVA suma y redondea al centavo', () => {
    expect(costoFinalCentavos(130_000, 0)).toBe(130_000)
    expect(costoFinalCentavos(130_000, 2100)).toBe(157_300)
    expect(costoFinalCentavos(1_001, 1050)).toBe(1_106)
  })
  it('margen sobre el costo final (lienzo: $1.950 sobre $1.300 = 50 %)', () => {
    expect(margenPorcentaje(195_000, 130_000)).toBe(50)
    expect(margenPorcentaje(195_000, 0)).toBeNull()
  })
  it('precio desde el margen sube al peso', () => {
    expect(precioDesdeMargen(130_000, 50)).toBe(195_000)
    expect(precioDesdeMargen(157_300, 30)).toBe(204_500)
  })
})
