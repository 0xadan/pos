// F-106/F-107: miles, decimales sin ceros, porcentajes y signo menos, en un solo lugar. Los esperados son lo que
// daban las copias sueltas.
import { describe, expect, it } from 'vitest'
import { decimasDePb, formatearConMenos, formatearKgCorto, formatearRestado, fraccionSinCeros, miles, porcentajeSinCeros } from './dinero'

describe('miles', () => {
  it.each([
    [0, '0'],
    [999, '999'],
    [1000, '1.000'],
    [1234567, '1.234.567'],
    [-1234, '-1.234'],
  ])('%s', (n, texto) => {
    expect(miles(n)).toBe(texto)
    expect(miles(String(n))).toBe(texto)
    expect(n.toLocaleString('es-AR')).toBe(texto)
  })
})

describe('kilos y decimales sin ceros', () => {
  it.each([
    [0, '0 kg'],
    [250, '0,25 kg'],
    [1000, '1 kg'],
    [1500, '1,5 kg'],
    [10_000, '10 kg'],
    [1_234_005, '1234,005 kg'],
  ])('%s', (m, texto) => expect(formatearKgCorto(m)).toBe(texto))

  it('no acepta negativos, como formatearKg', () => expect(() => formatearKgCorto(-1)).toThrow(RangeError))

  it.each([
    [0, ''],
    [5, '005'],
    [50, '05'],
    [500, '5'],
    [200n, '2'],
  ])('fracción %s', (resto, texto) => expect(fraccionSinCeros(resto)).toBe(texto))
})

describe('porcentajes desde puntos básicos', () => {
  it.each([
    [0, '0'],
    [5, '0,05'],
    [99, '0,99'],
    [1000, '10'],
    [1050, '10,5'],
    [825, '8,25'],
    [820, '8,2'],
    [805, '8,05'],
  ])('%s', (pb, texto) => expect(porcentajeSinCeros(pb)).toBe(texto))

  it.each([
    [0, 0],
    [4, 0],
    [5, 1],
    [1234, 123],
    [1235, 124],
    [-1235, 124],
  ])('décimas de %s: la mitad se aleja de cero', (pb, d) => expect(decimasDePb(pb)).toBe(d))
})

describe('signo menos', () => {
  it('con U+2212, pegado o con espacio', () => {
    expect(formatearRestado(450_000)).toBe('−$4.500')
    expect(formatearRestado(450_000, true)).toBe('− $4.500')
    expect(formatearRestado(0, true)).toBe('− $0')
    expect(formatearConMenos(-3000)).toBe('−$30')
    expect(formatearConMenos(-3000, true)).toBe('− $30')
    expect(formatearConMenos(3000, true)).toBe('$30')
    expect(formatearConMenos(0)).toBe('$0')
  })
})
