// «Corregir» una compra (RF-65, propuesta 0067): abre otra con los mismos datos, incluido el descuento de la boleta (RF-41).
import { describe, expect, it } from 'vitest'
import { esLaMismaCompra, pedidoCompra, totalConDescuento } from './compra'
import { compraParaCorregir } from './compraPrecargada'
import type { Compra } from './comprasApi'
import type { ClienteProductos, Producto } from './productosApi'

const productosApi = {
  ver: async (id: number) => ({ id, nombre: 'Yerba', tipo: 'NORMAL', activo: true, costoCentavos: 1000000 }) as Producto,
} as Pick<ClienteProductos, 'ver'>

// $100.000 en productos con $10.000 de bonificación: total y deuda de $90.000.
const compra = {
  id: 1,
  proveedorId: 7,
  fecha: '2026-12-20',
  numeroComprobante: 'A-1',
  pedidoId: null,
  totalCentavos: 9000000,
  descuentoCentavos: 1000000,
  pago: { estado: 'PENDIENTE', vence: '2026-12-30' },
  items: [{ productoId: 5, cantidadMilesimas: 10000, unidadesPorPack: 1, costoUnitarioCentavos: 1000000 }],
} as unknown as Compra

describe('compraParaCorregir', () => {
  it('RF-65: lleva el descuento de la boleta: mismo total y misma deuda', async () => {
    const { borrador } = await compraParaCorregir(compra, productosApi, '2026-12-25')
    expect(pedidoCompra(borrador)).toMatchObject({ ok: true, pedido: { descuento_centavos: 1000000, pago: { estado: 'PENDIENTE' } } })
    expect(totalConDescuento(borrador)).toBe(9000000)
    expect(esLaMismaCompra(borrador, compra)).toBe(true)
    expect(esLaMismaCompra({ ...borrador, descuento: '' }, compra)).toBe(false)
  })

  it('sin descuento no manda el campo', async () => {
    const { borrador } = await compraParaCorregir({ ...compra, descuentoCentavos: undefined }, productosApi, '2026-12-25')
    const p = pedidoCompra(borrador)
    expect(p.ok && 'descuento_centavos' in p.pedido).toBe(false)
    expect(totalConDescuento(borrador)).toBe(10000000)
  })

  it.each([
    ['abc', 'Revisá el descuento.'],
    ['100000', 'El descuento tiene que ser menor que el total.'],
  ])('descuento «%s»: no se guarda', async (descuento, error) => {
    const { borrador } = await compraParaCorregir(compra, productosApi, '2026-12-25')
    expect(pedidoCompra({ ...borrador, descuento })).toEqual({ ok: false, error })
  })
})
