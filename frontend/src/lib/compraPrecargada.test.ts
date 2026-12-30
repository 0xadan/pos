// «Corregir» una compra (RF-65, propuesta 0067): abre otra con los mismos datos, incluido el descuento de la boleta (RF-41).
import { describe, expect, it } from 'vitest'
import { esLaMismaCompra, pedidoCompra, totalConDescuento } from './compra'
import { compraDesdeEncargo, compraParaCorregir } from './compraPrecargada'
import type { Compra } from './comprasApi'
import type { ClienteCostoImpuestos } from './costoImpuestos'
import type { EncargoPC } from './encargo'
import type { Pedido } from './reposicionApi'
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

// El cálculo del backend (`shared/dinero`), para enteros que no dejan medio centavo.
const costoApi: ClienteCostoImpuestos = {
  calcular: async (ls) =>
    ls.map((l) => {
      const final = Math.round((l.netoCentavos * (10_000 + l.ivaPb + l.otrosImpuestosPb)) / 10_000)
      const iva = Math.round((l.netoCentavos * l.ivaPb) / 10_000)
      return { netoCentavos: l.netoCentavos, ivaCentavos: iva, otrosImpuestosCentavos: final - iva - l.netoCentavos, finalCentavos: final }
    }),
}
const item = (productoId: number, neto: number, final: number, cantidadMilesimas = 10_000, unidadesPorPack = 1) => ({
  productoId, descripcion: 'x', cantidadMilesimas, unidadesPorPack, costoUnitarioCentavos: final, costoNetoUnitarioCentavos: neto,
})
const conImpuestos = (items: ReturnType<typeof item>[], ivaCentavos: number, percepcionesCentavos: number): Compra =>
  ({ ...compra, items, ivaCentavos, percepcionesCentavos, descuentoCentavos: undefined }) as unknown as Compra

// SIM-20261228 M2 (RF-65, RF-92): la nueva lleva los mismos impuestos, no solo el mismo total.
describe('compraParaCorregir con impuestos', () => {
  it('IVA 21 % y otros 3 %: los mismos costos, IVA y percepciones', async () => {
    const c = conImpuestos([item(5, 100_000, 124_000), item(6, 33_333, 41_333)], 210_000 + 70_000, 30_000 + 10_000)
    const { borrador, aviso } = await compraParaCorregir(c, productosApi, '2026-12-25', costoApi)
    expect(borrador.impuestos).toMatchObject({ modo: 'SUMAR', ivaPb: 2100, otros: '3' })
    expect(borrador.lineas.map((l) => [l.precioProveedorCentavos, l.costoUnitarioCentavos])).toEqual([[100_000, 124_000], [33_333, 41_333]])
    expect(pedidoCompra(borrador)).toMatchObject({ ok: true, pedido: { iva_centavos: 280_000, percepciones_centavos: 40_000 } })
    expect(esLaMismaCompra(borrador, c)).toBe(true)
    expect(aviso).not.toContain('impuestos')
  })

  it('con un producto al 10,5 %, sin otros: cada uno con su IVA', async () => {
    const c = conImpuestos([item(5, 100_000, 121_000), item(6, 200_000, 221_000), item(7, 50_000, 60_500)], 210_000 + 210_000 + 105_000, 0)
    const { borrador } = await compraParaCorregir(c, productosApi, '2026-12-25', costoApi)
    expect(borrador.impuestos).toMatchObject({ modo: 'SUMAR', ivaPb: 2100, otros: '0' })
    expect(borrador.lineas.map((l) => l.ivaPropioPb ?? null)).toEqual([null, 1050, null])
    expect(pedidoCompra(borrador)).toMatchObject({ pedido: { iva_centavos: 525_000, percepciones_centavos: 0 } })
  })

  it('por pack y con «otros» de 10,5 %: el costo guardado no cambia ni un centavo', async () => {
    // Pack de 6 a $1.000 sin impuestos: 166,67 por unidad; final 1.315, 219,17 por unidad.
    const c = conImpuestos([item(5, 16_667, 21_917, 12_000, 6)], 42_000, 21_000)
    const { borrador } = await compraParaCorregir(c, productosApi, '2026-12-25', costoApi)
    expect(borrador.impuestos).toMatchObject({ modo: 'SUMAR', ivaPb: 2100, otros: '10,5' })
    expect(borrador.lineas[0]).toMatchObject({ modo: 'PACK', packs: 2, costoUnitarioCentavos: 21_917 })
    expect(esLaMismaCompra(borrador, c)).toBe(true)
    const p = pedidoCompra(borrador)
    const d = p.ok ? (p.pedido as { iva_centavos: number; percepciones_centavos: number }) : null
    // Subtotal + IVA + percepciones = total, y el IVA a menos de un centavo por unidad del guardado.
    expect(d !== null && 16_667 * 12 + d.iva_centavos + d.percepciones_centavos).toBe(21_917 * 12)
    expect(Math.abs((d?.iva_centavos ?? 0) - 42_000)).toBeLessThanOrEqual(12)
  })

  it('un renglón bonificado (costo 0) y un descuento no hacen perder los impuestos de los demás', async () => {
    const c = { ...conImpuestos([item(5, 100_000, 124_000), item(6, 0, 0)], 210_000, 30_000), descuentoCentavos: 40_000 } as Compra
    const { borrador } = await compraParaCorregir(c, productosApi, '2026-12-25', costoApi)
    expect(borrador.impuestos).toMatchObject({ modo: 'SUMAR', ivaPb: 2100, otros: '3' })
    expect(borrador.lineas.map((l) => [l.costoUnitarioCentavos, l.ivaPropioPb])).toEqual([[124_000, null], [0, null]])
    expect(borrador.descuento).toBe('400')
  })

  it('si no se pueden deducir, el costo queda y lo avisa', async () => {
    const c = conImpuestos([item(5, 100_000, 133_700), item(6, 100_000, 118_800)], 210_000, 30_000)
    const { borrador, aviso } = await compraParaCorregir(c, productosApi, '2026-12-25', costoApi)
    expect(borrador.impuestos.modo).toBe('FINAL')
    expect(borrador.lineas.map((l) => l.costoUnitarioCentavos)).toEqual([133_700, 118_800])
    expect(aviso).toContain('impuestos')
  })

  it('si el servidor no contesta, no arma la compra (la anterior no se anula)', async () => {
    const c = conImpuestos([item(5, 100_000, 124_000)], 210_000, 30_000)
    await expect(compraParaCorregir(c, productosApi, '2026-12-25', { calcular: () => Promise.reject(new Error('sin red')) })).rejects.toThrow('sin red')
  })
})

describe('compraParaCorregir', () => {
  it('RF-65: lleva el descuento de la boleta: mismo total y misma deuda', async () => {
    const { borrador } = await compraParaCorregir(compra, productosApi, '2026-12-25', costoApi)
    expect(pedidoCompra(borrador)).toMatchObject({ ok: true, pedido: { descuento_centavos: 1000000, pago: { estado: 'PENDIENTE' } } })
    expect(totalConDescuento(borrador)).toBe(9000000)
    expect(esLaMismaCompra(borrador, compra)).toBe(true)
    expect(esLaMismaCompra({ ...borrador, descuento: '' }, compra)).toBe(false)
  })

  it('sin descuento no manda el campo', async () => {
    const { borrador } = await compraParaCorregir({ ...compra, descuentoCentavos: undefined }, productosApi, '2026-12-25', costoApi)
    const p = pedidoCompra(borrador)
    expect(p.ok && 'descuento_centavos' in p.pedido).toBe(false)
    expect(totalConDescuento(borrador)).toBe(10000000)
  })

  it.each([
    ['abc', 'Revisá el descuento.'],
    ['100000', 'El descuento tiene que ser menor que el total.'],
  ])('descuento «%s»: no se guarda', async (descuento, error) => {
    const { borrador } = await compraParaCorregir(compra, productosApi, '2026-12-25', costoApi)
    expect(pedidoCompra({ ...borrador, descuento })).toEqual({ ok: false, error })
  })
})

// T-AND2-03, RF-78: «Llegó» en una compra encargada carga lo que respondió quien compró, con el precio que pagó.
describe('compraDesdeEncargo', () => {
  const respuesta = { resultado: 'LLEVADO', cantidad: 24_000, porBulto: 12, precioBulto: 2_950_050, reemplazo: null, hora: '2026-12-30T13:24:00.000Z' }
  const renglon = (o: object) => ({ id: 1, productoId: 5, nombre: 'Aceite', pesable: false, rubro: null, motivo: null, cantidad: 24_000, porBulto: 12, piezas: null, ultimoCosto: 241_000, respuesta, ...o })
  const encargo = (renglones: object[]) => ({ comprador: 'Ana', renglones }) as unknown as EncargoPC
  const pedido = { id: 9, proveedorId: 7 } as Pedido

  it('usa el precio del pack tal como se pagó y deja afuera lo que no había', async () => {
    const e = encargo([renglon({}), renglon({ id: 2, productoId: 6, respuesta: { ...respuesta, resultado: 'NO_HABIA', cantidad: 0, precioBulto: null } })])
    const { borrador, aviso } = await compraDesdeEncargo(pedido, e, productosApi, '2026-12-30')
    expect(borrador).toMatchObject({ proveedorId: 7, pedidoId: 9, fecha: '2026-12-30' })
    expect(borrador.lineas).toHaveLength(1)
    // 2.950.050 / 12 = 245.837,5: el medio centavo sube.
    expect(borrador.lineas[0]).toMatchObject({ productoId: 5, modo: 'PACK', packs: 2, unidadesPorPack: 12, costoPackCentavos: 2_950_050, costoUnitarioCentavos: 245_838 })
    expect(aviso).toContain('Es lo que anotó Ana')
    expect(aviso).not.toContain('afuera')
  })

  it('avisa cuántos quedaron sin responder', async () => {
    const e = encargo([renglon({}), renglon({ id: 2, productoId: 6, respuesta: null }), renglon({ id: 3, productoId: 8, respuesta: null })])
    const { borrador, aviso } = await compraDesdeEncargo(pedido, e, productosApi, '2026-12-30')
    expect(borrador.lineas.map((l) => l.productoId)).toEqual([5])
    expect(aviso).toContain('Quedaron afuera 2 productos sin responder.')
  })

  it('con uno solo sin responder lo dice en singular', async () => {
    const e = encargo([renglon({}), renglon({ id: 2, productoId: 6, respuesta: null })])
    const { aviso } = await compraDesdeEncargo(pedido, e, productosApi, '2026-12-30')
    expect(aviso).toContain('Quedó afuera 1 producto sin responder.')
  })

  it('el mismo producto a dos precios entra en una línea y el aviso lo nombra', async () => {
    const e = encargo([
      renglon({ respuesta: { ...respuesta, cantidad: 10_000, porBulto: 1, precioBulto: 10_000 } }),
      renglon({ id: 2, respuesta: { ...respuesta, cantidad: 10_000, porBulto: 1, precioBulto: 12_000 } }),
    ])
    const { borrador, aviso } = await compraDesdeEncargo(pedido, e, productosApi, '2026-12-30')
    expect(borrador.lineas).toHaveLength(1)
    expect(borrador.lineas[0]).toMatchObject({ cantidadMilesimas: 20_000, costoUnitarioCentavos: 11_000 })
    expect(aviso).toContain('Aceite lo llevó a más de un precio: va el promedio.')
  })
})
