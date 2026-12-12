// T-PC4-01, tanda 3. 10.4, ADR 0028: botón «Exportar a la balanza» en Productos
// (visible, con mouse/táctil, sin atajo nuevo). Sin librería de componentes ni
// DOM: se prueba el HTML inicial que genera Svelte en el servidor (`render` de
// svelte/server), como ComprobantesVenta.test.ts; el clic, el doble clic, los
// mensajes y el role="alert" de la falla van en Playwright
// (e2e/productos-balanza.spec.ts); los textos, en lib/balanza.test.ts.
//
// Contrato de ExportarPLU.svelte:
//   props: { productosApi: ClienteProductos }   // usa productosApi.exportarPLU()
//   data-testid: exportar-plu (el <button>), exportar-plu-resultado (región de resultado, aria-live="polite")
//   Estado inicial: <button type="button"> con el texto «Exportar a la balanza», sin `disabled`;
//   sin mensajes (ni role="alert") hasta el primer clic. Mientras hay un pedido en vuelo el botón
//   queda disabled (un doble clic no duplica la llamada).
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import ExportarPLU from './ExportarPLU.svelte'
import type { ClienteProductos } from '../../lib/productosApi'

function html(): string {
  const productosApi = { exportarPLU: vi.fn() } as unknown as ClienteProductos
  return render(ExportarPLU, { props: { productosApi } }).body
}

describe('ExportarPLU (ADR 0028)', () => {
  it('muestra el botón «Exportar a la balanza» habilitado', () => {
    const h = html()
    const m = h.match(/<button[^>]*data-testid="exportar-plu"[^>]*>([\s\S]*?)<\/button>/)
    expect(m, h).not.toBeNull()
    expect(m![1].replace(/<[^>]+>/g, '').trim()).toBe('Exportar a la balanza')
    expect(m![0]).not.toMatch(/\sdisabled(=|\s|>)/)
    expect(m![0]).toContain('type="button"')
  })

  it('no llama a la API ni muestra mensajes antes del primer clic', () => {
    const productosApi = { exportarPLU: vi.fn() } as unknown as ClienteProductos
    const h = render(ExportarPLU, { props: { productosApi } }).body
    expect(productosApi.exportarPLU).not.toHaveBeenCalled()
    expect(h).not.toContain('role="alert"')
    expect(h).not.toContain('Listo:')
    expect(h).toContain('data-testid="exportar-plu-resultado"')
  })
})
