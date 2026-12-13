// T-DIS-02 tanda 2: cabecera «N artículos · kg» del ticket. RF-60, RF-63.
import { describe, expect, it } from 'vitest'
import type { ItemTicket } from './ticket'
import { resumenArticulos, textoResumenArticulos } from './ticketResumen'

function item(p: Partial<ItemTicket>): ItemTicket {
  return {
    id: 1, productoId: 1, tipo: 'PRODUCTO', descripcion: 'x', cantidadMilesimas: 1000,
    unidadesPorPack: 1, precioUnitarioCentavos: 100, importeCentavos: 100, ...p,
  }
}

describe('resumenArticulos', () => {
  it('sin ítems: 0 artículos y sin kilos', () => {
    expect(resumenArticulos([])).toEqual({ articulos: 0, kgMilesimas: null })
    expect(textoResumenArticulos([])).toBe('0 artículos')
  })
  it('cuenta filas, no unidades', () => {
    expect(textoResumenArticulos([item({ cantidadMilesimas: 2000 })])).toBe('1 artículos')
  })
  it('suma solo los pesables, en milésimas enteras', () => {
    const items = [
      item({ id: 1, cantidadMilesimas: 2000 }),
      item({ id: 2, tipo: 'PESABLE', cantidadMilesimas: 250 }),
      item({ id: 3, tipo: 'PESABLE', cantidadMilesimas: 1100 }),
    ]
    expect(resumenArticulos(items)).toEqual({ articulos: 3, kgMilesimas: 1350 })
    expect(textoResumenArticulos(items)).toBe('3 artículos · 1,350 kg')
  })
})
