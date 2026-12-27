// Auditoría 2026-12-26, U-045: la tabla dice «Faltan $500», como la ficha, y no «-$500». RN-22, CP-93.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'

const lote = (lote: string, diferencia: number) => ({
  cuentaCobroId: 1, cuentaNombre: 'Posnet Caja', lote, cantidadPagos: 2, esperadoCentavos: 1_000_000, declaradoCentavos: 1_000_000 + diferencia,
  diferenciaCentavos: diferencia, anuladoOtroTurnoCentavos: 0, porControlar: true, cierres: [{ conciliacionId: 1, turnoId: 1, cierre: '2026-12-21T23:30:00Z', cantidadPagos: 2, esperadoCentavos: 1_000_000, declaradoCentavos: null, diferenciaCentavos: null }], control: null,
})
vi.mock('../stores/lotesTarjeta.svelte', () => ({
  clienteLotes: {},
  lotesTarjeta: { estado: { huboLotes: true, porControlar: [lote('12', -50_000), lote('13', 120_050)], controlados: [], cargado: true, error: false }, cargar: vi.fn() },
}))

describe('Lotes de tarjeta: la diferencia', () => {
  it('se dice en palabras, sin el signo menos', async () => {
    const { default: Vista } = await import('./LotesTarjeta.svelte')
    const tabla = render(Vista).body.split('data-testid="ficha-lote"')[0]
    expect(tabla).toContain('Faltan $500')
    expect(tabla).toContain('Sobran $1.200,50')
    expect(tabla).not.toContain('-$500')
  })
})
