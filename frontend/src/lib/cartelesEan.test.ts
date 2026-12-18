// RF-16 (ADR 0068): módulos de barras EAN de los carteles.
import { describe, expect, it } from 'vitest'
import { modulosEan } from './cartelesEan'

describe('modulosEan', () => {
  it('EAN-13 7790895000997: 95 módulos, guardas y paridad del 7', () => {
    const m = modulosEan('7790895000997')
    expect(m).not.toBeNull()
    expect(m).toHaveLength(95)
    expect(m!.slice(0, 3)).toBe('101')
    expect(m!.slice(45, 50)).toBe('01010')
    expect(m!.slice(92)).toBe('101')
    // El primer dígito (7) no se dibuja: fija la paridad LGLGLG de los seis siguientes (7,9,0,8,9,5).
    expect(m!.slice(3, 10)).toBe('0111011') // 7 en L
    expect(m!.slice(10, 17)).toBe('0010111') // 9 en G
    expect(m!.slice(17, 24)).toBe('0001101') // 0 en L
    // Derecha: todo en R (complemento de L): 0 = 1110010.
    expect(m!.slice(50, 57)).toBe('1110010')
  })
  it('EAN-8 96385074: 67 módulos', () => {
    const m = modulosEan('96385074')
    expect(m).toHaveLength(67)
    expect(m!.slice(0, 3)).toBe('101')
    expect(m!.slice(31, 36)).toBe('01010')
    expect(m!.slice(64)).toBe('101')
  })
  it('dígito verificador malo: null', () => {
    expect(modulosEan('7790895000998')).toBeNull()
    expect(modulosEan('96385075')).toBeNull()
  })
  it('largo o caracteres inválidos: null', () => {
    expect(modulosEan('779089500099')).toBeNull()
    expect(modulosEan('77908950009a7')).toBeNull()
    expect(modulosEan('')).toBeNull()
    expect(modulosEan(null)).toBeNull()
  })
})
