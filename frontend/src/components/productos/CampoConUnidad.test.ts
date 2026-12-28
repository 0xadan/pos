// 0161 punto 20 (U-127): el precio grande tiene forma de campo (borde y fondo blanco) porque se puede escribir.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import CampoConUnidad from './CampoConUnidad.svelte'

describe('CampoConUnidad «precio»', () => {
  it('con borde y fondo blanco', () => {
    const h = render(CampoConUnidad, { props: { id: 'prod-precio', valor: '2500', diseno: 'precio', importe: true } }).body
    const caja = h.match(/<div[^>]*class="([^"]*)"/)![1].split(/\s+/)
    expect(caja).toEqual(expect.arrayContaining(['border', 'border-borde-control', 'bg-superficie']))
  })
})
