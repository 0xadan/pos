// RF-55 (auditoría 2026-12-26, U-052): después de cobrar en efectivo con la factura pedida, el resumen dice cómo va la
// factura, con el mismo renglón «Factura C» que el resumen de un cobro digital.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import FacturaDespues from './FacturaDespues.svelte'

describe('FacturaDespues', () => {
  it('arranca diciendo que la factura está saliendo', () => {
    const h = render(FacturaDespues, { props: { ventaId: 7, imprime: true } }).body
    expect(h).toMatch(/>Factura<\/span>/)
    expect(h).toContain('Saliendo: se imprime sola en unos segundos')
    expect(h).toContain('data-testid="ultima-venta-factura"')
  })
  it('cobro mixto: un renglón por pago que se factura', () => {
    const partes = [{ medio: 'QR' as const, montoCentavos: 400_000 }, { medio: 'TRANSFERENCIA' as const, montoCentavos: 300_000 }]
    const h = render(FacturaDespues, { props: { ventaId: 7, imprime: true, partes } }).body
    expect(h).toContain('QR $4.000')
    expect(h).toContain('Transferencia $3.000')
  })
  it('sin impresión no promete papel', () => {
    const h = render(FacturaDespues, { props: { ventaId: 7, imprime: false } }).body
    expect(h).toContain('Saliendo…')
    expect(h).not.toContain('se imprime sola')
  })
})
