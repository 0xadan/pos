// Auditoría 2026-12-26, U-037: «Ventas sin factura» dice cuáles son (no toda venta sin factura: el efectivo y el fiado
// no la llevan). RN-04, RN-19.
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
    const html = render(Vista).body
    expect(html).toContain('Ventas sin factura · 1')
    expect(html).toContain(CUALES)
  })
})

// Auditoría 2026-12-26, U-086: la nota de crédito sale de la venta, y desde Facturas no había camino a la lista.
describe('Facturas: camino a las ventas', () => {
  it('tiene un botón «Ventas» que lleva a la lista de ventas', async () => {
    const { default: Vista } = await import('./FacturacionPendiente.svelte')
    const html = render(Vista).body
    const b = /<a\b[^>]*data-testid="facturas-ventas"[^>]*>(.*?)<\/a>/s.exec(html)
    expect(b?.[0]).toContain('href="#/informes/ventas"')
    expect(b?.[1].replace(/<[^>]+>/g, '').trim()).toBe('Ventas')
  })
})
