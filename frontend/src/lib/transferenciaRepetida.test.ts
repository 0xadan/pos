// RN-03 (T-NUE-154): qué cobros muestra «¿Es la misma transferencia?».
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import { cuantasHay, deQueEs, parecidasDe } from './transferenciaRepetida'

const crudas = [
  { clave: 'pago-8', numero_ticket: 1279, creado: '2026-12-30T13:39:00.000Z', a_mano: true },
  { clave: 'pago-5', numero_ticket: null, creado: '2026-12-30T12:30:00.000Z', a_mano: false },
]

describe('transferencia repetida (RN-03)', () => {
  it('lee los cobros del 409', () => {
    const l = parecidasDe(new ErrorApi('transferencia_repetida', 'x', 409, { parecidas: crudas }))
    expect(l).toEqual([
      { clave: 'pago-8', numeroTicket: 1279, creado: '2026-12-30T13:39:00.000Z', aMano: true },
      { clave: 'pago-5', numeroTicket: null, creado: '2026-12-30T12:30:00.000Z', aMano: false },
    ])
    expect(l!.map(deQueEs)).toEqual(['Venta 1.279', 'Pago de una cuenta'])
  })
  it('otro error, o uno sin cobros para mostrar, no pregunta', () => {
    expect(parecidasDe(new ErrorApi('ticket_modificado', 'x', 409, { parecidas: crudas }))).toBeNull()
    expect(parecidasDe(new ErrorApi('transferencia_repetida', 'x', 409))).toBeNull()
    expect(parecidasDe(new ErrorApi('transferencia_repetida', 'x', 409, { parecidas: [] }))).toBeNull()
    expect(parecidasDe(new Error('x'))).toBeNull()
  })
  it('singular y plural', () => {
    expect(cuantasHay(1)).toBe('Ya hay un cobro por transferencia de')
    expect(cuantasHay(3)).toBe('Ya hay 3 cobros por transferencia de')
  })
})
