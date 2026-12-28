// RF-40: el precio de venta es un recuadro todo amarillo, sin otro borde adentro (pedido del Dueño, 2026-12-28); mientras
// se escribe se marca el contorno del recuadro.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import CampoConUnidad from './CampoConUnidad.svelte'
import RecuadroPrecio from './RecuadroPrecio.svelte'

const conBorde = (h: string): string[] => [...h.matchAll(/class="([^"]*)"/g)].flatMap((m) => m[1].split(/\s+/)).filter((c) => c === 'border' || c === 'border-azul')

describe('el precio de venta', () => {
  it('en la ficha: sin borde ni fondo propios', () => {
    const h = render(CampoConUnidad, { props: { id: 'prod-precio', valor: '2500', diseno: 'precio', importe: true } }).body
    expect(conBorde(h)).toEqual([])
    expect(h).not.toContain('bg-superficie')
  })
  it('en las otras ventanas: el mismo recuadro, y el foco se ve en su contorno', () => {
    const h = render(RecuadroPrecio, { props: { id: 'grupo-precio', rotulo: 'Precio', value: '2500' } }).body
    expect(h).toContain('bg-amarillo')
    expect(h).toContain('for="grupo-precio"')
    expect(conBorde(h)).toEqual([])
    expect(h).toContain('focus-within:shadow-')
  })
  it('los demás campos con unidad siguen con su borde', () => {
    expect(conBorde(render(CampoConUnidad, { props: { id: 'prod-costo', valor: '1', diseno: 'base' } }).body)).toEqual(['border'])
  })
})
