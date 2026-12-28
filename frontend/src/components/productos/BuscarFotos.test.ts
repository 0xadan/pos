// RF-56 (pedido del Dueño, 2026-12-28): «Buscar fotos» sale del encabezado de Productos; queda un botón con todas las
// letras al elegir «Sin foto», donde hace falta. El recorrido, en e2e/productos-foto.spec.ts.
import { describe, expect, it } from 'vitest'
import productos from '../../views/Productos.svelte?raw'
import lista from './ListaProductos.svelte?raw'

describe('buscar las fotos que faltan', () => {
  it('no está en el encabezado, sí con el filtro «Sin foto»', () => {
    expect(productos).not.toContain('ir-fotos')
    expect(lista).toMatch(/\{#if revisar === 'sin_foto'\}<Boton[^>]*data-testid="ir-fotos">Buscar las fotos en internet<\/Boton>/)
  })
})
