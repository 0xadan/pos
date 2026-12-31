// RF-78, RF-18 (T-AND2-03): «Llegó» carga lo que respondió quien compró; sin nada respondido, lo que se pidió.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { EncargoPC } from '../../lib/encargo'
import type { ClienteProductos, Producto } from '../../lib/productosApi'
import type { Pedido } from '../../lib/reposicionApi'
import { compraPrecargada } from '../../stores/compra.svelte'
import { llegoPedido } from './llegoPedido'

vi.mock('../../stores/ruta.svelte', () => ({ irA: vi.fn() }))

const productosApi = {
  ver: async (id: number) => ({ id, nombre: 'Aceite', tipo: 'NORMAL', activo: true, costoCentavos: 100_000 }) as Producto,
} as Pick<ClienteProductos, 'ver'>
const pedido = { id: 9, proveedorId: 7, items: [{ productoId: 5, cantidadMilesimas: 24_000, unidadesPorPack: 12 }] } as unknown as Pedido
const respuesta = { resultado: 'MENOS', cantidad: 12_000, porBulto: 12, precioBulto: 2_950_000, reemplazo: null, hora: '2026-12-30T13:24:00.000Z' }
const encargo = (respondidos: number) =>
  ({ comprador: 'Ana', respondidos, renglones: [{ id: 1, productoId: 5, nombre: 'Aceite', respuesta: respondidos === 0 ? null : respuesta }] }) as unknown as EncargoPC
const cantidad = () => compraPrecargada.actual?.borrador.lineas.map((l) => l.cantidadMilesimas)

describe('llegoPedido', () => {
  beforeEach(() => (compraPrecargada.actual = null))

  it('sin ningún renglón respondido usa lo pedido', async () => {
    await llegoPedido(pedido, productosApi, encargo(0))
    expect(cantidad()).toEqual([24_000])
  })
  it('con uno respondido usa lo respondido', async () => {
    await llegoPedido(pedido, productosApi, encargo(1))
    expect(cantidad()).toEqual([12_000])
  })
  // RF-98 (T-AND3-06): de 2 packs llegó 1; lo que no llegó queda afuera y el costo es el último.
  it('CP-117: recibido con el celular, usa lo que llegó', async () => {
    const renglon = { productoId: 5, unidadesPorPack: 12, esperadaMilesimas: 24_000, recibidaMilesimas: 12_000 }
    const recepcion = { recibidaEn: '2026-12-31T14:40:00.000Z', faltaron: 2, renglones: [renglon, { ...renglon, productoId: 6, recibidaMilesimas: 0 }] }
    await llegoPedido(pedido, productosApi, null, recepcion)
    const c = compraPrecargada.actual!
    expect(c.borrador).toMatchObject({ proveedorId: 7, pedidoId: 9 })
    expect(c.borrador.lineas).toHaveLength(1)
    expect(c.borrador.lineas[0]).toMatchObject({ productoId: 5, modo: 'PACK', packs: 1, unidadesPorPack: 12, cantidadMilesimas: 12_000, costoUnitarioCentavos: 100_000, costoPackCentavos: 1_200_000 })
    expect(c.aviso).toContain('Es lo que recibiste con el celular')
    expect(c.aviso).toContain('Faltaron 2 productos.')
  })
  it('si llegó todo, el aviso no habla de faltantes', async () => {
    const renglones = [{ productoId: 5, unidadesPorPack: 12, esperadaMilesimas: 24_000, recibidaMilesimas: 24_000 }]
    await llegoPedido(pedido, productosApi, null, { recibidaEn: '2026-12-31T14:40:00.000Z', faltaron: 0, renglones })
    expect(cantidad()).toEqual([24_000])
    expect(compraPrecargada.actual!.aviso).not.toContain('Falt')
  })
})
