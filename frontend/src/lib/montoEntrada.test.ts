// T-DIS-05 tanda 4: el monto que se escribe en pesos (RNF-12: sin float; el valor sale en centavos enteros).
import { describe, expect, it } from 'vitest'
import { parsearCentavos } from './dinero'
import { conComaDecimal, entradaDesdeTexto, formatearEntrada, sinComaFinal } from './montoEntrada'

describe('entradaDesdeTexto', () => {
  it.each([
    ['', ''],
    ['abc', ''],
    ['2', '2'],
    ['20000', '20000'],
    ['$20.000', '20000'],
    ['13.000', '13000'],
    ['$1.250,50', '1250,50'],
    ['1250,5', '1250,5'],
    ['1250,', '1250,'],
    [',5', '0,5'],
    ['007', '7'],
    ['0', '0'],
    ['1250,567', '1250,56'],
    ['1,2,3', '1,23'],
    ['  $ 3.000 ', '3000'],
    ['-500', '500'],
    ['1234567890123', '123456789'],
  ])('%j → %j', (texto, esperado) => {
    expect(entradaDesdeTexto(texto)).toBe(esperado)
  })

  it('lo que sale sin coma final lo entiende parsearCentavos, en centavos enteros', () => {
    expect(parsearCentavos(entradaDesdeTexto('$1.250,5'))).toBe(125050)
    expect(parsearCentavos(sinComaFinal(entradaDesdeTexto('$20.000,')))).toBe(2000000)
  })
})

describe('formatearEntrada', () => {
  it.each([
    ['', ''],
    ['2', '$2'],
    ['20', '$20'],
    ['200', '$200'],
    ['2000', '$2.000'],
    ['20000', '$20.000'],
    ['25000', '$25.000'],
    ['1234567', '$1.234.567'],
    ['1250,5', '$1.250,5'],
    ['1250,50', '$1.250,50'],
    ['1250,', '$1.250,'],
    ['0,5', '$0,5'],
    ['0', '$0'],
  ])('%j → %j', (entrada, esperado) => {
    expect(formatearEntrada(entrada)).toBe(esperado)
  })

  it('es estable: formatear lo ya formateado no cambia nada', () => {
    for (const e of ['20000', '1250,5', '1250,', '999999999']) {
      expect(entradaDesdeTexto(formatearEntrada(e))).toBe(e)
      expect(formatearEntrada(formatearEntrada(e))).toBe(formatearEntrada(e))
    }
  })
})

describe('coma', () => {
  it('sinComaFinal quita solo la coma del final', () => {
    expect(sinComaFinal('1250,')).toBe('1250')
    expect(sinComaFinal('1250,5')).toBe('1250,5')
    expect(sinComaFinal('')).toBe('')
  })
  it('conComaDecimal agrega una sola coma', () => {
    expect(conComaDecimal('1250')).toBe('1250,')
    expect(conComaDecimal('1250,5')).toBe('1250,5')
    expect(conComaDecimal('')).toBe('0,')
  })
})
