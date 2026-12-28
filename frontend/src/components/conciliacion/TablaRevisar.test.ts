// FIX-20261228 R-2: «Negocio» va en un renglón, cortado con «…», y entero en el `title` (cambia U-085, 2026-12-26).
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
  // RF-89, FIX-20261228 R-2
  it('un nombre largo va en un renglón con «…» y entero en el title', () => {
    const nombre = 'Almacén con certificado por vencer'
    const html = render(TablaRevisar, { props: { filas: [fila], negocio: () => nombre, sinFilas: '', alIr: vi.fn(), cobroDe: () => null } }).body
    const celda = new RegExp(`<span role="cell"([^>]*)>(?:<!--[^>]*-->)*${nombre}`).exec(html)?.[1] ?? ''
    expect(celda).toMatch(/class="[^"]*\btruncate\b/)
    expect(celda).not.toContain('wrap-break-word')
    expect(celda).toContain(`title="${nombre}"`)
  })
})
