// T-DIS-04 carril A: atajos de valores (Pesable y Genérico) y entrada de gramos. Centavos y gramos enteros.
import { describe, expect, it } from 'vitest'
import { gramosPorImporte, importeLinea, parsearCentavos, parsearGramosEnteros } from './dinero'
import {
  aplicarTeclaGramos,
  ATAJOS_IMPORTE,
  ATAJOS_PESO,
  entradaDeAtajoImporte,
  entradaGramosDesdeTexto,
  formatearGramos,
  formatearGramosEntrada,
} from './atajosValores'

describe('atajos del lienzo', () => {
  it('peso: 100 g, 250 g, 500 g y 1 kg', () => {
    expect(ATAJOS_PESO.map((a) => a.rotulo)).toEqual(['100 g', '250 g', '500 g', '1 kg'])
    expect(ATAJOS_PESO.map((a) => a.gramos)).toEqual([100, 250, 500, 1000])
  })

  it('importe: $500, $1.000 y $2.000 en centavos enteros', () => {
    expect(ATAJOS_IMPORTE.map((a) => a.rotulo)).toEqual(['$500', '$1.000', '$2.000'])
    expect(ATAJOS_IMPORTE.map((a) => a.centavos)).toEqual([50_000, 100_000, 200_000])
    expect(ATAJOS_IMPORTE.map((a) => entradaDeAtajoImporte(a))).toEqual(['500', '1000', '2000'])
    expect(ATAJOS_IMPORTE.map((a) => parsearCentavos(entradaDeAtajoImporte(a)))).toEqual([50_000, 100_000, 200_000])
  })

  it('RN-06: 250 g de $12.000/kg son $3.000, y $3.000 vuelven a 250 g', () => {
    const g = ATAJOS_PESO[1].gramos
    expect(importeLinea(1_200_000, g)).toBe(300_000)
    expect(gramosPorImporte(300_000, 1_200_000)).toBe(250)
  })
})

describe('entrada de gramos', () => {
  it.each([
    ['', ''],
    ['abc', ''],
    ['250', '250'],
    ['1.250', '1250'],
    ['0250', '250'],
    ['0', '0'],
    ['250 g', '250'],
    ['12345678', '1234567'],
  ])('%j → %j', (texto, esperado) => {
    expect(entradaGramosDesdeTexto(texto)).toBe(esperado)
  })

  it.each([
    ['', ''],
    ['250', '250'],
    ['1000', '1.000'],
    ['1000000', '1.000.000'],
  ])('formatearGramosEntrada %j → %j', (entrada, esperado) => {
    expect(formatearGramosEntrada(entrada)).toBe(esperado)
  })

  it('lo que sale lo entiende parsearGramosEnteros', () => {
    expect(parsearGramosEnteros(entradaGramosDesdeTexto('1.250'))).toBe(1250)
    expect(parsearGramosEnteros(entradaGramosDesdeTexto(formatearGramosEntrada('1000000')))).toBe(1_000_000)
  })

  it('formatearGramos para el recuadro', () => {
    expect(formatearGramos(250)).toBe('250 g')
    expect(formatearGramos(999)).toBe('999 g')
    expect(formatearGramos(1000)).toBe('1,000 kg')
    expect(formatearGramos(1_250_000)).toBe('1250,000 kg')
    expect(formatearGramos(0)).toBe('0 g')
    expect(() => formatearGramos(1.5)).toThrow(RangeError)
  })

  it('teclado en pantalla: dígitos, 00 y retroceso', () => {
    expect(aplicarTeclaGramos('', '2')).toBe('2')
    expect(aplicarTeclaGramos('2', '5')).toBe('25')
    expect(aplicarTeclaGramos('25', '0')).toBe('250')
    expect(aplicarTeclaGramos('1', '00')).toBe('100')
    expect(aplicarTeclaGramos('', '0')).toBe('0')
    expect(aplicarTeclaGramos('0', '5')).toBe('5')
    expect(aplicarTeclaGramos('250', '⌫')).toBe('25')
    expect(aplicarTeclaGramos('', '⌫')).toBe('')
    expect(aplicarTeclaGramos('1234567', '8')).toBe('1234567')
  })
})
