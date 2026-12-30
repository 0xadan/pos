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
})
