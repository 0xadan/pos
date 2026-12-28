// T-DIS-22 (RF-12, propuesta 0062, ADR 0080): tarjeta «Foto» del alta con la foto que sugiere una fuente de códigos.
// La miniatura es una ruta de este sistema (nunca una dirección de afuera), «Usar esta foto» es solo del Dueño y una
// foto que vino de una fuente muestra de dónde salió.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import FotoProducto from './FotoProducto.svelte'
import type { FotoSugerida } from '../../lib/ean'

const SUGERIDA: FotoSugerida = {
  url: '/api/catalogo/ean/7790000000010/foto-sugerida',
  codigo: '7790000000010',
  fuente: 'openfoodfacts',
  licencia: 'CC BY-SA 3.0',
  enlace: 'https://ficha.example/product/7790000000010',
}
const base = { productoId: null, fotoUrl: null, esDueno: true, alCambiar: vi.fn(), alAviso: vi.fn(), alElegirDiferida: vi.fn() }
const html = (props: Record<string, unknown>) => render(FotoProducto, { props: { ...base, ...props } as never }).body

describe('FotoProducto: foto sugerida (RF-12)', () => {
  it('Dueño con sugerencia: miniatura propia, fuente y «Usar esta foto»', () => {
    const h = html({ sugerida: SUGERIDA })
    const bloque = h.match(/data-testid="foto-sugerida"[\s\S]*?<\/button>/)
    expect(bloque, h).not.toBeNull()
    expect(bloque![0]).toContain('src="/api/catalogo/ean/7790000000010/foto-sugerida"')
    expect(bloque![0]).toContain('Open Food Facts')
    expect(bloque![0]).toContain('Usar esta foto')
    expect(h).not.toMatch(/src="https?:/)
    // Sigue pudiendo subir la suya.
    expect(h).toContain('foto-subir')
    expect(h).toContain('foto-webcam')
  })

  it('el Cajero no ve la sugerencia', () => {
    const h = html({ sugerida: SUGERIDA, esDueno: false })
    expect(h).not.toContain('Usar esta foto')
    expect(h).not.toContain('foto-sugerida')
  })

  it('sin sugerencia no hay bloque', () => {
    expect(html({})).not.toContain('foto-sugerida')
  })

  it('ya elegida: pasa a ser la foto de la tarjeta, con su atribución y sin el botón', () => {
    const h = html({ sugerida: SUGERIDA, sugeridaElegida: true, fotoUrl: SUGERIDA.url, atribucion: SUGERIDA })
    expect(h).not.toContain('Usar esta foto')
    expect(h).toMatch(/data-testid="foto-miniatura"/)
    const linea = h.match(/data-testid="foto-atribucion"[\s\S]*?<\/p>/)
    expect(linea?.[0]).toContain('Open Food Facts')
    expect(linea?.[0]).toContain('CC BY-SA 3.0')
    expect(linea?.[0]).toContain('href="https://ficha.example/product/7790000000010"')
    expect(h).toContain('Quitar la foto')
  })

  it('en la ficha de un producto guardado: la atribución sin enlace va como texto', () => {
    const h = html({ productoId: 12, fotoUrl: '/api/productos/12/foto?v=ab12', atribucion: { fuente: 'openfoodfacts', licencia: 'CC BY-SA 3.0', enlace: '' } })
    const linea = h.match(/data-testid="foto-atribucion"[\s\S]*?<\/p>/)
    expect(linea?.[0]).toContain('Open Food Facts · CC BY-SA 3.0')
    expect(linea?.[0]).not.toContain('<a')
  })

  it('una foto propia no lleva línea de atribución, y la sugerencia solo se ofrece en el alta', () => {
    const h = html({ productoId: 12, fotoUrl: '/api/productos/12/foto?v=ab12', sugerida: SUGERIDA })
    expect(h).not.toContain('foto-atribucion')
    expect(h).not.toContain('Usar esta foto')
  })
})
