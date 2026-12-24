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
  // RF-40 CP-43
  it('precio desde el margen va al peso más cercano', () => {
    expect(precioDesdeMargen(130_000, 50)).toBe(195_000)
    expect(precioDesdeMargen(157_300, 30)).toBe(204_500) // $2.044,90
    expect(precioDesdeMargen(100_003, 10)).toBe(110_000) // $1.100,033 baja
    expect(precioDesdeMargen(157_303, 0)).toBe(157_400) // el redondeo no baja del costo
    expect(precioDesdeMargen(157_303, -10)).toBe(141_600) // margen negativo: sin piso
    expect(precioDesdeMargen(157_350, 0)).toBe(157_400) // la mitad sube
    expect(precioDesdeMargen(10, 0)).toBe(100) // nunca 0
    expect(precioDesdeMargen(0, 30)).toBe(0)
  })
})
