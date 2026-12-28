// RF-93, RN-21: fila «Grupo de precio» de la ficha. HTML del servidor (svelte/server); los flujos van en
// e2e/productos-grupos.spec.ts.
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import GrupoFichaProducto from './GrupoFichaProducto.svelte'

// `stores/ruta.svelte` lee `location` al importarse; en el entorno de Node no existe.
vi.hoisted(() => {
  Object.assign(globalThis, { location: { hash: '#/productos/1' } })
})

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const ficha = (grupo: { id: number; nombre: string; cantidadProductos: number } | null, puedeCambiar: boolean) =>
  render(GrupoFichaProducto, { props: { gruposApi: {} as never, productoId: 1, grupo, puedeCambiar, producto: { precioCentavos: 250_000, costoCentavos: 185_000 } } }).body
const g = { id: 7, nombre: 'Coca-Cola 1,5 L', cantidadProductos: 3 }

describe('GrupoFichaProducto', () => {
  it('Dueño con grupo: nombre, cantidad y «Ver grupo»', () => {
    const t = texto(ficha(g, true))
    expect(t).toContain('Precio del grupo «Coca-Cola 1,5 L».')
    expect(t).toContain('los 3 productos')
    expect(t).toContain('Ver grupo')
  })
  it('Dueño sin grupo: elegir uno o crearlo', () => {
    const h = ficha(null, true)
    expect(h).toContain('grupo-buscar')
    expect(texto(h)).toContain('Crear grupo')
  })
  it('RN-21 Cajero sin grupo: no ofrece sumar ni crear', () => {
    const h = ficha(null, false)
    expect(texto(h)).toContain('Sin grupo de precio')
    expect(h).not.toContain('<button')
    expect(h).not.toContain('grupo-buscar')
  })
})
