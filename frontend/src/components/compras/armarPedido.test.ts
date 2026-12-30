// RF-18 (T-AND2-03): sin lo marcado ni el grupo, lo sugerido mira desde la última compra al proveedor, como Reposición.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { irA } from '../../stores/ruta.svelte'
import { armarPedido } from './armarPedido'

vi.mock('../../stores/ruta.svelte', () => ({ irA: vi.fn() }))

const grupo = (proveedorId: number, productoId: number) => ({
  proveedorId,
  items: [{ productoId, tipo: 'NORMAL', cantidadSugeridaMilesimas: 24_000, unidadesPorPack: 12, motivo: 'SE_VENDE' }],
})

function api(grupos: unknown[]) {
  const reposicion = vi.fn(async () => ({ grupos }))
  const crear = vi.fn(async () => ({ id: 31 }))
  return { reposicion, crear, cliente: { pedidos: async () => [], reposicion, crear } as unknown as Parameters<typeof armarPedido>[0] }
}

describe('armarPedido desde la ficha del proveedor', () => {
  beforeEach(() => vi.mocked(irA).mockClear())

  it('pide lo vendido desde la última compra y arma el pedido de ese proveedor, no el de otro', async () => {
    const { reposicion, crear, cliente } = api([grupo(3, 100), grupo(7, 200)])
    await armarPedido(cliente, 7)
    expect(reposicion).toHaveBeenCalledWith({ desdeUltimaCompra: true })
    expect(crear).toHaveBeenCalledExactlyOnceWith({
      proveedorId: 7,
      incluyeCostos: false,
      items: [{ productoId: 200, cantidadMilesimas: 24_000, unidadesPorPack: 12, cantidadSugeridaMilesimas: 24_000, motivo: 'SE_VENDE' }],
    })
    expect(vi.mocked(irA).mock.calls[0]![0]).toMatch(/pedidos\/31$/)
  })
  it('sin nada que sugerirle, abre el pedido nuevo vacío', async () => {
    const { crear, cliente } = api([grupo(3, 100)])
    await armarPedido(cliente, 7)
    expect(crear).not.toHaveBeenCalled()
    expect(vi.mocked(irA).mock.calls[0]![0]).toMatch(/pedidos\/nuevo\/7$/)
  })
})
