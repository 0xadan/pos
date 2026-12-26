// T-PC4-01, tanda 3 y T-DIS-06 carril A. 10.4, ADR 0028: «Exportar a la balanza» va en el menú «Más» de
// Productos (relevamiento c.3); ExportarPLU solo hace el pedido (`exportar()`, uno por vez) y muestra el
// resultado como aviso bajo la cabecera. Sin DOM: se prueba el HTML inicial que genera Svelte en el servidor
// (`render` de svelte/server); el clic, los mensajes y el role="alert" de la falla van en Playwright
// (e2e/productos-balanza.spec.ts); los textos, en lib/balanza.test.ts.
//
// Contrato de ExportarPLU.svelte:
//   props: { productosApi: ClienteProductos, enVuelo?: boolean (bindable) }   // usa productosApi.exportarPLU()
//   export exportar(): Promise<void>
//   data-testid: exportar-plu-resultado (región de resultado, aria-live="polite")
//   Estado inicial: sin mensajes (ni role="alert") y sin llamar a la API.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import ExportarPLU from './ExportarPLU.svelte'
import type { ClienteProductos } from '../../lib/productosApi'

describe('ExportarPLU (ADR 0028)', () => {
  it('no llama a la API ni muestra mensajes antes de exportar', () => {
    const productosApi = { exportarPLU: vi.fn() } as unknown as ClienteProductos
    const h = render(ExportarPLU, { props: { productosApi } }).body
    expect(productosApi.exportarPLU).not.toHaveBeenCalled()
    expect(h).not.toContain('role="alert"')
    expect(h).not.toContain('Se exportaron')
    expect(h).toMatch(/data-testid="exportar-plu-resultado"[^>]*aria-live="polite"|aria-live="polite"[^>]*data-testid="exportar-plu-resultado"/)
  })
})
