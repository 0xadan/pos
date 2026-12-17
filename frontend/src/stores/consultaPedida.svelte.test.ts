// RF-89, HU-12 @PC-5: el pedido de «Consultar ventas» desde la Conciliación es de un solo uso.
import { beforeEach, describe, expect, it } from 'vitest'
import { pedir, tomar } from './consultaPedida.svelte'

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
})
