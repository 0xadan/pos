// RF-57 RF-73 @PC-5 HU-11 HU-22 T-PC5-02: textos de la pieza (puros, sin DOM).
//
// Contrato (lib/publicar/textos.ts; `Publicacion` e `ItemPublicacion` salen de ../publicacionApi):
//   tituloPieza(p: Publicacion): string
//   rotuloItem(it: ItemPublicacion): string
//   vigenciaPieza(vigenciaTexto: string): string       // sin el punto final
//   ahorro(p: Publicacion): number | null               // centavos enteros; null si <= 0
//   textoPublicada(iso: string): string                 // «Publicada el dd/mm hh:mm» en America/Argentina/Buenos_Aires
//   avisoEstado(p: Publicacion): string | null
import { describe, expect, it } from 'vitest'
import type { ItemPublicacion, Publicacion } from '../publicacionApi'
import { ahorro, avisoEstado, rotuloItem, textoPublicada, tituloPieza, vigenciaPieza } from './textos'

function item(nombre: string, cantidadMilesimas = 1000, tipoProducto: 'NORMAL' | 'PESABLE' = 'NORMAL'): ItemPublicacion {
  return { productoId: 1, nombre, tipoProducto, cantidadMilesimas, rol: 'ITEM', fotoUrl: null }
}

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
    items: [item('Tregar Yogur Bebible 900ml')],
    textoPropuesto: '¡Oferta! 2 Yogures Tregar 900ml a $3.500\nVálido del 18/12 al 20/12.',
    ...parcial,
  }
}

describe('tituloPieza (HU-11, decisión 6)', () => {
  it('CANTIDAD: cantidad mínima + nombre del producto', () => {
    expect(tituloPieza(pub())).toBe('2 Tregar Yogur Bebible 900ml')
  })
  it('PRECIO de un ítem: el nombre solo', () => {
    expect(tituloPieza(pub({ tipo: 'PRECIO', cantidadMinima: null, items: [item('Hamburguesa')] }))).toBe('Hamburguesa')
  })
  it('PRECIO pesable: «250 g de X», «1,5 kg de X» y «1 kg de X»', () => {
    const p = (m: number) => pub({ tipo: 'PRECIO', cantidadMinima: null, items: [item('Salame Milán', m, 'PESABLE')] })
    expect(tituloPieza(p(250))).toBe('250 g de Salame Milán')
    expect(tituloPieza(p(1500))).toBe('1,5 kg de Salame Milán')
    expect(tituloPieza(p(1000))).toBe('1 kg de Salame Milán')
  })
  it('varios ítems: el título de la oferta', () => {
    const p = pub({ tipo: 'COMBO', titulo: 'Combo hamburguesa', cantidadMinima: null, items: [item('Hamburguesa'), item('Pan')] })
    expect(tituloPieza(p)).toBe('Combo hamburguesa')
  })
})

describe('rotuloItem (tarjetas de Combo y Grilla)', () => {
  it('cantidad mayor a 1: «Nombre xN»; cantidad 1: el nombre', () => {
    expect(rotuloItem(item('Hamburguesas', 4000))).toBe('Hamburguesas x4')
    expect(rotuloItem(item('Pan'))).toBe('Pan')
  })
  it('pesable: gramos o kilos', () => {
    expect(rotuloItem(item('Salame Milán', 200, 'PESABLE'))).toBe('200 g de Salame Milán')
    expect(rotuloItem(item('Queso', 1500, 'PESABLE'))).toBe('1,5 kg de Queso')
  })
})

describe('vigenciaPieza (decisión 2: sin punto final)', () => {
  it('saca el punto; sin punto queda igual', () => {
    expect(vigenciaPieza('Válido del 18/12 al 20/12.')).toBe('Válido del 18/12 al 20/12')
    expect(vigenciaPieza('Válido solo el 20/12.')).toBe('Válido solo el 20/12')
    expect(vigenciaPieza('Válido solo el 20/12')).toBe('Válido solo el 20/12')
  })
})

describe('ahorro (RF-73, centavos enteros)', () => {
  it('normal − oferta: $700 = 70000', () => {
    expect(ahorro(pub({ precioNormalCentavos: 420000, precioOfertaCentavos: 350000 }))).toBe(70000)
  })
  it('con centavos queda exacto', () => {
    expect(ahorro(pub({ precioNormalCentavos: 125050, precioOfertaCentavos: 100000 }))).toBe(25050)
  })
  it('null si el normal es igual o menor que el de oferta', () => {
    expect(ahorro(pub({ precioNormalCentavos: 350000, precioOfertaCentavos: 350000 }))).toBeNull()
    expect(ahorro(pub({ precioNormalCentavos: 300000, precioOfertaCentavos: 350000 }))).toBeNull()
  })
})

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
