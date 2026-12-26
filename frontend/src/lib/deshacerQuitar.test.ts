// N5 (C-Quitar-renglon): el «Deshacer» vale hasta que se agregue el próximo producto.
import { describe, expect, it } from 'vitest'
import { recordarQuitado, sigueEnPie } from './deshacerQuitar'
import type { ItemTicket, VentaTicket } from './ticket'

const item = (id: number, cantidadMilesimas = 1000): ItemTicket => ({
  id, productoId: id, tipo: 'PRODUCTO', descripcion: `Producto ${id}`, cantidadMilesimas, unidadesPorPack: 1,
  precioUnitarioCentavos: 100_000, importeCentavos: 235_000,
})
const venta = (items: ItemTicket[], id = 7) => ({ id, items }) as VentaTicket

describe('deshacer el renglón quitado', () => {
  const q = recordarQuitado(7, item(2, 3000), venta([item(1)]))

  it('dice qué se quitó', () => {
    expect(q.texto).toBe('Quitaste 3 × Producto 2 ($2.350).')
  })
  it('sigue mientras no se agregue nada (también con el ticket vacío)', () => {
    expect(sigueEnPie(q, venta([item(1)]))).toBe(true)
    expect(sigueEnPie(q, venta([]))).toBe(true)
    expect(sigueEnPie(recordarQuitado(7, item(1), venta([])), null)).toBe(true)
  })
  it('se cae si la venta se fue', () => {
    expect(sigueEnPie(q, null)).toBe(false)
  })
  it('se cae al agregar un producto, sumar uno o cambiar de venta', () => {
    expect(sigueEnPie(q, venta([item(1), item(3)]))).toBe(false)
    expect(sigueEnPie(q, venta([item(1, 2000)]))).toBe(false)
    expect(sigueEnPie(q, venta([item(1)], 8))).toBe(false)
  })
})
