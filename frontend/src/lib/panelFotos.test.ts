// RF-56, RF-63: regla de la pestaña del panel con fotos (T-PC5-04, tanda 2). Si algún botón de la pestaña tiene
// foto, todos van iguales (misma altura, PLU debajo); sin ninguna foto, la pestaña queda como siempre.
import { describe, expect, it } from 'vitest'
import type { ProductoPanel } from './panel'
import { pestanaConFotos } from './panelFotos'

function prod(id: number, fotoUrl: string | null): ProductoPanel {
  return {
    posicion: null, productoId: id, nombre: `P${id}`, tipo: 'PESABLE', codigoGenerico: null, plu: 100 + id,
    precioVentaCentavos: null, precioKgCentavos: 1_200_000, categoriaId: 1, categoriaNombre: 'Fiambrería',
    rubroId: 1, rubroNombre: 'Fiambrería', activo: true, fotoUrl,
  }
}

describe('pestanaConFotos', () => {
  it('lista vacía: false', () => {
    expect(pestanaConFotos([])).toBe(false)
  })
  it('ningún botón con foto: false (queda como hoy)', () => {
    expect(pestanaConFotos([prod(1, null), prod(2, null)])).toBe(false)
  })
  it('un solo botón con foto: true para toda la pestaña', () => {
    expect(pestanaConFotos([prod(1, null), prod(2, '/api/productos/2/foto?v=a1'), prod(3, null)])).toBe(true)
  })
  it('todos con foto: true', () => {
    expect(pestanaConFotos([prod(1, '/api/productos/1/foto'), prod(2, '/api/productos/2/foto')])).toBe(true)
  })
})
