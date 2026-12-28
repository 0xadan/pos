// U-095: los campos obligatorios de la oferta van marcados y el error sale debajo del suyo.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import CampoOferta from './CampoOferta.svelte'
import ProductosOferta from './ProductosOferta.svelte'
import { formNuevo } from '../../lib/ofertasVista'

describe('CampoOferta', () => {
  it('marca el obligatorio sin cambiar el texto del rótulo', () => {
    const h = render(CampoOferta, { props: { rotulo: 'Título', valor: '', testid: 't', obligatorio: true } }).body
    expect(h).toContain('aria-required="true"')
    expect(h).toContain('title="Obligatorio"')
    expect(h).toMatch(/<label[^>]*>(<!--[^>]*-->)*Título(<!--[^>]*-->)*<\/label>/)
    expect(render(CampoOferta, { props: { rotulo: 'Margen', valor: '', testid: 't' } }).body).not.toContain('Obligatorio')
  })
})

describe('ProductosOferta', () => {
  it('el error de los productos va debajo de su buscador', () => {
    const props = { form: formNuevo(null, '2026-12-27'), tipo: 'CRUZADA' as const, info: {}, deshabilitado: false, productosApi: {} as never, onElegir: () => {}, onQuitar: () => {}, errorProductos: 'Elegí el producto que lleva.', errorComplemento: 'Elegí el que se ofrece.' }
    const h = render(ProductosOferta, { props }).body
    expect(h.indexOf('Elegí el producto que lleva.')).toBeGreaterThan(h.indexOf('buscar-producto-oferta'))
    expect(h.indexOf('Elegí el producto que lleva.')).toBeLessThan(h.indexOf('buscar-producto-complemento'))
    expect(h.indexOf('Elegí el que se ofrece.')).toBeGreaterThan(h.indexOf('buscar-producto-complemento'))
  })
})
