// F-104: fecha de Argentina de compras, listas y boletas (la usan los stores).
import { afterEach, describe, expect, it, vi } from 'vitest'
import { fechaCorta, hoyAR } from './fechaAR'

afterEach(() => void vi.useRealTimers())

describe('hoyAR', () => {
  it('es el día de Argentina, no el de UTC', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-03-01T02:30:00Z'))
    expect(hoyAR()).toBe('2026-02-28')
    vi.setSystemTime(new Date('2026-03-01T03:00:00Z'))
    expect(hoyAR()).toBe('2026-03-01')
  })
})

describe('fechaCorta', () => {
  it('da vuelta AAAA-MM-DD a DD/MM/AAAA', () => {
    expect(fechaCorta('2026-12-07')).toBe('07/12/2026')
    expect(fechaCorta('')).toBe('')
  })
})
