// RNF-12 (dinero en centavos enteros, sin float) y RF-20 (fondo fijo del
// modal de apertura, C4: de $0 a $100.000.000). Vectores compartidos con Go:
// testdata/dinero/parseo.json (texto → centavos, también los lee
// backend/internal/shared/dinero/parseo_test.go) y testdata/dinero/formato.json
// (centavos → "$1.250,50"). El parseo del frontend es más estricto que el de
// Go: rechaza signos, separadores de miles y más de 2 decimales, así «20.000»
// no abre la caja con $20 (riesgo de miles del plan). T-PC1-09.
//
// Contrato que asumen estas pruebas (frontend/src/lib/dinero.ts):
//
//   export const MAX_IMPORTE_CENTAVOS = 10_000_000_000   // $100.000.000
//   export function formatearPantalla(centavos: number): string  // como dinero.FormatearPantalla de Go
//   // Texto del cajero → centavos (entero), o null si no se entiende o está
//   // fuera de 0..MAX_IMPORTE_CENTAVOS. Acepta espacios alrededor y ',' o '.'
//   // como separador decimal (hasta 2 decimales). Aritmética entera sobre el
//   // texto: nada de parseFloat, Number(…) * 100 ni toFixed.
//   export function parsearCentavos(texto: string): number | null
//   // T-PC1-10 (RF-27, Sección 5, RF-68, RNF-12):
//   export function parsearMultiplicador(texto: string): number | null // enteros 1..1000
//   export function formatearCantidadEntera(milesimas: number): string // 1000 → "1", 250 → "0,250 kg"
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { MAX_IMPORTE_CENTAVOS, formatearCantidadEntera, formatearPantalla, parsearCentavos, parsearMultiplicador } from './dinero'

interface VectorParseo {
  texto: string
  centavos?: number
  invalido?: boolean
}

interface VectorFormato {
  centavos: number
  impreso: string
  pantalla: string
}

function leer<T>(archivo: string): T[] {
  const ruta = new URL(`../../../testdata/dinero/${archivo}`, import.meta.url)
  return JSON.parse(readFileSync(ruta, 'utf8')) as T[]
}

describe('parsearCentavos: vectores compartidos', () => {
  const vectores = leer<VectorParseo>('parseo.json')

  it('hay vectores de los dos tipos', () => {
    expect(vectores.length).toBeGreaterThanOrEqual(20)
    expect(vectores.some((v) => v.invalido)).toBe(true)
    expect(vectores.some((v) => v.centavos !== undefined)).toBe(true)
  })

  for (const v of vectores) {
    it(`${JSON.stringify(v.texto)} → ${v.invalido ? 'inválido' : v.centavos}`, () => {
      const got = parsearCentavos(v.texto)
      if (v.invalido) {
        expect(got).toBeNull()
      } else {
        expect(got).toBe(v.centavos)
        expect(Number.isSafeInteger(got)).toBe(true)
      }
    })
  }
})

describe('parsearCentavos: rechazos propios del frontend', () => {
  it('tope: $100.000.000 entra, un centavo más no', () => {
    expect(MAX_IMPORTE_CENTAVOS).toBe(10_000_000_000)
    expect(parsearCentavos('100000000')).toBe(MAX_IMPORTE_CENTAVOS)
    expect(parsearCentavos('100000000,01')).toBeNull()
    expect(parsearCentavos('100000001')).toBeNull()
    expect(parsearCentavos('999999999999999999999')).toBeNull()
  })

  // «20.000» con 3 decimales: en Go sería $20 (redondea); acá no se entiende.
  const rechazos = [
    '20.000',
    '20,000',
    '2.505',
    '0,001',
    '1.000.000',
    '1,000,000',
    '+5',
    '-5',
    '-0',
    '- 5',
    '−5', // signo menos U+2212
    '5-',
    'Infinity',
    'NaN',
    '0x10',
    '1_000',
    '２０００', // dígitos de ancho completo
    '1' + '0'.repeat(64),
    '0,' + '0'.repeat(64),
  ]
  for (const texto of rechazos) {
    it(`${JSON.stringify(texto)} → inválido`, () => {
      expect(parsearCentavos(texto)).toBeNull()
    })
  }

  it('nunca devuelve NaN ni un número con decimales', () => {
    const textos = ['', '0', '0,5', '1.1', '9,99', '12345,67', 'x', '1,2,3', '.', ',5', '5,', '00,10', ...rechazos]
    for (const t of textos) {
      const got = parsearCentavos(t)
      if (got !== null) {
        expect(Number.isNaN(got)).toBe(false)
        expect(Number.isSafeInteger(got)).toBe(true)
        expect(got).toBeGreaterThanOrEqual(0)
      }
    }
  })

  it('el código no usa aritmética de punto flotante para importes', () => {
    const fuente = readFileSync(new URL('./dinero.ts', import.meta.url), 'utf8')
    for (const prohibido of ['parseFloat', 'toFixed', 'Math.round', 'Number.parseFloat']) {
      expect(fuente, `dinero.ts usa ${prohibido}`).not.toContain(prohibido)
    }
  })
})

describe('formatearPantalla: vectores de formato.json', () => {
  // Los extremos de int64 no entran en un number exacto: se prueban en Go.
  const vectores = leer<VectorFormato>('formato.json').filter((v) => Number.isSafeInteger(v.centavos))

  it('casos del plan', () => {
    expect(formatearPantalla(2_000_000)).toBe('$20.000')
    expect(formatearPantalla(150_050)).toBe('$1.500,50')
    expect(formatearPantalla(0)).toBe('$0')
  })

  for (const v of vectores) {
    it(`${v.centavos} → ${v.pantalla}`, () => {
      expect(formatearPantalla(v.centavos)).toBe(v.pantalla)
    })
  }
})

// RF-27, Sección 5, RNF-12: multiplicador entero positivo 1..1000.
describe('parsearMultiplicador: enteros positivos 1..1000', () => {
  it('acepta enteros 1..1000 con espacios y ceros a la izquierda', () => {
    expect(parsearMultiplicador('1')).toBe(1)
    expect(parsearMultiplicador('3')).toBe(3)
    expect(parsearMultiplicador(' 12 ')).toBe(12)
    expect(parsearMultiplicador('03')).toBe(3)
    expect(parsearMultiplicador('1000')).toBe(1000)
  })

  it('rechaza vacío, 0, negativos, > 1000, decimales, texto y desbordes', () => {
    for (const malo of ['', '   ', '0', '-2', '-1', '1001', '0,5', '1.5', 'abc', '+3', '3*', '999999999999999999999']) {
      expect(parsearMultiplicador(malo), `parsearMultiplicador(${JSON.stringify(malo)})`).toBeNull()
    }
  })
})

// RF-68, RNF-12: formateo de milésimas enteras sin punto flotante.
describe('formatearCantidadEntera: milésimas enteras sin float', () => {
  it('formatea unidades enteras y gramos con aritmética entera', () => {
    expect(formatearCantidadEntera(1000)).toBe('1')
    expect(formatearCantidadEntera(4000)).toBe('4')
    expect(formatearCantidadEntera(0)).toBe('0')
    expect(formatearCantidadEntera(250)).toBe('0,250 kg')
    expect(formatearCantidadEntera(83)).toBe('0,083 kg')
    expect(formatearCantidadEntera(1500)).toBe('1,500 kg')
  })

  it('rechaza valores no enteros o negativos', () => {
    expect(() => formatearCantidadEntera(-1)).toThrow(RangeError)
    expect(() => formatearCantidadEntera(1.5)).toThrow(RangeError)
    expect(() => formatearCantidadEntera(Number.NaN)).toThrow(RangeError)
  })
})
