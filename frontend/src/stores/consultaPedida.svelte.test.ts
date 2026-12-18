// RF-89, HU-12 @PC-5: el pedido de «Consultar ventas» desde la Conciliación es de un solo uso.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { VIGENCIA_MS, pedir, tomar } from './consultaPedida.svelte'

beforeEach(() => {
  tomar()
})

describe('consultaPedida', () => {
  it('sin pedido, tomar da null', () => {
    expect(tomar()).toBeNull()
  })
  it('tomar devuelve el pedido y lo vacía: se toma una sola vez', () => {
    pedir({ ventaId: 412, dia: '2026-11-03' })
    expect(tomar()).toEqual({ ventaId: 412, dia: '2026-11-03' })
    expect(tomar()).toBeNull()
  })
  it('un pedido nuevo pisa al anterior', () => {
    pedir({ ventaId: 1, dia: '2026-11-01' })
    pedir({ ventaId: 2, dia: '2026-11-02' })
    expect(tomar()).toEqual({ ventaId: 2, dia: '2026-11-02' })
  })
  it('un pedido que nadie tomó a tiempo se descarta: no abre Alt+T más tarde', () => {
    vi.useFakeTimers()
    try {
      pedir({ ventaId: 7, dia: '2026-11-07' })
      vi.advanceTimersByTime(VIGENCIA_MS + 1)
      expect(tomar()).toBeNull()
      pedir({ ventaId: 8, dia: '2026-11-08' })
      vi.advanceTimersByTime(VIGENCIA_MS)
      expect(tomar()).toEqual({ ventaId: 8, dia: '2026-11-08' })
    } finally {
      vi.useRealTimers()
    }
  })
})
