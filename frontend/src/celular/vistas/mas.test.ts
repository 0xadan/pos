// T-AND1-02 tanda 5, CP-105, RF-75 RF-81 (lámina 04e «Más» y «Cobros recibidos»).
//
// Contrato:
//   Mas.svelte suma la prop opcional «cuentas»: { deben?: number; aRevisar?: number; sinVer?: number }
//   CobrosRecibidos.svelte props: { cobros: CobroRecibido[]; filtro: 'hoy' | 'revisar'; franja }
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import CobrosRecibidos from './CobrosRecibidos.svelte'
import Mas from './Mas.svelte'

const nada = () => {}
const mas = (rol: 'DUENO' | 'CAJERO') =>
  render(Mas, {
    props: {
      operador: { usuarioId: 1, nombre: 'Adán', rol },
      nombre: 'Celu',
      vinculado: null,
      instalada: true,
      cambiar: nada,
      instalar: nada,
      cuentas: { deben: 4, aRevisar: 3, sinVer: 2 },
    } as never,
  }).body

describe('Más', () => {
  it('el Dueño ve los avisos; el Cajero no', () => {
    const d = mas('DUENO')
    for (const t of ['Vender', 'Clientes y fiado', '4 deben', 'Cobros recibidos', '3 a revisar', 'Avisos', '2 sin ver']) expect(d).toContain(t)
    const c = mas('CAJERO')
    expect(c).toContain('Clientes y fiado')
    expect(c).toContain('Cobros recibidos')
    expect(c).not.toContain('Avisos')
    expect(c).not.toContain('sin ver')
    expect(d).not.toContain('$')
  })
})

// T-AND1-03 (lámina 04j): en la vista simple se entra por Más; solo el Dueño.
describe('entrada al asistente', () => {
  const simple = (rol: 'DUENO' | 'CAJERO', conSimple = true) =>
    render(Mas, { props: { operador: { usuarioId: 1, nombre: 'Adán', rol }, nombre: 'Celu', vinculado: null, instalada: true, cambiar: nada, instalar: nada, simple: conSimple } as never }).body
  it('solo el Dueño y solo en la vista simple', () => {
    expect(simple('DUENO')).toContain('#/asistente')
    expect(simple('CAJERO')).not.toContain('#/asistente')
    expect(simple('DUENO', false)).not.toContain('#/asistente')
  })
})

describe('cobros recibidos', () => {
  const cobro = {
    id: 1,
    cuentaCobroId: 1,
    cuentaNombre: 'Mercado Pago · Local',
    operacionId: '123',
    montoCentavos: 1_567_650,
    fechaPago: '2026-12-29T13:26:00.000Z',
    tipo: 'TRANSFERENCIA_CVU' as const,
    estado: 'ARevisar' as const,
    pagoId: null,
    ventaNumeroTicket: null,
    e2eFin: null,
    nombrePagador: 'Juan P.',
  }
  it('es solo para mirar', () => {
    const h = render(CobrosRecibidos, { props: { cobros: [cobro], filtro: 'revisar', franja: 'conectado' } }).body
    expect(h).toContain('$15.676,50')
    expect(h).toContain('Juan P.')
    expect(h).toContain('A revisar')
    expect(h).toContain('Se resuelven en la PC')
    for (const no of ['Facturar', 'No es venta', 'Unir']) expect(h).not.toContain(no)
  })
  it('sin nada a revisar', () => {
    const h = render(CobrosRecibidos, { props: { cobros: [], filtro: 'revisar', franja: 'conectado' } }).body
    expect(h).toContain('No hay cobros a revisar.')
  })
})
