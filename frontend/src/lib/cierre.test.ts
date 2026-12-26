// Textos del arqueo y del Cierre Z en la pantalla (RF-20, RN-22, CP-45;
// supuestos 2, 10 y 13 de 02-plan.md; decisión del orquestador sobre el
// plural del aviso de tickets en espera). Diferencia = contado − esperado:
// positivo «Sobrante», negativo «Faltante», cero «Sin diferencia». Funciones
// puras, sin DOM ni red. Plan T-PC1-18, tanda 3.
//
// Contrato que asumen estas pruebas (frontend/src/lib/cierre.ts):
//
//   export type TipoDiferencia = 'sobrante' | 'faltante' | 'sin_diferencia'
//   export function tipoDiferencia(diferenciaCentavos: number): TipoDiferencia
//   export function textoDiferencia(diferenciaCentavos: number): string
//     // 'Faltante $200' | 'Sobrante $100' | 'Sin diferencia'; el importe con
//     // formatearPantalla del valor absoluto (sin signo). Centavos no enteros
//     // seguros → RangeError (como formatearPantalla).
//   export function textoTicketsEnEspera(n: number): string | null
//     // n ≤ 0 → null (no se muestra); 1 → 'Hay 1 ticket en espera. Pasa al turno siguiente.';
//     // n > 1 → 'Hay N tickets en espera. Pasan al turno siguiente.'
//   export const TXT_CERRAR_CAJA = '¿Cerrar la caja? Después hay que abrirla con F.'
//   export const TXT_Z_CON_TICKET = 'Cobrá, cancelá o poné en espera el ticket antes de cerrar.'
import { describe, expect, it } from 'vitest'
import {
  TXT_CERRAR_CAJA,
  TXT_Z_CON_TICKET,
  importeEgreso,
  textoDiferencia,
  textoDiferenciaLienzo,
  textoTicketsEnEspera,
  tipoDiferencia,
  lotesConLoAnotado,
} from './cierre'

// Turno «completo» del plan: esperado $19.700.
describe('cierre: textoDiferencia y tipoDiferencia (RF-20, supuesto 10)', () => {
  const casos: Array<[string, number, string, string]> = [
    ['contado $19.500 con esperado $19.700 → faltante', -20_000, 'Faltante $200', 'faltante'],
    ['contado $19.800 con esperado $19.700 → sobrante', 10_000, 'Sobrante $100', 'sobrante'],
    ['contado igual al esperado', 0, 'Sin diferencia', 'sin_diferencia'],
    ['un centavo de menos', -1, 'Faltante $0,01', 'faltante'],
    ['un centavo de más', 1, 'Sobrante $0,01', 'sobrante'],
    ['faltante con miles y centavos', -1_234_550, 'Faltante $12.345,50', 'faltante'],
    ['sobrante grande (retiro mayor al esperado, supuesto 4)', 5_000_000, 'Sobrante $50.000', 'sobrante'],
  ]
  for (const [nombre, dif, texto, tipo] of casos) {
    it(nombre, () => {
      expect(textoDiferencia(dif)).toBe(texto)
      expect(tipoDiferencia(dif)).toBe(tipo)
    })
  }

  it('-0 es «Sin diferencia»', () => {
    expect(textoDiferencia(-0)).toBe('Sin diferencia')
    expect(tipoDiferencia(-0)).toBe('sin_diferencia')
  })

  it('el texto nunca lleva signo (lo dice la palabra)', () => {
    expect(textoDiferencia(-20_000)).not.toContain('-')
  })

  it('centavos no enteros o fuera de rango → RangeError (nada de float para importes)', () => {
    for (const v of [1.5, Number.NaN, Number.POSITIVE_INFINITY, 2 ** 53]) {
      expect(() => textoDiferencia(v), String(v)).toThrow(RangeError)
    }
  })
})

// CP-45 RF-20: al cerrar con tickets en espera, la caja avisa que pasan al
// turno siguiente. Singular con N = 1 (decisión del orquestador).
describe('cierre: textoTicketsEnEspera (CP-45)', () => {
  it('0 o menos → no se muestra', () => {
    expect(textoTicketsEnEspera(0)).toBeNull()
    expect(textoTicketsEnEspera(-1)).toBeNull()
  })
  it('1 → singular', () => {
    expect(textoTicketsEnEspera(1)).toBe('Hay 1 ticket en espera. Pasa al turno siguiente.')
  })
  it('2 y 12 → plural', () => {
    expect(textoTicketsEnEspera(2)).toBe('Hay 2 tickets en espera. Pasan al turno siguiente.')
    expect(textoTicketsEnEspera(12)).toBe('Hay 12 tickets en espera. Pasan al turno siguiente.')
  })
})

// Supuestos 2 y 13 (textos del hueco 17); «Ningún texto promete backup» (T-PC1-25).
describe('cierre: textos fijos del Cierre Z', () => {
  it('son los del plan', () => {
    expect(TXT_CERRAR_CAJA).toBe('¿Cerrar la caja? Después hay que abrirla con F.')
    expect(TXT_Z_CON_TICKET).toBe('Cobrá, cancelá o poné en espera el ticket antes de cerrar.')
  })
  it('ninguno menciona backup ni respaldo', () => {
    for (const s of [TXT_CERRAR_CAJA, TXT_Z_CON_TICKET, textoTicketsEnEspera(1) ?? '', textoTicketsEnEspera(3) ?? '']) {
      expect(s.toLowerCase()).not.toMatch(/backup|respaldo|copia de seguridad/)
    }
  })
})

// T-DIS-04 carril C: textos del lienzo del Cierre del turno («Faltan $300») y egresos con «− $5.000».
describe('cierre: textoDiferenciaLienzo (T-DIS-04, relevamiento §12.6)', () => {
  const casos: Array<[number, string]> = [
    [-30_000, 'Faltan $300'],
    [10_000, 'Sobran $100'],
    [0, 'Sin diferencia'],
    [-1, 'Faltan $0,01'],
  ]
  for (const [c, t] of casos) it(`${c} → ${t}`, () => expect(textoDiferenciaLienzo(c)).toBe(t))
  it('centavos no enteros → RangeError', () => expect(() => textoDiferenciaLienzo(1.5)).toThrow(RangeError))
})

describe('cierre: importeEgreso (T-DIS-04, relevamiento §12.10)', () => {
  it('con importe: menos tipográfico pegado', () => expect(importeEgreso(500_000)).toBe('−$5.000'))
  it('cero: sin signo', () => expect(importeEgreso(0)).toBe('$0'))
  it('con centavos', () => expect(importeEgreso(4_500_050)).toBe('−$45.000,50'))
  it('negativo (no debería venir): se muestra tal cual', () => expect(importeEgreso(-100)).toBe('-$1'))
})

// RF-20, RN-22 (auditoría M4): si después de conciliar un lote se cobró otra tarjeta en él, hay que mirarlo de nuevo.
describe('cierre: lotesConLoAnotado', () => {
  const anotado = {
    '3:12': { textoDeclarado: '10000', conciliado: true, esperadoCentavos: 1_000_000 },
    '3:13': { textoDeclarado: '500', conciliado: true, esperadoCentavos: 50_000 },
  }

  it('el lote que cambió de total pierde «Conciliado» y conserva lo declarado; los demás quedan igual', () => {
    expect(lotesConLoAnotado(anotado, [{ clave: '3:12', esperadoCentavos: 1_500_000 }, { clave: '3:13', esperadoCentavos: 50_000 }])).toEqual({
      '3:12': { textoDeclarado: '10000', conciliado: false, esperadoCentavos: 1_500_000 },
      '3:13': { textoDeclarado: '500', conciliado: true, esperadoCentavos: 50_000 },
    })
  })

  it('un lote nuevo arranca vacío y uno que ya no está se descarta', () => {
    expect(lotesConLoAnotado(anotado, [{ clave: '4:1', esperadoCentavos: 700 }])).toEqual({
      '4:1': { textoDeclarado: '', conciliado: false, esperadoCentavos: 700 },
    })
  })
})
