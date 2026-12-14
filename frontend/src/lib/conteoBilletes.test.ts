// Conteo por billete de la declaración y del Cierre Z (T-DIS-04 carril C; relevamiento §11; decisión 7 del
// Dueño: denominaciones del lienzo + $5.000, $200 y $100). RF-20, RN-22: el total va al backend como
// `contado_efectivo_centavos`; el detalle no se guarda. Todo en centavos enteros.
import { describe, expect, it } from 'vitest'
import { FILAS_CONTEO, parsearCantidadBilletes, subtotalFila, totalContado, type TextosConteo } from './conteoBilletes'

describe('conteoBilletes: filas (decisión 7)', () => {
  it('las filas del lienzo más $5.000, $200 y $100, de mayor a menor, y Monedas al final', () => {
    expect(FILAS_CONTEO.map((f) => f.rotulo)).toEqual([
      '$20.000',
      '$10.000',
      '$5.000',
      '$2.000',
      '$1.000',
      '$500',
      '$200',
      '$100',
      'Monedas',
    ])
    expect(FILAS_CONTEO.map((f) => f.denominacionCentavos)).toEqual([
      2_000_000, 1_000_000, 500_000, 200_000, 100_000, 50_000, 20_000, 10_000, null,
    ])
  })

  it('cada fila tiene un id único', () => {
    expect(new Set(FILAS_CONTEO.map((f) => f.id)).size).toBe(FILAS_CONTEO.length)
  })
})

describe('conteoBilletes: parsearCantidadBilletes', () => {
  const casos: Array<[string, number | null]> = [
    ['', 0],
    ['   ', 0],
    ['0', 0],
    ['5', 5],
    [' 12 ', 12],
    ['007', 7],
    ['99999', 99_999],
    ['100000', null],
    ['1,5', null],
    ['1.5', null],
    ['-1', null],
    ['abc', null],
    ['1e3', null],
  ]
  for (const [texto, esperado] of casos) {
    it(`«${texto}» → ${esperado}`, () => expect(parsearCantidadBilletes(texto)).toBe(esperado))
  }
})

describe('conteoBilletes: subtotalFila', () => {
  const veinteMil = FILAS_CONTEO[0]
  const monedas = FILAS_CONTEO[FILAS_CONTEO.length - 1]

  it('billete: cantidad × denominación', () => {
    expect(subtotalFila(veinteMil, '5')).toBe(10_000_000)
  })
  it('billete vacío → 0', () => expect(subtotalFila(veinteMil, '')).toBe(0))
  it('billete inválido → null', () => expect(subtotalFila(veinteMil, '2,5')).toBeNull())
  it('Monedas es un importe, no una cantidad', () => {
    expect(subtotalFila(monedas, '350')).toBe(35_000)
    expect(subtotalFila(monedas, '350,50')).toBe(35_050)
    expect(subtotalFila(monedas, '')).toBe(0)
    expect(subtotalFila(monedas, 'x')).toBeNull()
  })

  // T-DIS-04 F4: Monedas se lee como los demás importes (montoEntrada): el punto es de miles, la coma el decimal.
  it('Monedas: el punto es separador de miles, como en el cobro y el Ajuste', () => {
    expect(subtotalFila(monedas, '2.50')).toBe(25_000)
    expect(subtotalFila(monedas, '1.250')).toBe(125_000)
    expect(subtotalFila(monedas, '$1.250,5')).toBe(125_050)
    expect(subtotalFila(monedas, '2,')).toBe(200)
    expect(subtotalFila(monedas, '2,5')).toBe(250)
  })
  it('el resultado es siempre un entero', () => {
    for (const f of FILAS_CONTEO) expect(Number.isSafeInteger(subtotalFila(f, '3'))).toBe(true)
  })
})

describe('conteoBilletes: totalContado', () => {
  it('lienzo: 5 × $20.000 + 1 × $10.000 + 1 × $2.000 = $112.000', () => {
    const textos: TextosConteo = { b20000: '5', b10000: '1', b2000: '1' }
    expect(totalContado(textos)).toEqual({ totalCentavos: 11_200_000, invalida: null })
  })
  it('todas las filas, con monedas con centavos', () => {
    const textos: TextosConteo = {
      b20000: '1',
      b10000: '1',
      b5000: '1',
      b2000: '1',
      b1000: '1',
      b500: '1',
      b200: '1',
      b100: '1',
      monedas: '12,30',
    }
    expect(totalContado(textos)).toEqual({ totalCentavos: 3_880_000 + 1_230, invalida: null })
  })
  it('vacío → $0 (se puede declarar un cajón vacío)', () => {
    expect(totalContado({})).toEqual({ totalCentavos: 0, invalida: null })
  })
  it('una fila inválida: devuelve su id y suma solo las válidas', () => {
    expect(totalContado({ b20000: '1', b500: 'dos' })).toEqual({ totalCentavos: 2_000_000, invalida: 'b500' })
  })
  it('la primera fila inválida en el orden de la tabla', () => {
    expect(totalContado({ monedas: 'x', b100: '-1' }).invalida).toBe('b100')
  })
  it('máximos: 99.999 billetes de cada uno siguen siendo enteros seguros', () => {
    const textos: TextosConteo = {}
    for (const f of FILAS_CONTEO) textos[f.id] = f.denominacionCentavos === null ? '99999999' : '99999'
    const r = totalContado(textos)
    expect(r.invalida).toBeNull()
    expect(Number.isSafeInteger(r.totalCentavos)).toBe(true)
    expect(r.totalCentavos).toBe(99_999 * 3_880_000 + 9_999_999_900)
  })
})
