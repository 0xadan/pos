// RF-57 RF-73 @PC-5 HU-11 HU-22 T-PC5-02: textos de la pieza (puros, sin DOM).
//
import { describe, expect, it } from 'vitest'
import type { Publicacion } from '../publicacionApi'
import { avisoEstado, textoPublicada } from './textos'

const item = { productoId: 1, nombre: 'Tregar Yogur Bebible 900ml', tipoProducto: 'NORMAL' as const, cantidadMilesimas: 1000, rol: 'ITEM' as const, fotoUrl: null }

export function pub(parcial: Partial<Publicacion> = {}): Publicacion {
  return {
    ofertaId: 1,
    titulo: '2 Yogures Tregar 900ml a $3.500',
    tipo: 'CANTIDAD',
    estado: 'ACTIVA',
    vigente: true,
    precioCentavos: 350000,
    cantidadMinima: 2,
    descuentoCentavos: null,
    descuentoPb: null,
    precioNormalCentavos: 420000,
    precioOfertaCentavos: 350000,
    vigenciaDesde: '2030-12-18T03:00:00.000Z',
    vigenciaHasta: '2030-12-21T02:59:59.999Z',
    vigenciaTexto: 'Válido del 18/12 al 20/12.',
    publicadaEn: null,
    items: [item],
    textoPropuesto: '¡Oferta! 2 Yogures Tregar 900ml a $3.500\nVálido del 18/12 al 20/12.',
    ...parcial,
  }
}

describe('textoPublicada (hora argentina)', () => {
  it('15/12 13:20 UTC → «Publicada el 15/12 10:20»', () => {
    expect(textoPublicada('2026-12-15T13:20:00.000Z')).toBe('Publicada el 15/12 10:20')
  })
  it('cruce de medianoche: 16/12 02:30 UTC → «15/12 23:30»', () => {
    expect(textoPublicada('2026-12-16T02:30:00.000Z')).toBe('Publicada el 15/12 23:30')
  })
})

describe('avisoEstado', () => {
  it('FINALIZADA: «Esta oferta ya terminó.» (aunque tampoco esté vigente)', () => {
    expect(avisoEstado(pub({ estado: 'FINALIZADA', vigente: false }))).toBe('Esta oferta ya terminó.')
  })
  it('BORRADOR o no vigente: «Esta oferta no está vigente.»', () => {
    expect(avisoEstado(pub({ estado: 'BORRADOR', vigente: false }))).toBe('Esta oferta no está vigente.')
    expect(avisoEstado(pub({ estado: 'ACTIVA', vigente: false }))).toBe('Esta oferta no está vigente.')
  })
  it('ACTIVA y vigente: sin aviso', () => {
    expect(avisoEstado(pub())).toBeNull()
  })
})
