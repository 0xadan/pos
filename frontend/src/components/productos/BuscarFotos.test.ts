// U-103 (parte chica): a 1366 los botones del encabezado de Productos bajaban de renglón. «Buscar fotos» queda solo con
// el ícono en pantallas angostas, sin perder el nombre. Sin DOM: el ancho se comprueba en e2e/productos-foto.spec.ts.
import { describe, expect, it } from 'vitest'
import productos from '../../views/Productos.svelte?raw'

describe('«Buscar fotos» en el encabezado de Productos', () => {
  it('a 1366 queda el ícono, con nombre y title', () => {
    const boton = productos.split('\n').find((l) => l.includes('data-testid="ir-fotos"')) ?? ''
    expect(boton).toContain('title="Buscar fotos"')
    expect(boton).toContain('<span class="max-[1439px]:sr-only">Buscar fotos</span>')
  })
})
