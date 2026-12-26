// I32 (RF-38, RN-04, ADR 0109 y 0124): anulada entera, la factura de un pago digital se puede hacer de nuevo desde la
// venta; si la venta tiene devoluciones no, y hay que avisarlo antes.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { FacturaNC } from '../../lib/comprobantesApi'
import VentanaNotaCreditoVenta from './VentanaNotaCreditoVenta.svelte'

const factura = (id: number, medio: FacturaNC['medio']): FacturaNC => ({ id, puntoVenta: 3, numero: 1900 + id, montoCentavos: 1_300_000, saldoCentavos: 1_300_000, ncConCaeCentavos: 0, medio })
const pintar = (facturas: FacturaNC[], extra: { ventaId?: number; numeroTicket?: number; conDevoluciones?: boolean; cuenta?: { nombre: string } } = { ventaId: 1, numeroTicket: 1284 }) =>
  render(VentanaNotaCreditoVenta, { props: { ...extra, facturas, onListo() {}, onVolver() {} } }).body
const AVISO = 'no se va a poder volver a facturar desde el sistema'
const SE_PUEDE = 'vas a poder hacer la factura de nuevo desde esta venta'

describe('aviso al anular la factura de un pago digital', () => {
  it.each([
    ['TRANSFERENCIA', 'transferencia'],
    ['QR', 'QR'],
    ['TARJETA', 'tarjeta'],
  ] as const)('%s: por el total, dice que se puede hacer de nuevo', (medio, nombre) => {
    const h = pintar([factura(1, medio)])
    expect(h).toContain(SE_PUEDE)
    expect(h).not.toContain(AVISO)
    expect(h).toContain(`Es la factura de un pago con ${nombre}.`)
  })

  it('con devoluciones avisa que no se va a poder', () => {
    const h = pintar([factura(1, 'QR')], { ventaId: 1, numeroTicket: 1284, conDevoluciones: true })
    expect(h).toContain(AVISO)
    expect(h).not.toContain(SE_PUEDE)
  })

  it('la «C» del efectivo o del fiado no avisa: se puede facturar de nuevo', () => {
    expect(pintar([factura(1, null)])).not.toContain('nc-aviso-refacturar')
  })

  it('manda la factura elegida (la primera), no las demás', () => {
    expect(pintar([factura(1, null), factura(2, 'QR')])).not.toContain(SE_PUEDE)
  })

  it('la de un cobro de cuenta no avisa', () => {
    expect(pintar([factura(1, null)], { cuenta: { nombre: 'Marta' } })).not.toContain(AVISO)
  })
})
