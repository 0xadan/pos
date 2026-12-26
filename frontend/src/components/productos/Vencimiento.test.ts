// RF-36 (propuesta 0143): estado inicial de «Vence el» (render de servidor, sin DOM); guardar y el Cajero van en
// e2e/productos-vencimiento.spec.ts.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import Vencimiento from './Vencimiento.svelte'
import type { ClienteProductos } from '../../lib/productosApi'

const productosApi = { cambiarVencimiento: vi.fn() } as unknown as ClienteProductos
const html = (venceEl: string | null) => render(Vencimiento, { props: { productoId: 7, venceEl, productosApi } }).body

describe('Vencimiento (RF-36)', () => {
  beforeEach(() => void vi.useFakeTimers({ now: new Date('2026-12-26T15:00:00Z') }))
  afterEach(() => void vi.useRealTimers())

  it('es un campo de fecha; sin fecha no avisa', () => {
    const h = html(null)
    expect(h).toContain('type="date"')
    expect(h).toContain('Vence el')
    expect(h).not.toContain('vence-aviso')
  })

  it('cerca o pasada, avisa; lejos, no', () => {
    expect(html('2026-12-27')).toContain('mañana')
    expect(html('2026-12-20')).toContain('vencido')
    expect(html('2027-06-01')).not.toContain('vence-aviso')
  })
})
