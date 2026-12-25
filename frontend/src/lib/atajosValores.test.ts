// T-DIS-04 carril A: atajos de valores (Pesable y Genérico) y entrada de gramos. Centavos y gramos enteros.
import { describe, expect, it } from 'vitest'
import { gramosPorImporte, importeLinea, parsearCentavos, parsearGramosEnteros } from './dinero'
import {
  aplicarTeclaGramos,
  ATAJOS_IMPORTE,
  ATAJOS_PESO,
  avisoGramos,
  editarGramos,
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

// RF-29, RN-06 (auditoría 2026-12-25, I2): «1,5» no puede cargar 15 gramos.
describe('gramos con coma o punto', () => {
  /** Tecleo de a una tecla sobre el campo, con lo que se ve reescrito en cada paso. */
  const teclear = (texto: string, desde = ''): string =>
    [...texto].reduce(
      (e, c) => editarGramos(formatearGramosEntrada(e) + c, { inputType: 'insertText', data: c }, e),
      desde,
    )

  it.each(['1,5', '1.5', '125,5', '1,500', '1,', '12.50', '1.2500.', '..5'])('%j no pega los dígitos ni vale', (texto) => {
    expect(teclear(texto)).toMatch(/[.,]/)
    expect(parsearGramosEnteros(teclear(texto))).toBeNull()
    expect(parsearGramosEnteros(editarGramos(texto, {}, '250'))).toBeNull()
  })

  it.each([
    ['1.250', 1250],
    ['1250', 1250],
    ['12500', 12500],
    ['1.000.000', 1_000_000],
    ['250', 250],
  ])('%j son %i g, tecleado o pegado', (texto, gramos) => {
    expect(parsearGramosEnteros(teclear(texto))).toBe(gramos)
    expect(parsearGramosEnteros(editarGramos(texto, { inputType: 'insertFromPaste' }, '99'))).toBe(gramos)
  })

  it('el punto que pone la pantalla no molesta al borrar ni al corregir en el medio', () => {
    expect(editarGramos('1.25', { inputType: 'deleteContentBackward', data: null }, '1250')).toBe('125')
    expect(editarGramos('1.2350', { inputType: 'insertText', data: '3' }, '1250')).toBe('12350')
  })

  it('lo tecleado queda a la vista y al borrar la coma vuelve a valer', () => {
    expect(formatearGramosEntrada(teclear('1,5'))).toBe('1,5')
    expect(editarGramos('1,', { inputType: 'deleteContentBackward', data: null }, '1,5')).toBe('1,')
    expect(editarGramos('1', { inputType: 'deleteContentBackward', data: null }, '1,')).toBe('1')
  })

  it('avisa con la coma o un punto que no separa miles, no a mitad de «1.250»', () => {
    const aviso = 'Escribí los gramos enteros: un kilo y medio son 1500.'
    for (const e of ['1,', '1,5', '1.2.', '1234.', '.']) expect(avisoGramos(e), e).toBe(aviso)
    for (const e of ['', '1250', '1.', '1.2', '1.25', '1.000.0']) expect(avisoGramos(e), e).toBeNull()
  })
})
