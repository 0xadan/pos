// RF-06 CP-07: un solo armado del cobro, con uno o varios medios.
import { describe, expect, it } from 'vitest'
import { diferenciaReparto, faltaSinPago, montoRepartido } from './repartoCobro'

const p = (id: number, monto = '') => ({ id, monto })

describe('reparto del cobro', () => {
  it('un solo medio sin monto escrito cobra todo', () => {
    expect(montoRepartido(1, [p(1)], 680_000)).toBe(680_000)
    expect(diferenciaReparto([p(1)], 680_000)).toBe(0)
  })
  it('un solo medio con menos deja lo que falta; con más, se pasa', () => {
    expect(diferenciaReparto([p(1, '1000')], 680_000)).toBe(580_000)
    expect(diferenciaReparto([p(1, '7000')], 680_000)).toBe(-20_000)
  })
  it('tres medios: el último lleva el resto, nunca $0 ni de más', () => {
    const pagos = [p(1, '5000'), p(2, '1000'), p(3)]
    expect(montoRepartido(3, pagos, 680_000)).toBe(80_000)
    expect(faltaSinPago(3, pagos, 680_000)).toBe(80_000)
    expect(diferenciaReparto(pagos, 680_000)).toBe(0)
  })
  it('al cambiar un monto escrito, el que no tiene monto se ajusta', () => {
    expect(montoRepartido(2, [p(1, '4000,50'), p(2)], 680_000)).toBe(279_950)
    expect(montoRepartido(2, [p(1, '4000,'), p(2)], 680_000)).toBe(280_000)
  })
  it('lo escrito que no se entiende no vale nada y no se inventa', () => {
    expect(montoRepartido(1, [p(1, 'x')], 680_000)).toBeNull()
    expect(diferenciaReparto([p(1, 'x')], 680_000)).toBe(680_000)
  })
  it('los demás ya cubren todo: el resto es 0, no negativo', () => {
    expect(montoRepartido(2, [p(1, '9000'), p(2)], 680_000)).toBe(0)
    expect(diferenciaReparto([p(1, '9000'), p(2)], 680_000)).toBe(-220_000)
  })
  it('con dos sin monto, el resto va al último y el otro queda sin valor', () => {
    expect(montoRepartido(1, [p(1), p(2)], 680_000)).toBeNull()
    expect(montoRepartido(2, [p(1), p(2)], 680_000)).toBe(680_000)
  })
})
