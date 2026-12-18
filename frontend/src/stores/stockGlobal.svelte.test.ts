// RF-19, RN-05 (T-PC6-04): control de stock global leído de GET /api/configuracion y releído al guardar.
import { describe, expect, it, vi } from 'vitest'
import { crearEstadoStockGlobal, leerStockGlobal } from './stockGlobal.svelte'

const conf = (v: unknown) => ({ flags: { valores: { stock_control_global: v } } })

describe('leerStockGlobal', () => {
  it('solo un true activa; todo lo demás es apagado', () => {
    expect(leerStockGlobal({ stock_control_global: true })).toBe(true)
    for (const v of [false, 'true', 1, null, undefined]) expect(leerStockGlobal({ stock_control_global: v }), String(v)).toBe(false)
    expect(leerStockGlobal({})).toBe(false)
    expect(leerStockGlobal(undefined)).toBe(false)
  })
})

describe('estado del control global', () => {
  it('arranca apagado y sin cargar; no pide nada al crearse', () => {
    const leer = vi.fn()
    const s = crearEstadoStockGlobal(leer)
    expect(s.activo).toBe(false)
    expect(s.cargado).toBe(false)
    expect(leer).not.toHaveBeenCalled()
  })

  it('cargar lee el flag; releer tras guardar lo actualiza sin reiniciar', async () => {
    const leer = vi.fn().mockResolvedValueOnce(conf(false)).mockResolvedValueOnce(conf(true))
    const s = crearEstadoStockGlobal(leer)
    expect(await s.cargar()).toBe(false)
    expect(s.cargado).toBe(true)
    expect(await s.releer()).toBe(true)
    expect(s.activo).toBe(true)
    expect(leer).toHaveBeenCalledTimes(2)
  })

  it('si la lectura falla antes de cargar queda apagado; después conserva el último valor', async () => {
    const leer = vi.fn().mockRejectedValueOnce(new Error('x')).mockResolvedValueOnce(conf(true)).mockRejectedValueOnce(new Error('y'))
    const s = crearEstadoStockGlobal(leer)
    expect(await s.cargar()).toBe(false)
    expect(s.cargado).toBe(false)
    expect(await s.cargar()).toBe(true)
    expect(await s.cargar()).toBe(true)
    expect(s.activo).toBe(true)
  })

  it('gana la última lectura aunque la anterior llegue tarde', async () => {
    let soltar: (v: unknown) => void = () => {}
    const leer = vi
      .fn()
      .mockImplementationOnce(() => new Promise((r) => (soltar = r)))
      .mockResolvedValueOnce(conf(true))
    const s = crearEstadoStockGlobal(leer as never)
    const lenta = s.cargar()
    await s.releer()
    soltar(conf(false))
    await lenta
    expect(s.activo).toBe(true)
  })
})

describe('fijar', () => {
  it('tras apagar y guardar, si la relectura falla queda el valor guardado', async () => {
    const leer = vi.fn().mockResolvedValueOnce(conf(true)).mockRejectedValueOnce(new Error('x'))
    const s = crearEstadoStockGlobal(leer)
    await s.cargar()
    expect(s.activo).toBe(true)
    s.fijar(false)
    await s.releer()
    expect(s.activo).toBe(false)
  })
})
