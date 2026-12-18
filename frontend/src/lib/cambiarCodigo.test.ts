// RF-12 (T-DIS-13): «Cambiar» un código. Sin operación de reemplazo en el backend: primero se agrega el nuevo y solo si
// salió bien se quita el viejo; nunca queda el producto sin código. Mismo código: solo cambia el pack (PUT).
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from './api'
import { cambiarCodigo } from './cambiarCodigo'
import type { ClienteProductos } from './productosApi'

function falso(o: { agregar?: Error; quitar?: Error; modificar?: Error } = {}) {
  const orden: string[] = []
  const api = {
    agregarCodigo: vi.fn(async (_id: number, c: { codigo: string }) => {
      orden.push(`agregar ${c.codigo}`)
      if (o.agregar) throw o.agregar
      return {} as never
    }),
    quitarCodigo: vi.fn(async (c: string) => {
      orden.push(`quitar ${c}`)
      if (o.quitar) throw o.quitar
    }),
    modificarCodigo: vi.fn(async (c: string) => {
      orden.push(`modificar ${c}`)
      if (o.modificar) throw o.modificar
      return {} as never
    }),
  } satisfies Pick<ClienteProductos, 'agregarCodigo' | 'quitarCodigo' | 'modificarCodigo'>
  return { api, orden }
}

const NUEVO = { codigo: ' 7790002 ', unidadesPorPack: 6, precioPackCentavos: 850_000 }

describe('cambiarCodigo (RF-12)', () => {
  it('agrega el nuevo y recién después quita el viejo', async () => {
    const { api, orden } = falso()
    expect(await cambiarCodigo(api, 7, '7790001', NUEVO)).toEqual({ ok: true })
    expect(orden).toEqual(['agregar 7790002', 'quitar 7790001'])
    expect(api.agregarCodigo).toHaveBeenCalledWith(7, { codigo: '7790002', unidadesPorPack: 6, precioPackCentavos: 850_000 })
  })

  it('si el nuevo ya es de otro producto, el error de hoy y el viejo no se toca', async () => {
    const { api, orden } = falso({ agregar: new ErrorApi('codigo_duplicado', 'Ese código ya es de otro producto.', 409) })
    expect(await cambiarCodigo(api, 7, '7790001', NUEVO)).toEqual({ ok: false, etapa: 'agregar', error: 'Ese código ya es de otro producto.' })
    expect(orden).toEqual(['agregar 7790002'])
  })

  it('si quitar el viejo falla, avisa (el nuevo ya quedó)', async () => {
    const { api } = falso({ quitar: new ErrorApi('sin_conexion', 'x', 0) })
    const r = await cambiarCodigo(api, 7, '7790001', NUEVO)
    expect(r.ok).toBe(false)
    expect(r).toMatchObject({ etapa: 'quitar' })
    expect(!r.ok && r.error).toContain('no se pudo quitar 7790001')
  })

  it('mismo código: solo cambia el pack, sin agregar ni quitar', async () => {
    const { api, orden } = falso()
    expect(await cambiarCodigo(api, 7, '7790002', NUEVO)).toEqual({ ok: true })
    expect(orden).toEqual(['modificar 7790002'])
    expect(api.modificarCodigo).toHaveBeenCalledWith('7790002', 7, { unidadesPorPack: 6, precioPackCentavos: 850_000 })
  })
})
