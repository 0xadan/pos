// RF-33: la lista de «Ventas» avisa del tope solo cuando se llega a él.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { VentaResumen } from '../../lib/devolucionesApi'
import TablaVentas from './TablaVentas.svelte'

const venta = (id: number): VentaResumen =>
  ({ id, numeroTicket: id, fechaHora: '2026-12-28T13:00:00Z', estado: 'Confirmada', totalFinalCentavos: 119_000, medios: ['EFECTIVO'], cliente: null, factura: 'SIN' }) as unknown as VentaResumen
const html = (cuantas: number, tope: number): string =>
  render(TablaVentas, {
    props: { ventas: Array.from({ length: cuantas }, (_, i) => venta(i + 1)), cargando: false, seleccionadaId: null, tope, hoy: '2026-12-28', onElegir: () => {} },
  }).body

describe('TablaVentas: aviso del tope', () => {
  it('con pocas ventas no dice nada del tope', () => {
    expect(html(7, 200)).not.toContain('200')
  })
  it('al llegar al tope lo dice', () => {
    expect(html(3, 3)).toContain('más recientes')
  })
})
