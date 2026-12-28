// Auditoría 2026-12-26, U-037: «Ventas sin factura» dice cuáles son (no toda venta sin factura: el efectivo y el fiado
// no la llevan). RN-04, RN-19.
import { readFileSync } from 'node:fs'
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'

vi.mock('../stores/facturacionPendiente.svelte', () => ({
  clientePendientes: {},
  facturacionPendiente: {
    estado: {
      datos: {
        comprobantes: [],
        eventos: [],
        omitidos: [{ eventoId: 1, ventaId: 5, creado: '2026-12-20T12:00:00Z' }],
        descartados: [],
      },
      cargando: false,
      error: null,
    },
    cargar: vi.fn(),
    observar: vi.fn(),
  },
}))

const CUALES = 'Solo las que tenían que llevar factura y no la tienen. El efectivo y el fiado no la llevan si no la pedís.'

describe('Facturas: «Ventas sin factura»', () => {
  it('dice cuáles son', async () => {
    const { default: Vista } = await import('./FacturacionPendiente.svelte')
    expect(render(Vista).body).toContain('Ventas sin factura · 1')
    // La frase vive en la pestaña, que no se puede elegir en este render: se mira la fuente.
    expect(readFileSync(new URL('./FacturacionPendiente.svelte', import.meta.url), 'utf8')).toContain(CUALES)
  })
})

// Auditoría 2026-12-26, U-086: la nota de crédito sale de la venta, y desde Facturas no había camino a la lista.
describe('Facturas: camino a las ventas', () => {
  it('tiene un botón «Buscar una venta», que abre «Consultar ventas» y no el informe', async () => {
    const { default: Vista } = await import('./FacturacionPendiente.svelte')
    const html = render(Vista).body
    const b = /<button\b[^>]*data-testid="facturas-ventas"[^>]*>(.*?)<\/button>/s.exec(html)
    expect(b?.[1].replace(/<[^>]+>/g, '').trim()).toBe('Buscar una venta')
    expect(html).not.toContain('href="#/informes/ventas"')
  })
})
