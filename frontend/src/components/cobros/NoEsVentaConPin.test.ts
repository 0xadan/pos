// N-37 (RN-21, ADR 0084): «No es venta» de un cobro que hace esperar a un pago pide el PIN en la ventana de siempre.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { CobroRecibido } from '../../lib/cobrosRecibidos'
import NoEsVentaConPin from './NoEsVentaConPin.svelte'

const cobro: CobroRecibido = {
  id: 7,
  cuentaCobroId: 1,
  cuentaNombre: 'Cuenta Mostrador',
  operacionId: '123456',
  montoCentavos: 125050,
  fechaPago: '2026-12-18T15:30:00Z',
  tipo: 'TRANSFERENCIA_CVU',
  estado: 'ARevisar',
  pagoId: null,
  ventaNumeroTicket: null,
  e2eFin: null,
}

describe('NoEsVentaConPin', () => {
  // N-37: la frase del backend, el importe y el campo del PIN.
  it('muestra el motivo, el cobro y el campo del PIN', () => {
    const motivo = 'Ingresá el PIN del Dueño para marcar que no es venta.'
    const h = render(NoEsVentaConPin, { props: { cobro, motivo, accion: async () => {}, alTerminar: () => {} } }).body
    expect(h).toContain(motivo)
    expect(h).toContain('$1.250,50')
    expect(h).toContain('data-testid="ventana-pin-campo"')
  })
})
