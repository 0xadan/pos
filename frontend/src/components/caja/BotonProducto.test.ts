// RF-56, RF-63, RN-15: botón de producto del panel con foto (T-PC5-04, tanda 2). Se prueba el HTML de svelte/server;
// los clics, el foco y las medidas van en e2e/caja-pesables-foto.spec.ts.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import BotonProducto from './BotonProducto.svelte'
import type { ProductoPanel } from '../../lib/panel'

const JAMON: ProductoPanel = {
  posicion: null, productoId: 7, nombre: 'Jamón cocido', tipo: 'PESABLE', codigoGenerico: null, plu: 101,
  precioVentaCentavos: null, precioKgCentavos: 1_200_000, categoriaId: 2, categoriaNombre: 'Fiambrería',
  rubroId: 2, rubroNombre: 'Fiambrería', activo: true, fotoUrl: '/api/productos/7/foto?v=ab12',
}
const SIN_FOTO: ProductoPanel = { ...JAMON, productoId: 8, nombre: 'Queso', plu: 102, fotoUrl: null }
const noop = () => {}

function html(producto: ProductoPanel, extra: Record<string, unknown> = {}): string {
  return render(BotonProducto, { props: { producto, onElegir: noop, ...extra } }).body
}

describe('BotonProducto con fotos en la pestaña', () => {
  it('con foto: miniatura propia, alt vacío, sin arrastrar, y el PLU debajo del nombre', () => {
    const h = html(JAMON, { conFotos: true })
    expect(h).toContain('data-testid="boton-foto"')
    expect(h).toContain('src="/api/productos/7/foto?v=ab12"')
    expect(h).toMatch(/<img[^>]*alt=""/)
    expect(h).toMatch(/<img[^>]*draggable="false"/)
    expect(h.indexOf('Jamón cocido')).toBeLessThan(h.indexOf('data-testid="boton-plu"'))
    expect(h).toMatch(/data-testid="boton-plu"[^>]*>101</)
    expect(h).toContain('tabindex="-1"')
  })

  it('sin foto en una pestaña con fotos: hueco con fondo `fondo`, sin <img> y con el PLU debajo', () => {
    const h = html(SIN_FOTO, { conFotos: true })
    expect(h).toContain('data-testid="boton-foto-hueco"')
    expect(h).toContain('bg-fondo')
    expect(h).not.toContain('<img')
    expect(h).toMatch(/data-testid="boton-plu"[^>]*>102</)
  })

  it('el precio no se trunca: sin text-ellipsis ni truncate', () => {
    const h = html(JAMON, { conFotos: true })
    expect(h).not.toContain('truncate')
    expect(h).not.toContain('text-ellipsis')
    expect(h).toMatch(/\$1\.200<\/span>.*los 100 g/) // RF-63: los fiambres, cada 100 g
  })

  it('sin conFotos: sin hueco ni miniatura de foto, aunque el producto tenga fotoUrl (como hoy)', () => {
    const h = html(JAMON)
    expect(h).not.toContain('boton-foto')
    expect(h).not.toContain('boton-plu')
    expect(h).not.toContain('<img')
    expect(h).toContain('min-h-15.5')
  })
})
