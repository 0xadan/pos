// T-AND1-02: importes con punto de miles en el celular. Lo que se ve se lee igual al enviarlo.
import { describe, expect, it } from 'vitest'
import { centavosAEntrada } from '../../lib/dinero'
import { leerMonto, montoEditable, montoVisible } from './montoCampo'

describe('monto del celular', () => {
  it.each([
    ['5.200', 520_000, '5.200'],
    ['20.000,00', 2_000_000, '20.000'],
    ['1.234.567,89', 123_456_789, '1.234.567,89'],
    ['5200', 520_000, '5.200'],
    ['5200,5', 520_050, '5.200,50'],
    ['12.50', 1_250, '12,50'],
  ])('%s', (texto, centavos, visible) => {
    expect(leerMonto(texto)).toBe(centavos)
    expect(montoVisible(texto)).toBe(visible)
    expect(leerMonto(montoVisible(texto))).toBe(centavos)
    expect(leerMonto(montoEditable(montoVisible(texto)))).toBe(centavos)
  })

  it('al editar no quedan puntos de miles: borrar una cifra no lo vuelve decimal', () => {
    expect(montoEditable('5.200')).toBe('5200')
    expect(leerMonto(montoEditable('5.200').slice(0, -1))).toBe(52_000)
  })

  it('ida y vuelta desde los centavos', () => {
    for (const c of [1, 99, 100, 123_450, 520_000, 2_000_000, 123_456_789, 10_000_000_000]) {
      expect(leerMonto(montoVisible(centavosAEntrada(c)))).toBe(c)
    }
  })

  it('lo que no se entiende queda como se escribió, sin valor', () => {
    for (const t of ['', '5,200', '1.234.5', 'abc']) {
      expect(montoVisible(t)).toBe(t)
      expect(montoEditable(t)).toBe(t)
      expect(leerMonto(t)).toBeNull()
    }
  })
})
