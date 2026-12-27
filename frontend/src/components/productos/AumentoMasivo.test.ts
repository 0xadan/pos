// U-131: el rótulo «Redondear al más cercano, de a» salía cortado.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import AumentoMasivo from './AumentoMasivo.svelte'

describe('AumentoMasivo', () => {
  it('el rótulo del redondeo entra entero', () => {
    const h = render(AumentoMasivo, { props: { productosApi: {} as never, rubros: [], categorias: [], proveedores: [] } }).body
    expect(h).toContain('>Redondear de a<')
  })
})
