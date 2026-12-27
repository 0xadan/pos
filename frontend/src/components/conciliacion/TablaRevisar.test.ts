// Auditoría 2026-12-26, U-085: el negocio se lee entero.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import TablaRevisar from './TablaRevisar.svelte'
import type { Inconsistencia } from '../../lib/conciliacionApi'

const fila: Inconsistencia = {
  tipo: 'sin_comprobante', cuit: '20123456786', fecha: '2026-12-18', detalle: '', montoCentavos: 1_320_000, montoComprobanteCentavos: null,
  acciones: ['facturar'], pantalla: 'comprobantes', pagoId: 1, ventaId: 2, ventaNumero: 2, cobroRecibidoId: null, comprobanteId: null,
  devolucionId: null, notaCredito: false,
} as Inconsistencia

describe('Conciliación: «Negocio»', () => {
  it('no se corta: baja de renglón', () => {
    const html = render(TablaRevisar, { props: { filas: [fila], negocio: () => 'Verdulería y fiambrería La Esquina', sinFilas: '', alIr: vi.fn(), cobroDe: () => null } }).body
    const celda = /<span role="cell" class="([^"]*)">(?:<!--[^>]*-->)*Verdulería y fiambrería La Esquina/.exec(html)?.[1] ?? ''
    expect(celda).toContain('wrap-break-word')
    expect(celda).not.toContain('truncate')
  })
})
