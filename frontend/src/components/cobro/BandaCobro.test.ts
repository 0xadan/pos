// RF-06: una sola franja con uno o varios medios (decisión del Dueño, 2026-12-26).
import { describe, expect, it } from 'vitest'
import { bandaCobro } from './vistaCobro'

const base = { conPagos: false, faltaCentavos: 680_000, recargoCentavos: 0, totalFinalCentavos: 680_000, articulos: 3 }

describe('franja del cobro', () => {
  it('sin otros pagos: «A cobrar» el total, con los artículos', () => {
    expect(bandaCobro(base)).toMatchObject({ rotulo: 'A cobrar', importe: '$6.800', nota: '3 artículos', ticket: null, recargo: null })
    expect(bandaCobro({ ...base, articulos: 1 }).nota).toBe('1 artículo')
  })
  it('con pagos anotados: «Falta cobrar» y el total del ticket aparte', () => {
    expect(bandaCobro({ ...base, conPagos: true, faltaCentavos: 180_000 })).toMatchObject({ rotulo: 'Falta cobrar', importe: '$1.800', totalTicket: '$6.800', nota: '' })
  })
  it('con recargo de tarjeta: el importe grande lo incluye y se ve de qué se compone', () => {
    expect(bandaCobro({ ...base, conPagos: true, faltaCentavos: 100_000, recargoCentavos: 10_000 })).toMatchObject({ importe: '$1.100', ticket: '$1.000', recargo: '$100' })
  })
  it('si los demás ya cubren de más, nunca queda negativo', () => {
    expect(bandaCobro({ ...base, conPagos: true, faltaCentavos: -500 }).importe).toBe('$0')
  })
})
