import { describe, expect, it, vi } from 'vitest'
import { crearCargaPrecios } from './preciosCarga.svelte'
import vista from '../views/PanelControl.svelte?raw'

const fila = (productoId: number) => ({ productoId }) as never
const pagina = (ids: number[], total: number, dias: number) => ({ productos: ids.map(fila), total, dias })
const ids = (c: ReturnType<typeof crearCargaPrecios>) => c.filas.map((f) => f.productoId)

describe('Precios sin cambiar: cambiar el plazo (F-029)', () => {
  it('si falla, la página siguiente sigue siendo del plazo que se ve y «Reintentar» pide el elegido', async () => {
    const obtener = vi.fn().mockResolvedValueOnce(pagina([1], 2, 30)).mockRejectedValueOnce(new Error('x'))
    const c = crearCargaPrecios({ obtener } as never, () => {})
    await c.cargar()
    await c.elegirPlazo(90)
    expect(c.error).toBe(true)
    expect(ids(c)).toEqual([1])
    expect(c.dias).toBe(30)
    obtener.mockResolvedValueOnce(pagina([2], 2, 30))
    await c.verMas()
    expect(obtener.mock.calls.at(-1)![3]).toBeUndefined() // el plazo de las filas a la vista, no el 90
    expect(ids(c)).toEqual([1, 2])
    obtener.mockResolvedValueOnce(pagina([7], 1, 90))
    await c.reintentar()
    expect(obtener.mock.calls.at(-1)![3]).toBe(90)
    expect(ids(c)).toEqual([7])
    expect(c.error).toBe(false)
  })

  it('«ver más» mientras se carga otro plazo no pide ni descarta esa carga', async () => {
    let soltar!: (v: unknown) => void
    const obtener = vi.fn().mockResolvedValueOnce(pagina([1], 2, 30))
    const c = crearCargaPrecios({ obtener } as never, () => {})
    await c.cargar()
    obtener.mockReturnValueOnce(new Promise((r) => (soltar = r)))
    const p = c.elegirPlazo(90)
    await c.verMas()
    expect(obtener).toHaveBeenCalledTimes(2)
    soltar(pagina([9], 1, 90))
    await p
    expect(ids(c)).toEqual([9])
    expect(c.cargando).toBe(false)
  })

  it('la pantalla muestra el error con la tabla cargada', () => {
    expect(vista).toContain('testid="control-error-plazo"')
  })
})
