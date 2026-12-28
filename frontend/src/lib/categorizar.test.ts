// RF-62, HU-05: «Sugerir categorías» sigue desde donde quedó y el cambio de categoría de varios productos (auditoría I43).
import { describe, expect, it, vi } from 'vitest'
import type { Api } from './api'
import { cambiarCategoria, pedirLote } from './categorizar'
import type { LoteSugerencias } from './importadorApi'

const lote = (ids: number[], siguiente: number | null): LoteSugerencias => ({
  sugerencias: [],
  sin_sugerencia: ids.map((id) => ({ producto_id: id, motivo: 'sin_respuesta' })),
  siguiente_desde_id: siguiente,
})
function memoria(inicial?: string) {
  const m = new Map<string, string>(inicial === undefined ? [] : [['pos.categorias.desde', inicial]])
  return { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) }
}

describe('pedirLote (RF-62)', () => {
  it('sin nada guardado empieza de cero; la próxima vez vuelve al último lote que se vio', async () => {
    const a = memoria()
    const sugerirProductos = vi.fn(async (desde: number) => (desde === 0 ? lote([1, 50], 50) : lote([51, 60], null)))
    expect((await pedirLote({ sugerirProductos }, null, a)).desde).toBe(0)
    expect((await pedirLote({ sugerirProductos }, 50, a)).desde).toBe(50)
    expect((await pedirLote({ sugerirProductos }, null, a)).desde).toBe(50)
    expect(sugerirProductos.mock.calls.map((c) => c[0])).toEqual([0, 50, 50])
  })

  it('si desde ahí no queda ninguno, vuelve a los primeros (los que se dejaron sin aceptar)', async () => {
    const a = memoria('1900')
    const sugerirProductos = vi.fn(async (desde: number) => (desde === 0 ? lote([3], null) : lote([], null)))
    const r = await pedirLote({ sugerirProductos }, null, a)
    expect(r.desde).toBe(0)
    expect(r.lote.sin_sugerencia).toHaveLength(1)
    expect(a.getItem('pos.categorias.desde')).toBe('0')
  })

  it('un pedido que falla no mueve dónde quedó, y un valor guardado raro cuenta como cero', async () => {
    const a = memoria('50')
    await expect(pedirLote({ sugerirProductos: () => Promise.reject(new Error('x')) }, 100, a)).rejects.toThrow()
    expect(a.getItem('pos.categorias.desde')).toBe('50')
    const sugerirProductos = vi.fn(async () => lote([1], null))
    await pedirLote({ sugerirProductos }, null, memoria('hola'))
    expect(sugerirProductos).toHaveBeenCalledWith(0)
  })
})

describe('cambiarCategoria (RF-62)', () => {
  const p = (id: number, categoriaId = 1, marca: string | null = null) => ({ id, categoriaId, marca })

  it('manda de a 100 con lo que se veía, sin los que ya están en esa categoría, y no toca la marca', async () => {
    const pedir = vi.fn(async (_m: string, _r: string, c: { items: { producto_id: number }[] }) => ({ aplicados: c.items.map((i) => i.producto_id), rechazados: [] }))
    const productos = [p(1, 1, 'Paladini'), p(2, 7), ...Array.from({ length: 149 }, (_, i) => p(i + 3))]
    const r = await cambiarCategoria({ pedir } as unknown as Api, productos, 7)
    expect(r).toEqual({ aplicados: expect.arrayContaining([1, 3, 151]), rechazados: 0 })
    expect(r.aplicados).toHaveLength(150)
    expect(pedir.mock.calls.map((c) => c[2].items.length)).toEqual([100, 50])
    expect(pedir.mock.calls[0].slice(0, 2)).toEqual(['POST', '/api/catalogo/categorizacion/aplicar'])
    expect(pedir.mock.calls[0][2].items[0]).toEqual({ producto_id: 1, categoria_id_actual: 1, marca_actual: 'Paladini', categoria_id: 7, categoria_nueva: null, marca: null })
  })

  it('cuenta los que el servidor no aceptó', async () => {
    const pedir = async () => ({ aplicados: [1], rechazados: [{ producto_id: 2, mensaje: 'El producto cambió.' }] })
    expect(await cambiarCategoria({ pedir } as unknown as Api, [p(1), p(2)], 7)).toEqual({ aplicados: [1], rechazados: 1 })
  })
  it('si se corta a la mitad, dice cuántos pasaron; si falla el primer pedido, da el error', async () => {
    const productos = Array.from({ length: 150 }, (_, i) => p(i + 1))
    let n = 0
    const pedir = async (_m: string, _r: string, c: { items: { producto_id: number }[] }) => {
      if (++n > 1) throw new Error('corte')
      return { aplicados: c.items.map((i) => i.producto_id), rechazados: [] }
    }
    const r = await cambiarCategoria({ pedir } as unknown as Api, productos, 7)
    expect([r.aplicados.length, r.rechazados]).toEqual([100, 50])
    await expect(cambiarCategoria({ pedir } as unknown as Api, productos, 7)).rejects.toThrow('corte')
  })
})
