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
//   // T-PC1-23 (RF-53, RN-04, RNF-12):
//   export function calcularRecargoCuotas(baseCentavos: number, recargoPB: number): number
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import {
  MAX_GRAMOS_PESABLE,
  MAX_IMPORTE_CENTAVOS,
  calcularRecargoCuotas,
  centavosAEntrada,
  costoUnitarioDePack,
  precioDesdeCosto,
  formatearCantidadEntera,
  formatearKg,
  formatearImpreso,
  formatearPantalla,
  gramosPorImporte,
  importeLinea,
  parsearCantidadMilesimas,
  parsearCentavos,
  parsearGramosEnteros,
  parsearMultiplicador,
  parsearPuntosBasicos,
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
    it(`${v.centavos} → ${v.impreso}, siempre con centavos`, () => {
      expect(formatearImpreso(v.centavos)).toBe(v.impreso)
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

// RF-29, RNF-12: porcentaje positivo en puntos básicos (1% = 100 pb, tope 9999,99% < 1_000_000 pb).
describe('parsearPuntosBasicos: porcentajes positivos en puntos básicos', () => {
  it('acepta enteros y hasta 2 decimales con coma o punto y espacios', () => {
    expect(parsearPuntosBasicos('0,01')).toBe(1)
    expect(parsearPuntosBasicos('1')).toBe(100)
    expect(parsearPuntosBasicos('10')).toBe(1000)
    expect(parsearPuntosBasicos('10,5')).toBe(1050)
    expect(parsearPuntosBasicos('10.50')).toBe(1050)
    expect(parsearPuntosBasicos(' 05,25 ')).toBe(525)
    expect(parsearPuntosBasicos('100')).toBe(10_000)
    expect(parsearPuntosBasicos('9999,99')).toBe(999_999)
  })

  it('rechaza vacío, ceros, negativos, 3 decimales, límite >= 1000000 pb y desbordes', () => {
    for (const malo of [
      '',
      '   ',
      '0',
      '0,0',
      '0.00',
      '-5',
      '-0,01',
      '+5',
      '−5',
      '1,234',
      '10.000',
      '10000', // 1_000_000 pb: excede 4 dígitos enteros / 9999,99%
      '10000,01',
      '99999',
      'abc',
      '10%',
      '1,2,3',
      '999999999999999999999',
      '0,' + '0'.repeat(64),
      '1' + '0'.repeat(64),
    ]) {
      expect(parsearPuntosBasicos(malo), `parsearPuntosBasicos(${JSON.stringify(malo)})`).toBeNull()
    }
  })
})

// RF-33, RNF-12: cantidad en milésimas con/sin decimales.
describe('parsearCantidadMilesimas: unidades y pesables sin float', () => {
  it('vacío o solo espacios devuelve 0 en ambos modos', () => {
    expect(parsearCantidadMilesimas('', false)).toBe(0)
    expect(parsearCantidadMilesimas('   ', false)).toBe(0)
    expect(parsearCantidadMilesimas('', true)).toBe(0)
    expect(parsearCantidadMilesimas('   ', true)).toBe(0)
  })

  it('permiteDecimales=false: acepta enteros 0..9999 y rechaza decimales, negativos y desbordes', () => {
    expect(parsearCantidadMilesimas('0', false)).toBe(0)
    expect(parsearCantidadMilesimas('1', false)).toBe(1000)
    expect(parsearCantidadMilesimas(' 03 ', false)).toBe(3000)
    expect(parsearCantidadMilesimas('9999', false)).toBe(9_999_000)

    for (const malo of [
      '1,5',
      '1.50',
      '1.000',
      '-1',
      '+1',
      '−1',
      '10000',
      'abc',
      '999999999999999999999',
      '1' + '0'.repeat(64),
    ]) {
      expect(parsearCantidadMilesimas(malo, false), `parsearCantidadMilesimas(${JSON.stringify(malo)}, false)`).toBeNull()
    }
  })

  it('permiteDecimales=true: acepta hasta 3 decimales (0..9999,999) y rechaza 4 decimales, negativos y desbordes', () => {
    expect(parsearCantidadMilesimas('0', true)).toBe(0)
    expect(parsearCantidadMilesimas('0,000', true)).toBe(0)
    expect(parsearCantidadMilesimas('1', true)).toBe(1000)
    expect(parsearCantidadMilesimas('0,25', true)).toBe(250)
    expect(parsearCantidadMilesimas('0.250', true)).toBe(250)
    expect(parsearCantidadMilesimas('1,50', true)).toBe(1500)
    expect(parsearCantidadMilesimas('1,05', true)).toBe(1050)
    expect(parsearCantidadMilesimas('1,005', true)).toBe(1005)
    expect(parsearCantidadMilesimas(' 02,005 ', true)).toBe(2005)
    expect(parsearCantidadMilesimas('9999,999', true)).toBe(9_999_999)

    for (const malo of [
      '0,0001',
      '1,2345',
      '-1',
      '-0,250',
      '+1',
      '−1',
      '.5',
      '1,',
      '10000',
      '10000,000',
      '1,2,3',
      '1kg',
      '999999999999999999999',
      '0,' + '0'.repeat(64),
      '1' + '0'.repeat(64),
    ]) {
      expect(parsearCantidadMilesimas(malo, true), `parsearCantidadMilesimas(${JSON.stringify(malo)}, true)`).toBeNull()
    }
  })
})

// RF-65 RNF-12: unitario de un pack, solo para mostrar. Mismos vectores que Go
// (testdata/dinero/pack.json, catalogo/dominio/compra_vectores_test.go). T-PC1-21.
describe('costoUnitarioDePack (RF-65)', () => {
  const vectores = JSON.parse(readFileSync(new URL('../../../testdata/dinero/pack.json', import.meta.url), 'utf8')) as Array<{
    costo_pack_centavos: number
    unidades: number
    unitario_centavos: number
  }>

  it.each(vectores)('$costo_pack_centavos / $unidades = $unitario_centavos', (v) => {
    expect(costoUnitarioDePack(v.costo_pack_centavos, v.unidades)).toBe(v.unitario_centavos)
  })

  it('rechaza unidades menores que 1, negativos y no enteros', () => {
    expect(() => costoUnitarioDePack(1000, 0)).toThrow(RangeError)
    expect(() => costoUnitarioDePack(-1, 12)).toThrow(RangeError)
    expect(() => costoUnitarioDePack(10.5, 12)).toThrow(RangeError)
    expect(() => costoUnitarioDePack(1000, 1.5)).toThrow(RangeError)
  })
})

interface VectorRecargoCuotas {
  nombre: string
  base_centavos: number
  cuotas: number
  recargo_pb: number
  recargo_esperado_centavos: number
  total_tarjeta_esperado_centavos: number
}

// RF-06, RF-53, RF-77, RN-04, RNF-12 @PC-1: cálculo entero (BigInt, sin float) de
// recargo por cuotas en puntos básicos contra los 16 vectores compartidos Go ↔ TS
// en testdata/dinero/recargo_cuotas.json. Plan T-PC1-23.
describe('recargoCuotasYValidacionManual: calcularRecargoCuotas (vectores recargo_cuotas.json)', () => {
  const { recargo_cuotas: vectores } = leerObjeto<{ recargo_cuotas: VectorRecargoCuotas[] }>('recargo_cuotas.json')

  it('cubre los 16 vectores compartidos incluyendo 1 cuota = 0%, editable >= 0 y mitad lejos de cero', () => {
    expect(vectores).toHaveLength(16)
    expect(vectores.some((v) => v.cuotas === 1 && v.recargo_pb === 0 && v.recargo_esperado_centavos === 0)).toBe(true)
    expect(vectores.some((v) => v.cuotas === 1 && v.recargo_pb === 500 && v.recargo_esperado_centavos === 50_000)).toBe(
      true,
    )
    expect(vectores.some((v) => v.base_centavos === 25 && v.recargo_pb === 1000 && v.recargo_esperado_centavos === 3)).toBe(
      true,
    )
  })

  it.each(vectores)('$nombre', (v) => {
    const recargo = calcularRecargoCuotas(v.base_centavos, v.recargo_pb)
    expect(recargo).toBe(v.recargo_esperado_centavos)
    expect(Number.isSafeInteger(recargo)).toBe(true)
    expect(v.base_centavos + recargo).toBe(v.total_tarjeta_esperado_centavos)
  })

  it('rechaza base <= 0, recargo_pb < 0, no enteros y total con recargo > MAX_IMPORTE_CENTAVOS', () => {
    expect(() => calcularRecargoCuotas(0, 1000)).toThrow(RangeError)
    expect(() => calcularRecargoCuotas(-100, 1000)).toThrow(RangeError)
    expect(() => calcularRecargoCuotas(MAX_IMPORTE_CENTAVOS + 1, 0)).toThrow(RangeError)
    expect(() => calcularRecargoCuotas(100_000, -1)).toThrow(RangeError)
    expect(() => calcularRecargoCuotas(100.5, 1000)).toThrow(RangeError)
    expect(() => calcularRecargoCuotas(100_000, 10.5)).toThrow(RangeError)
    expect(() => calcularRecargoCuotas(Number.NaN, 0)).toThrow(RangeError)
    expect(() => calcularRecargoCuotas(MAX_IMPORTE_CENTAVOS, 1)).toThrow(RangeError)
  })
})


// RF-40 RF-42 RNF-12: el precio sugerido de la calculadora del celular, con los mismos vectores que Go
// (testdata/dinero/precio_desde_costo.json, catalogo/dominio/precio_desde_costo_vectores_test.go).
describe('precioDesdeCosto (RF-40)', () => {
  const vectores = JSON.parse(readFileSync(new URL('../../../testdata/dinero/precio_desde_costo.json', import.meta.url), 'utf8')) as Array<
    Record<'costo_centavos' | 'margen_pb' | 'multiplo_centavos' | 'precio_centavos', number>
  >
  it.each(vectores)('$costo_centavos + $margen_pb pb, de a $multiplo_centavos = $precio_centavos', (v) => {
    expect(precioDesdeCosto(v.costo_centavos, v.margen_pb, v.multiplo_centavos)).toBe(v.precio_centavos)
  })
  it('rechaza un costo o una ganancia que no valen', () => {
    expect(() => precioDesdeCosto(0, 3500, 5000)).toThrow(RangeError)
    expect(() => precioDesdeCosto(1000, -1, 5000)).toThrow(RangeError)
    expect(() => precioDesdeCosto(10.5, 3500, 5000)).toThrow(RangeError)
  })
})
