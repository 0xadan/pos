// F-043, F-044, F-045: si se pierde la respuesta de un alta, el reintento no la repite ni pisa otra.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from './api'
import { crearProductoCompleto, type AltaPendiente, type EntradaAlta } from './altaProducto'
import { crearBajaSinRepetir } from './mermasVista'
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
  it('el segundo «Guardar» sigue con el que ya se creó', async () => {
    const api = { crear: vi.fn().mockRejectedValue(perdida()), listar: vi.fn().mockResolvedValue([creado()]), agregarCodigo: vi.fn().mockResolvedValue({}), modificar: vi.fn() }
    const pendiente: AltaPendiente = { valor: null }
    await expect(crearProductoCompleto(entrada(api, pendiente))).rejects.toThrow()
    const r = await crearProductoCompleto(entrada(api, pendiente))
    expect(r.producto.id).toBe(7)
    expect(api.crear).toHaveBeenCalledTimes(1)
    expect(api.agregarCodigo).toHaveBeenCalledWith(7, expect.objectContaining({ codigo: '7790001' }))
    expect(api.modificar).not.toHaveBeenCalled()
    expect(pendiente.valor).toBeNull()
  })

  it('no toma un producto igual que ya existía de antes', async () => {
    const viejo = creado({ createdAt: '2026-01-01T00:00:00Z' })
    const api = { crear: vi.fn().mockRejectedValueOnce(perdida()).mockResolvedValue(creado({ id: 9 })), listar: vi.fn().mockResolvedValue([viejo]), agregarCodigo: vi.fn().mockResolvedValue({}), modificar: vi.fn() }
    const pendiente: AltaPendiente = { valor: null }
    await expect(crearProductoCompleto(entrada(api, pendiente))).rejects.toThrow()
    const r = await crearProductoCompleto(entrada(api, pendiente))
    expect(r.producto.id).toBe(9)
    expect(api.crear).toHaveBeenCalledTimes(2)
  })

  it('si el precio cambió entre los dos intentos, queda el nuevo', async () => {
    const nuevos = { ...(DATOS as object), precioVentaCentavos: 160_000 } as never
    const api = { crear: vi.fn().mockRejectedValue(perdida()), listar: vi.fn().mockResolvedValue([creado()]), agregarCodigo: vi.fn().mockResolvedValue({}), modificar: vi.fn().mockResolvedValue(creado({ precioVentaCentavos: 160_000 })) }
    const pendiente: AltaPendiente = { valor: null }
    await expect(crearProductoCompleto(entrada(api, pendiente))).rejects.toThrow()
    await crearProductoCompleto(entrada(api, pendiente, nuevos))
    expect(api.modificar).toHaveBeenCalledWith(7, nuevos)
    expect(api.crear).toHaveBeenCalledTimes(1)
  })
})

describe('baja de merma (F-044)', () => {
  const pedido = { productoId: 3, tipo: 'MERMA' as const, cantidadMilesimas: 2000, motivo: 'Vencido' }
  const baja = (extra: Record<string, unknown> = {}) => ({ id: 11, ...pedido, fechaHora: new Date().toISOString(), ...extra })

  it('el reintento encuentra la que ya quedó anotada y no la repite', async () => {
    const api = { darDeBaja: vi.fn().mockRejectedValue(perdida()), listar: vi.fn().mockResolvedValue({ mermas: [baja()] }) }
    const bajar = crearBajaSinRepetir(api as never)
    await expect(bajar(pedido)).rejects.toThrow()
    expect((await bajar(pedido)).id).toBe(11)
    expect(api.darDeBaja).toHaveBeenCalledTimes(1)
  })

  it('una igual de antes no cuenta, y sin respuesta perdida no se mira nada', async () => {
    const api = { darDeBaja: vi.fn().mockRejectedValueOnce(perdida()).mockResolvedValue(baja({ id: 12 })), listar: vi.fn().mockResolvedValue({ mermas: [baja({ fechaHora: '2026-01-01T00:00:00Z' })] }) }
    const bajar = crearBajaSinRepetir(api as never)
    await expect(bajar(pedido)).rejects.toThrow()
    expect((await bajar(pedido)).id).toBe(12)
    expect((await bajar(pedido)).id).toBe(12)
    expect(api.listar).toHaveBeenCalledTimes(1)
    expect(api.darDeBaja).toHaveBeenCalledTimes(3)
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
