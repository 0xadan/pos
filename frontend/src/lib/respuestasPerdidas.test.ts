// F-043, F-044, F-045: si se pierde la respuesta de un alta, el reintento no la repite ni pisa otra.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from './api'
import { crearProductoCompleto, type AltaPendiente, type EntradaAlta } from './altaProducto'
import { crearBajaSinRepetir, ubicarError } from './mermasVista'
import { altaYaGuardada } from './ofertasVista'

const perdida = () => new ErrorApi('sin_conexion', 'Sin conexión.', 0)

const DATOS = { nombre: 'Fideos', tipo: 'NORMAL', precioVentaCentavos: 150_000, precioKgCentavos: null } as never
const creado = (extra: Record<string, unknown> = {}) =>
  ({ id: 7, nombre: 'Fideos', tipo: 'NORMAL', precioVentaCentavos: 150_000, precioKgCentavos: null, codigoPrincipal: null, createdAt: new Date().toISOString(), ...extra }) as never

function entrada(productosApi: Record<string, unknown>, pendiente: AltaPendiente, datos = DATOS): EntradaAlta {
  return {
    productosApi: productosApi as never,
    gruposApi: {} as never,
    fotos: {} as never,
    foto: { aplicar: async (_: unknown, p: unknown) => ({ producto: p, aviso: null }) } as never,
    datos,
    codigo: '7790001',
    grupo: null,
    mensaje: () => '',
    pendiente,
  }
}

describe('alta de producto (F-043)', () => {
  /** Servidor de mentira con la regla de la clave: repetida devuelve lo mismo; con otros datos, 409. */
  function servidor(perder: ('antes' | 'despues' | null)[]) {
    const guardados = new Map<string, { datos: string; p: never }>()
    const crear = vi.fn(async (d: unknown, clave: string) => {
      const falla = perder.shift() ?? null
      if (falla === 'antes') throw perdida()
      const previo = guardados.get(clave)
      if (previo !== undefined && previo.datos !== JSON.stringify(d)) throw new ErrorApi('clave_repetida', 'Ese pedido ya se usó.', 409)
      const g = previo ?? { datos: JSON.stringify(d), p: creado({ ...(d as object), id: 7 + guardados.size }) }
      guardados.set(clave, g)
      if (falla === 'despues') throw perdida()
      return g.p
    })
    return { guardados, crear, agregarCodigo: vi.fn().mockResolvedValue({}), modificar: vi.fn(async (id: number, d: object) => creado({ ...d, id })) }
  }
  const conPrecio = (precioVentaCentavos: number) => ({ ...(DATOS as object), precioVentaCentavos }) as never

  it.each(['antes', 'despues'] as const)('respuesta perdida %s de guardar: el segundo «Guardar» deja uno solo', async (cuando) => {
    const api = servidor([cuando])
    const pendiente: AltaPendiente = { valor: null }
    await expect(crearProductoCompleto(entrada(api, pendiente))).rejects.toThrow()
    const r = await crearProductoCompleto(entrada(api, pendiente))
    expect(r.producto.id).toBe(7)
    expect(api.guardados.size).toBe(1)
    expect(api.agregarCodigo).toHaveBeenCalledWith(7, expect.objectContaining({ codigo: '7790001' }))
    expect(api.modificar).not.toHaveBeenCalled()
    expect(pendiente.valor).toBeNull()
  })

  it('si el precio cambió entre los intentos, se corrige el que ya se creó', async () => {
    const api = servidor(['antes', 'despues'])
    const pendiente: AltaPendiente = { valor: null }
    await expect(crearProductoCompleto(entrada(api, pendiente))).rejects.toThrow()
    await expect(crearProductoCompleto(entrada(api, pendiente, conPrecio(155_000)))).rejects.toThrow()
    const r = await crearProductoCompleto(entrada(api, pendiente, conPrecio(160_000)))
    expect(api.guardados.size).toBe(1)
    expect(api.modificar).toHaveBeenCalledWith(7, conPrecio(160_000))
    expect(r.producto.precioVentaCentavos).toBe(160_000)
  })

  it('dos altas que salieron bien llevan claves distintas, aunque sean iguales', async () => {
    const api = servidor([])
    const pendiente: AltaPendiente = { valor: null }
    await crearProductoCompleto(entrada(api, pendiente))
    await crearProductoCompleto(entrada(api, pendiente))
    expect(api.guardados.size).toBe(2)
  })
})

describe('baja de merma (F-044)', () => {
  const pedido = { productoId: 3, tipo: 'MERMA' as const, cantidadMilesimas: 2000, motivo: 'Vencido' }
  const baja = (extra: Record<string, unknown> = {}) => ({ id: 11, ...pedido, fechaHora: new Date().toISOString(), ...extra })

  const claves = (f: ReturnType<typeof vi.fn>) => f.mock.calls.map((c) => c[1] as string)

  it('el reintento lleva la misma clave; una baja nueva, otra', async () => {
    const api = { darDeBaja: vi.fn().mockRejectedValueOnce(perdida()).mockResolvedValue(baja()) }
    const bajar = crearBajaSinRepetir(api as never)
    await expect(bajar(pedido)).rejects.toThrow()
    await bajar(pedido)
    await bajar(pedido)
    const [a, b, c] = claves(api.darDeBaja)
    expect(a).toMatch(/^[0-9a-f-]{36}$/)
    expect(b).toBe(a)
    expect(c).not.toBe(a)
  })

  it('si la anterior había entrado con otros datos, avisa y la próxima lleva clave nueva', async () => {
    const mensaje = 'La baja anterior ya se anotó, con otros datos. Si esta es otra, tocá de nuevo.'
    const api = { darDeBaja: vi.fn().mockRejectedValueOnce(perdida()).mockRejectedValueOnce(new ErrorApi('clave_repetida', mensaje, 409)).mockResolvedValue(baja()) }
    const bajar = crearBajaSinRepetir(api as never)
    await expect(bajar(pedido)).rejects.toThrow()
    const e = await bajar({ ...pedido, cantidadMilesimas: 3000 }).catch((x: unknown) => x)
    expect(ubicarError(e)).toEqual({ campo: 'general', mensaje })
    await bajar({ ...pedido, cantidadMilesimas: 3000 })
    const [a, b, c] = claves(api.darDeBaja)
    expect(b).toBe(a)
    expect(c).not.toBe(a)
  })
})

describe('oferta nueva (F-045)', () => {
  const enviado = { tipo: 'PRECIO', titulo: 'Oferta yerba', precio_centavos: 100_000, vigencia_desde: '2026-12-27T03:00:00.000Z', vigencia_hasta: '2027-01-01T02:59:59.000Z', items: [{ producto_id: 4, cantidad_milesimas: 1000, rol: 'ITEM' }] } as never
  const oferta = (extra: Record<string, unknown> = {}) => ({
    id: 1, tipo: 'PRECIO', titulo: 'Oferta yerba', estado: 'ACTIVA', precioCentavos: 100_000,
    vigenciaDesde: '2026-12-27T03:00:00Z', vigenciaHasta: '2027-01-01T02:59:59Z', items: [{ productoId: 4, rol: 'ITEM' }], ...extra,
  }) as never
  const ahora = new Date('2026-12-27T15:00:00Z')

  it('solo es la mía si coinciden título, tipo, productos y fechas', () => {
    expect(altaYaGuardada([oferta()], enviado, ahora)).toBeDefined()
    expect(altaYaGuardada([oferta({ items: [{ productoId: 5, rol: 'ITEM' }] })], enviado, ahora)).toBeUndefined()
    expect(altaYaGuardada([oferta({ vigenciaHasta: '2027-02-01T02:59:59Z' })], enviado, ahora)).toBeUndefined()
    expect(altaYaGuardada([oferta({ vigenciaDesde: '2026-12-20T03:00:00Z' })], enviado, ahora)).toBeUndefined()
    expect(altaYaGuardada([oferta({ estado: 'FINALIZADA' })], enviado, ahora)).toBeUndefined()
  })
})
