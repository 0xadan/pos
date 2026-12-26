import { describe, expect, it } from 'vitest'
import { costoFinalCentavos, margenDesdeTexto, margenPb, precioDesdeMargen } from './productoRapidoCuenta'

describe('productoRapidoCuenta', () => {
  it('costo final: incluido no cambia; con IVA suma y redondea al centavo', () => {
    expect(costoFinalCentavos(130_000, 0)).toBe(130_000)
    expect(costoFinalCentavos(130_000, 2100)).toBe(157_300)
    expect(costoFinalCentavos(1_001, 1050)).toBe(1_106)
  })
  it('margen sobre el costo final (lienzo: $1.950 sobre $1.300 = 50 %)', () => {
    expect(margenPb(195_000, 130_000)).toBe(5_000)
    expect(margenPb(195_000, 0)).toBeNull()
  })
  // RF-40 CP-43
  it('precio desde el margen va al peso más cercano', () => {
    expect(precioDesdeMargen(130_000, 5_000)).toBe(195_000)
    expect(precioDesdeMargen(157_300, 3_000)).toBe(204_500) // $2.044,90
    expect(precioDesdeMargen(100_003, 1_000)).toBe(110_000) // $1.100,033 baja
    expect(precioDesdeMargen(157_303, 0)).toBe(157_400) // el redondeo no baja del costo
    expect(precioDesdeMargen(157_303, -1_000)).toBe(141_600) // margen negativo: sin piso
    expect(precioDesdeMargen(157_350, 0)).toBe(157_400) // la mitad sube
    expect(precioDesdeMargen(10, 0)).toBe(100) // nunca 0
    expect(precioDesdeMargen(0, 3_000)).toBe(0)
  })
  // RF-40 (M236): 12,5 % es 12,5 %, no 125 %.
  it('margen con decimales: precio desde 12,5 % y margen real con un decimal', () => {
    expect(precioDesdeMargen(100_000, 1_250)).toBe(112_500)
    expect(margenPb(112_500, 100_000, 10)).toBe(1_250)
    expect(margenPb(112_500, 100_000)).toBe(1_300) // sin decimales, al % entero
  })
  it('el texto del margen conserva la coma y un decimal; el punto vale como coma', () => {
    expect(margenDesdeTexto('12,')).toBe('12,')
    expect(margenDesdeTexto('12,5')).toBe('12,5')
    expect(margenDesdeTexto('12.5')).toBe('12,5')
    expect(margenDesdeTexto('12,57')).toBe('12,5')
    expect(margenDesdeTexto(',5')).toBe('0,5')
    expect(margenDesdeTexto('35 %')).toBe('35')
    expect(margenDesdeTexto('12345')).toBe('1234')
    expect(margenDesdeTexto('')).toBe('')
  })
})
