// T-AND1-02 tanda 4, RF-23: textos de las láminas 04e y lo que no puede aparecer mientras no se sabe de la plata.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { VentaCelular } from '../stores/venta.svelte'
import CorteCobro from './CorteCobro.svelte'
import EsperaCobro from './EsperaCobro.svelte'
import VentaHecha from './VentaHecha.svelte'

const venta = (datos: object): VentaCelular => ({ cuentas: [], error: null, ocupado: false, elegida: null, ...datos }) as unknown as VentaCelular
const cobro = (candidatas: object[]) => ({
  medio: 'TRANSFERENCIA',
  montoCentavos: 329_000,
  venceEn: '2030-01-01T15:00:00Z',
  ventanaHasta: null,
  cuentaCobroId: 1,
  candidatas,
})

describe('esperando la transferencia', () => {
  it('sin candidatas se puede cargar a mano; con una que llegó, no', () => {
    const sin = render(EsperaCobro, { props: { venta: venta({ cobro: cobro([]), intento: null }), franja: 'conectado' } }).body
    expect(sin).toContain('Ya pagó: cargar a mano')
    expect(sin).toContain('Cancelar el cobro')
    const con = render(EsperaCobro, {
      props: { venta: venta({ cobro: cobro([{ id: 9, montoCentavos: 329_000, creado: '2030-01-01T14:50:00Z' }]), intento: null }), franja: 'conectado' },
    }).body
    expect(con).toContain('Llegó')
    expect(con).toContain('Confirmar')
    expect(con).not.toContain('cargar a mano')
  })
})

describe('se cortó la conexión', () => {
  const intento = { medio: 'EFECTIVO', totalCentavos: 329_000, hora: null }

  it('mientras no se sabe no hay forma de cobrar', () => {
    for (const tarde of [false, true]) {
      const h = render(CorteCobro, { props: { venta: venta({ fase: 'corte', tarde, intento }), franja: 'sin_red', verTicket: () => {} } }).body
      expect(h).toContain('$3.290,00')
      expect(h).not.toContain('Cobrar de nuevo')
    }
  })

  it('sabiendo que no quedó, se puede cobrar de nuevo', () => {
    const h = render(CorteCobro, { props: { venta: venta({ fase: 'no_quedo', intento }), franja: 'conectado', verTicket: () => {} } }).body
    expect(h).toContain('Cobrar de nuevo')
  })
})

describe('venta hecha', () => {
  it('muestra el total y el vuelto del servidor', () => {
    const hecha = { ventaId: 4, totalCentavos: 329_000, vueltoCentavos: 71_000, medio: 'EFECTIVO', cuenta: null, cliente: null, debeCentavos: null }
    const h = render(VentaHecha, { props: { venta: venta({ hecha, impresion: 'no' }), franja: 'conectado' } }).body
    expect(h).toContain('$4.000,00')
    expect(h).toContain('$710,00')
    expect(h).toContain('Imprimir ticket')
  })
})
