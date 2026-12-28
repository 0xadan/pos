// U-131: el rótulo «Redondear al más cercano, de a» salía cortado.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import AumentoMasivo from './AumentoMasivo.svelte'

describe('AumentoMasivo', () => {
  it('el rótulo del redondeo entra entero', () => {
    const h = render(AumentoMasivo, { props: { productosApi: {} as never, rubros: [], categorias: [], proveedores: [] } }).body
    expect(h).toContain('>Redondear de a<')
  })
  // RF-13: sin filtros no se puede pedir la vista previa, y se dice antes de apretar.
  it('sin filtros, «Ver cómo quedan» arranca apagado y dice «Elegí al menos uno»', () => {
    const h = render(AumentoMasivo, { props: { productosApi: {} as never, rubros: [], categorias: [], proveedores: [] } }).body
    expect(h).toContain('Elegí al menos uno.')
    expect(h).toMatch(/<button type="submit" disabled=""[^>]*>[\s\S]{0,80}Ver cómo quedan/)
  })
})
