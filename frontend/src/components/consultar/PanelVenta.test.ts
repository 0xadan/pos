// RF-33 RN-04 (auditoría 2026-12-26, U-121): en el detalle de una venta devuelta, lo que falta devolver se dice en criollo.
import { createRawSnippet } from 'svelte'
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import PanelVenta from './PanelVenta.svelte'

const detalle = {
  venta: { id: 5, numeroTicket: 5, fechaHora: '2026-12-27T13:00:00Z', estado: 'DevueltaParcial', cliente: null, totalFinalCentavos: 670_000 },
  pagos: [], itemsDevolvibles: [], remanenteCentavos: 420_050, mediosRemanentes: {},
  devoluciones: [{ id: 1, fechaHora: '2026-12-27T14:00:00Z', montoCentavos: 249_950, motivo: 'Vencido' }],
}

describe('detalle de una venta con devoluciones', () => {
  it('dice «Todavía se pueden devolver» con el importe del backend', () => {
    const html = render(PanelVenta, {
      props: { detalle: detalle as never, cargando: false, hoy: '2026-12-27', facturas: createRawSnippet(() => ({ render: () => '<span></span>' })) },
    }).body.replace(/<!--[^>]*-->/g, '')
    expect(html).toContain('Todavía se pueden devolver $4.200,50')
    expect(html).not.toContain('Remanente')
  })
})
