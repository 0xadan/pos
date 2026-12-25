// T-DIS-05 tanda 4: el monto que se escribe en pesos (RNF-12: sin float; el valor sale en centavos enteros).
import { describe, expect, it } from 'vitest'
import { parsearCentavos } from './dinero'
import { comaEnCursor, conComaDecimal, entradaDesdeTexto, esPuntoNumerico, formatearEntrada, marcaPuntoDecimal, sinComaFinal } from './montoEntrada'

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

// Auditoría 2026-12-25, I1: «1.250» con el teclado principal son miles; con el numérico es coma y se avisa.
describe('punto del numérico', () => {
  const tecla = (key: string, code: string, ctrlKey = false) => ({ key, code, ctrlKey, altKey: false, metaKey: false })
  it('solo el «.» del numérico es la coma decimal', () => {
    expect(esPuntoNumerico(tecla('.', 'NumpadDecimal'))).toBe(true)
    expect(esPuntoNumerico(tecla('.', 'Period'))).toBe(false)
    expect(esPuntoNumerico(tecla('Delete', 'NumpadDecimal'))).toBe(false) // sin Bloq Num es Supr
    expect(esPuntoNumerico(tecla('.', 'NumpadDecimal', true))).toBe(false)
  })
  it.each([
    ['1,250', '1,25'],
    ['$250,500', '250,50'],
    ['1,25', null],
    ['1.250', null],
    ['1.250,567', null],
    ['1250', null],
    ['0,250', null],
    ['', null],
  ])('marcaPuntoDecimal %j → %j', (texto, esperado) => {
    expect(marcaPuntoDecimal(texto)).toBe(esperado)
  })
})

// Relevamiento completo, bajas del comparador: el «.» numérico con todo elegido (como queda al entrar con Tab).
describe('comaEnCursor', () => {
  it.each([
    // todo elegido: reemplaza por «0,» haya coma o no
    ['3300,50', 0, 7, { texto: '0,', cursor: 2 }],
    ['3300', 0, 4, { texto: '0,', cursor: 2 }],
    // cursor al final o en el medio
    ['3300', 4, 4, { texto: '3300,', cursor: 5 }],
    ['3300', 2, 2, { texto: '33,00', cursor: 3 }],
    ['50', 0, 0, { texto: '0,50', cursor: 2 }],
    ['', 0, 0, { texto: '0,', cursor: 2 }],
    // parte elegida
    ['3300', 2, 4, { texto: '33,', cursor: 3 }],
    ['12,50', 2, 5, { texto: '12,', cursor: 3 }],
  ])('%s [%i,%i]', (t, i, f, esperado) => {
    expect(comaEnCursor(t, i, f)).toEqual(esperado)
  })

  it('con una coma fuera de lo elegido no cambia nada', () => {
    expect(comaEnCursor('12,50', 5, 5)).toBeNull()
    expect(comaEnCursor('12,50', 0, 1)).toBeNull()
  })

  it('«0,» y después «5» se entiende como 50 centavos', () => {
    const r = comaEnCursor('3300', 0, 4)!
    expect(parsearCentavos(`${r.texto}5`)).toBe(50)
  })
})
