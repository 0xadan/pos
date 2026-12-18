// RF-19, RN-05 (T-PC6-04): formato del stock (unidades, kg con tres decimales y coma, gramos) con negativos y
// validación del ajuste, todo desde milésimas enteras sin float.
import { describe, expect, it } from 'vitest'
import {
  MAX_STOCK_MILESIMAS,
  TXT_MOTIVO_FALTA,
  TXT_MOTIVO_LARGO,
  TXT_STOCK_FALTA,
  TXT_STOCK_IGUAL,
  TXT_STOCK_INVALIDO,
  entradaStock,
  formatearStock,
  formatearStockGramos,
  formatearStockKg,
  formatearStockUnidades,
  parsearStockNuevo,
  textoAjustarA,
  validarAjuste,
} from './stock'

describe('formato del stock (RF-19)', () => {
  it('unidades: singular, plural, miles y negativo con «−»', () => {
    expect(formatearStockUnidades(12_000)).toBe('12 unidades')
    expect(formatearStockUnidades(1_000)).toBe('1 unidad')
    expect(formatearStockUnidades(0)).toBe('0 unidades')
    expect(formatearStockUnidades(1_250_000)).toBe('1.250 unidades')
    expect(formatearStockUnidades(-3_000)).toBe('−3 unidades')
    expect(formatearStockUnidades(-1_000)).toBe('−1 unidad')
    expect(formatearStockUnidades(2_500)).toBe('2,500 unidades')
  })

  it('kg: tres decimales y coma, negativo con «−»', () => {
    expect(formatearStockKg(3_250)).toBe('3,250 kg')
    expect(formatearStockKg(0)).toBe('0,000 kg')
    expect(formatearStockKg(500)).toBe('0,500 kg')
    expect(formatearStockKg(-500)).toBe('−0,500 kg')
    expect(formatearStockKg(-3_250)).toBe('−3,250 kg')
    expect(formatearStockKg(1_234_567)).toBe('1.234,567 kg')
  })

  it('gramos: enteros con punto de miles', () => {
    expect(formatearStockGramos(3_250)).toBe('3.250 g')
    expect(formatearStockGramos(0)).toBe('0 g')
    expect(formatearStockGramos(-500)).toBe('−500 g')
  })

  it('formatearStock elige por tipo; sin float: exacto en valores grandes', () => {
    expect(formatearStock(12_000, false)).toBe('12 unidades')
    expect(formatearStock(3_250, true)).toBe('3,250 kg')
    expect(formatearStockKg(MAX_STOCK_MILESIMAS)).toBe('1.000.000,000 kg')
  })

  it('un valor no entero o inseguro no se formatea', () => {
    for (const f of [formatearStockUnidades, formatearStockKg, formatearStockGramos]) {
      expect(() => f(1.5)).toThrow(RangeError)
      expect(() => f(Number.NaN)).toThrow(RangeError)
      expect(() => f(Number.MAX_SAFE_INTEGER + 2)).toThrow(RangeError)
    }
  })

  it('texto del botón principal', () => {
    expect(textoAjustarA(24_000, false)).toBe('Ajustar a 24 unidades')
    expect(textoAjustarA(3_250, true)).toBe('Ajustar a 3.250 g')
    expect(textoAjustarA(1_000, false)).toBe('Ajustar a 1 unidad')
  })
})

describe('entrada y conversión del stock nuevo (RF-19)', () => {
  it('entradaStock deja solo dígitos y sin ceros a la izquierda', () => {
    expect(entradaStock('0012')).toBe('12')
    expect(entradaStock('1a2-3,4')).toBe('1234')
    expect(entradaStock('000')).toBe('0')
    expect(entradaStock('')).toBe('')
    expect(entradaStock('123456789012')).toHaveLength(10)
  })

  it('unidades × 1000; pesable: gramos = milésimas; cero válido', () => {
    expect(parsearStockNuevo('24', false)).toBe(24_000)
    expect(parsearStockNuevo('3250', true)).toBe(3_250)
    expect(parsearStockNuevo('0', false)).toBe(0)
    expect(parsearStockNuevo('0', true)).toBe(0)
  })

  it('rechaza vacío, signo, decimales, letras y excesos', () => {
    for (const t of ['', ' ', '-1', '1,5', '1.5', 'abc', '1e3', '12345678901']) {
      expect(parsearStockNuevo(t, false), t).toBeNull()
      expect(parsearStockNuevo(t, true), t).toBeNull()
    }
    expect(parsearStockNuevo('1000001', false)).toBeNull()
    expect(parsearStockNuevo('1000000', false)).toBe(MAX_STOCK_MILESIMAS)
    expect(parsearStockNuevo('1000000001', true)).toBeNull()
  })
})

describe('validación del ajuste (RF-19)', () => {
  const base = { stockActualMilesimas: 3_000, entrada: '12', pesable: false, motivo: 'Conteo de góndola' }

  it('válido: devuelve las milésimas y el motivo recortado', () => {
    expect(validarAjuste({ ...base, motivo: '  Conteo  ' })).toEqual({ ok: true, stockNuevoMilesimas: 12_000, motivo: 'Conteo' })
  })

  it('pesable en gramos → milésimas; desde un negativo se puede ajustar a cero', () => {
    expect(validarAjuste({ ...base, entrada: '2500', pesable: true })).toMatchObject({ ok: true, stockNuevoMilesimas: 2_500 })
    expect(validarAjuste({ ...base, stockActualMilesimas: -2_000, entrada: '0' })).toMatchObject({ ok: true, stockNuevoMilesimas: 0 })
  })

  it('stock vacío, inválido o igual al actual: error bajo el stock', () => {
    expect(validarAjuste({ ...base, entrada: '' })).toEqual({ ok: false, errores: { stock: TXT_STOCK_FALTA } })
    expect(validarAjuste({ ...base, entrada: '-4' })).toEqual({ ok: false, errores: { stock: TXT_STOCK_INVALIDO } })
    expect(validarAjuste({ ...base, entrada: '3' })).toEqual({ ok: false, errores: { stock: TXT_STOCK_IGUAL } })
  })

  it('motivo vacío o de más de 200 letras: error bajo el motivo; 200 pasa', () => {
    expect(validarAjuste({ ...base, motivo: '   ' })).toEqual({ ok: false, errores: { motivo: TXT_MOTIVO_FALTA } })
    expect(validarAjuste({ ...base, motivo: 'a'.repeat(201) })).toEqual({ ok: false, errores: { motivo: TXT_MOTIVO_LARGO } })
    expect(validarAjuste({ ...base, motivo: 'á'.repeat(200) }).ok).toBe(true)
  })

  it('los dos errores a la vez', () => {
    expect(validarAjuste({ ...base, entrada: '', motivo: '' })).toEqual({ ok: false, errores: { stock: TXT_STOCK_FALTA, motivo: TXT_MOTIVO_FALTA } })
  })
})
