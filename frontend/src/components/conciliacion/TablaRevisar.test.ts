// RF-89 (I-Conciliacion): el detalle va separado del título con « · », como en las filas de cobros.
import { render } from 'svelte/server'
import { expect, it } from 'vitest'
import type { Inconsistencia } from '../../lib/conciliacionApi'
import TablaRevisar from './TablaRevisar.svelte'

it('el título y la venta se leen «Factura anulada y sin rehacer · Venta 0004»', () => {
  const fila: Inconsistencia = {
    tipo: 'anulada_sin_rehacer', cuit: '20111111112', fecha: '2026-12-25', detalle: '', montoCentavos: 2_000_000, montoComprobanteCentavos: null,
    acciones: ['revisar'], pantalla: '', pagoId: 1, ventaId: 4, ventaNumero: 4, cobroRecibidoId: null, comprobanteId: 1, devolucionId: null, notaCredito: false,
  }
  const html = render(TablaRevisar, { props: { filas: [fila], negocio: () => 'Almacén', sinFilas: '', alIr() {}, cobroDe: () => null } }).body
  expect(html.replace(/<[^>]*>/g, '')).toContain('Factura anulada y sin rehacer · Venta 0004')
})
