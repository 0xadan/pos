// RF-36 (propuesta 0143): textos de la fecha de vencimiento.
import { describe, expect, it } from 'vitest'
import { avisoVence, diasHasta, fechaVence } from './vencimiento'

const HOY = '2026-12-26'

describe('vencimiento (RF-36)', () => {
  it('fechaVence da vuelta el día y pone «—» sin fecha', () => {
    expect(fechaVence('2027-01-20')).toBe('20/01/2027')
    expect(fechaVence(null)).toBe('—')
    expect(fechaVence('')).toBe('—')
  })

  it('diasHasta cuenta días de calendario', () => {
    expect(diasHasta('2027-01-02', HOY)).toBe(7)
    expect(diasHasta(HOY, HOY)).toBe(0)
    expect(diasHasta('2026-12-25', HOY)).toBe(-1)
  })

  it.each([
    [null, null],
    ['2027-01-03', null],
    ['2027-01-02', { texto: 'Vence el 02/01', corto: 'en 7 días', vencido: false }],
    ['2026-12-27', { texto: 'Vence mañana', corto: 'mañana', vencido: false }],
    ['2026-12-26', { texto: 'Vence hoy', corto: 'hoy', vencido: false }],
    ['2026-12-20', { texto: 'Venció el 20/12', corto: 'vencido', vencido: true }],
    ['2025-12-20', { texto: 'Venció el 20/12/2025', corto: 'vencido', vencido: true }],
  ])('avisoVence(%s)', (vence, quiero) => {
    expect(avisoVence(vence, HOY)).toEqual(quiero)
  })
})
