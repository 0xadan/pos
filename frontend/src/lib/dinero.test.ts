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
//   // T-PC1-12 (RF-29, RF-63, RN-06, RNF-12, CP-40, HU-02):
//   export const MAX_GRAMOS_PESABLE = 1_000_000
//   export function importeLinea(precioCentavos: number, cantidadMilesimas: number): number
//   export function gramosPorImporte(importeCentavos: number, precioKgCentavos: number): number
//   export function precioCada100g(precioKgCentavos: number): number
//   export function parsearGramosEnteros(texto: string): number | null
//   export function formatearKg(gramosMilesimas: number): string
//   export function centavosAEntrada(centavos: number): string
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import {
  MAX_GRAMOS_PESABLE,
  MAX_IMPORTE_CENTAVOS,
  centavosAEntrada,
  formatearCantidadEntera,
  formatearKg,
  formatearPantalla,
  gramosPorImporte,
  importeLinea,
  parsearCentavos,
  parsearGramosEnteros,
  parsearMultiplicador,
  precioCada100g,
  precioPack,
} from './dinero'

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
    for (const prohibido of [
      'parseFloat',
      'Number.parseFloat',
      'toFixed',
      'toExponential',
      'toPrecision',
      'Math.round',
      'Math.floor',
      'Math.ceil',
      'Math.trunc',
      'Math.fround',
    ]) {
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

interface VectorPesables {
  importe_linea: Array<{
    nombre: string
    precio_kg_centavos: number
    gramos_milesimas: number
    esperado_centavos: number
  }>
  gramos_por_importe: Array<{
    nombre: string
    importe_centavos: number
    precio_kg_centavos: number
    esperado_gramos: number
    subtotal_esperado_centavos: number
    no_recalcula: boolean
  }>
  precio_cada_100g: Array<{
    nombre: string
    precio_kg_centavos: number
    esperado_centavos: number
  }>
}

function leerObjeto<T>(archivo: string): T {
  const ruta = new URL(`../../../testdata/dinero/${archivo}`, import.meta.url)
  return JSON.parse(readFileSync(ruta, 'utf8')) as T
}

// RF-29, RF-63, RN-06, RNF-12, CP-40, HU-02: vectores compartidos Go ↔ frontend
// en testdata/dinero/pesables.json usando aritmética entera BigInt sin float.
describe('pesables: vectores compartidos de pesables.json', () => {
  const vectores = leerObjeto<VectorPesables>('pesables.json')

  it('el archivo tiene los vectores esperados e incluye CP-40', () => {
    expect(vectores.importe_linea.length).toBeGreaterThanOrEqual(10)
    expect(vectores.gramos_por_importe.length).toBeGreaterThanOrEqual(8)
    expect(vectores.precio_cada_100g.length).toBeGreaterThanOrEqual(5)
    expect(
      vectores.gramos_por_importe.some(
        (c) =>
          c.importe_centavos === 100_000 &&
          c.precio_kg_centavos === 1_200_000 &&
          c.esperado_gramos === 83 &&
          c.subtotal_esperado_centavos === 100_000 &&
          c.no_recalcula,
      ),
    ).toBe(true)
  })

  for (const c of vectores.importe_linea) {
    it(`importeLinea: ${c.nombre}`, () => {
      const got = importeLinea(c.precio_kg_centavos, c.gramos_milesimas)
      expect(got).toBe(c.esperado_centavos)
      expect(Number.isSafeInteger(got)).toBe(true)
    })
  }

  for (const c of vectores.gramos_por_importe) {
    it(`gramosPorImporte: ${c.nombre}`, () => {
      const got = gramosPorImporte(c.importe_centavos, c.precio_kg_centavos)
      expect(got).toBe(c.esperado_gramos)
      expect(Number.isSafeInteger(got)).toBe(true)
      expect(c.subtotal_esperado_centavos).toBe(c.importe_centavos)
      if (c.no_recalcula) {
        expect(importeLinea(c.precio_kg_centavos, got)).not.toBe(c.subtotal_esperado_centavos)
      }
    })
  }

  for (const c of vectores.precio_cada_100g) {
    it(`precioCada100g: ${c.nombre}`, () => {
      const got = precioCada100g(c.precio_kg_centavos)
      expect(got).toBe(c.esperado_centavos)
      expect(Number.isSafeInteger(got)).toBe(true)
    })
  }

  it('rechaza precios/importes inválidos, no enteros y desbordes fuera de safe integer', () => {
    expect(() => importeLinea(-1, 250)).toThrow(RangeError)
    expect(() => importeLinea(1200, 1.5)).toThrow(RangeError)
    expect(() => importeLinea(Number.MAX_SAFE_INTEGER, 2000)).toThrow(RangeError)
    expect(() => gramosPorImporte(100_000, 0)).toThrow(RangeError)
    expect(() => gramosPorImporte(100_000, -1200)).toThrow(RangeError)
    expect(() => gramosPorImporte(-1, 1_200_000)).toThrow(RangeError)
    expect(() => gramosPorImporte(100.5, 1_200_000)).toThrow(RangeError)
    expect(() => gramosPorImporte(Number.MAX_SAFE_INTEGER, 1)).toThrow(RangeError)
    expect(() => precioCada100g(-1)).toThrow(RangeError)
    expect(() => precioCada100g(120.5)).toThrow(RangeError)
  })
})

// RF-63, RNF-12, HU-02: parseo estricto de gramos enteros (1..1.000.000).
describe('parsearGramosEnteros: enteros positivos 1..1.000.000', () => {
  it('acepta enteros 1..1.000.000 con espacios y ceros a la izquierda', () => {
    expect(MAX_GRAMOS_PESABLE).toBe(1_000_000)
    expect(parsearGramosEnteros('1')).toBe(1)
    expect(parsearGramosEnteros('83')).toBe(83)
    expect(parsearGramosEnteros('250')).toBe(250)
    expect(parsearGramosEnteros(' 0250 ')).toBe(250)
    expect(parsearGramosEnteros('1500')).toBe(1500)
    expect(parsearGramosEnteros('1000000')).toBe(1_000_000)
  })

  it('rechaza vacío, 0, negativos, decimales, unidades, exceso y desbordes', () => {
    for (const malo of [
      '',
      '   ',
      '0',
      '00',
      '-1',
      '-250',
      '+250',
      '0,250',
      '250.5',
      '250,0',
      '1000001',
      'abc',
      '250g',
      '999999999999999999999',
    ]) {
      expect(parsearGramosEnteros(malo), `parsearGramosEnteros(${JSON.stringify(malo)})`).toBeNull()
    }
  })
})

// RF-63, HU-02, RNF-12: formato de kg en pesables (sin "x" delante).
describe('formatearKg: milésimas a kg con coma', () => {
  it('formatea pesables incluyendo 1,000 kg exacto y sub-kilo', () => {
    expect(formatearKg(0)).toBe('0,000 kg')
    expect(formatearKg(1)).toBe('0,001 kg')
    expect(formatearKg(83)).toBe('0,083 kg')
    expect(formatearKg(250)).toBe('0,250 kg')
    expect(formatearKg(1000)).toBe('1,000 kg')
    expect(formatearKg(1500)).toBe('1,500 kg')
    expect(formatearKg(12500)).toBe('12,500 kg')
  })

  it('rechaza negativos y no enteros', () => {
    expect(() => formatearKg(-1)).toThrow(RangeError)
    expect(() => formatearKg(250.5)).toThrow(RangeError)
    expect(() => formatearKg(Number.NaN)).toThrow(RangeError)
  })
})

// RF-29, RF-63, CP-40, RNF-12: formato editable para el campo de importe.
describe('centavosAEntrada: edición bidireccional de importes', () => {
  it('convierte centavos enteros a texto editable y preserva ida y vuelta con parsearCentavos', () => {
    const casos: Array<[number, string]> = [
      [0, '0'],
      [50, '0,50'],
      [100, '1'],
      [12_505, '125,05'],
      [12_550, '125,50'],
      [100_000, '1000'],
      [300_000, '3000'],
      [MAX_IMPORTE_CENTAVOS, '100000000'],
    ]
    for (const [centavos, texto] of casos) {
      expect(centavosAEntrada(centavos)).toBe(texto)
      expect(parsearCentavos(centavosAEntrada(centavos))).toBe(centavos)
    }
  })

  it('rechaza negativos y no enteros', () => {
    expect(() => centavosAEntrada(-1)).toThrow(RangeError)
    expect(() => centavosAEntrada(100.5)).toThrow(RangeError)
    expect(() => centavosAEntrada(Number.NaN)).toThrow(RangeError)
  })
})

// RF-34 RNF-12 (revisión F4 de T-PC1-13): precio de un pack igual que el
// ticket del backend: propio si lo tiene; si no, unidades × unitario (BigInt).
describe('precioPack: propio o N × unitario', () => {
  it('con precio propio devuelve ese', () => {
    expect(precioPack(6, 100_000, 500_000)).toBe(500_000)
    expect(precioPack(6, 100_000, 0)).toBe(0)
  })
  it('sin precio propio multiplica con enteros', () => {
    expect(precioPack(6, 100_000, null)).toBe(600_000)
    expect(precioPack(12, 12_345, null)).toBe(148_140)
    expect(precioPack(1, 999, null)).toBe(999)
  })
  it('rechaza no enteros, negativos, unidades < 1 y desborde', () => {
    expect(() => precioPack(0, 100, null)).toThrow(RangeError)
    expect(() => precioPack(2, -1, null)).toThrow(RangeError)
    expect(() => precioPack(2, 1.5, null)).toThrow(RangeError)
    expect(() => precioPack(2, 100, -5)).toThrow(RangeError)
    expect(() => precioPack(3, Number.MAX_SAFE_INTEGER, null)).toThrow(RangeError)
  })
})
