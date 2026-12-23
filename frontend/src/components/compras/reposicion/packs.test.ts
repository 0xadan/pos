import { describe, expect, it } from 'vitest'
import { cantidadEnPacks, textoPacks } from './packs'

describe('cantidades en packs (RF-18, RF-90)', () => {
  it('entra justo: se muestra en packs; si no, en unidades', () => {
    expect(cantidadEnPacks(48_000, 6, 'NORMAL')).toEqual({ numero: '8', enPacks: true })
    expect(textoPacks(6_000, 6, 'NORMAL')).toBe('1 pack')
    expect(textoPacks(13_000, 6, 'NORMAL')).toBe('13 u.')
    expect(textoPacks(12_000, 1, 'NORMAL')).toBe('12 u.')
  })
  it('lo pesable va en kilos', () => {
    expect(textoPacks(4_500, 1, 'PESABLE')).toBe('4,5 kg')
    expect(cantidadEnPacks(0, 6, 'NORMAL')).toEqual({ numero: '0', enPacks: false })
  })
})
