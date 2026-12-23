// RF-92: lo que se ve en «Otros» de la franja de impuestos y lo que se guarda tienen que ser lo mismo (auditoría
// 2026-12-20): un «Otros» que no se entiende o que todavía no se aplicó frena el guardado, y los demás controles
// de la franja siguen respondiendo.
import { describe, expect, it } from 'vitest'
import { bloqueoDeOtros, impuestosAAplicar, type ImpuestosBoleta } from './impuestosBoleta'

const SUMAR: ImpuestosBoleta = { modo: 'SUMAR', ivaPb: 2100, otros: '3', recordar: false }

describe('bloqueoDeOtros', () => {
  it('sin nada tipeado o en «Ya es el precio final» no frena', () => {
    expect(bloqueoDeOtros(SUMAR, null)).toBeNull()
    expect(bloqueoDeOtros(SUMAR, '3')).toBeNull()
    expect(bloqueoDeOtros({ ...SUMAR, modo: 'FINAL' }, '150')).toBeNull()
  })

  it('«Otros» de 150 % frena el guardado (antes se guardaba con el valor anterior)', () => {
    expect(bloqueoDeOtros(SUMAR, '150')).toBe('Revisá «Otros»: va de 0 a 100 %.')
    expect(bloqueoDeOtros(SUMAR, 'abc')).toBe('Revisá «Otros»: va de 0 a 100 %.')
  })

  it('un «Otros» válido que todavía no llegó a la compra también frena', () => {
    expect(bloqueoDeOtros(SUMAR, '5')).toBe('Esperá un momento: se están calculando los impuestos.')
  })
})

describe('impuestosAAplicar', () => {
  it('aplica lo tipeado cuando se entiende', () => {
    expect(impuestosAAplicar(SUMAR, '5', {})).toEqual({ impuestos: { ...SUMAR, otros: '5' }, quedaTipeado: false })
  })

  it('con «Otros» sin entender, el IVA igual cambia y conserva el último «Otros» bueno', () => {
    expect(impuestosAAplicar(SUMAR, '150', { ivaPb: 1050 })).toEqual({ impuestos: { ...SUMAR, ivaPb: 1050, otros: '3' }, quedaTipeado: true })
  })

  it('pasar a «Ya es el precio final» descarta lo que no se entendía: se puede volver a «Falta sumar»', () => {
    const final = impuestosAAplicar(SUMAR, '150', { modo: 'FINAL' })
    expect(final).toEqual({ impuestos: { ...SUMAR, modo: 'FINAL', otros: '3' }, quedaTipeado: false })
    expect(impuestosAAplicar(final.impuestos, null, { modo: 'SUMAR' })).toEqual({ impuestos: SUMAR, quedaTipeado: false })
  })

  it('si lo aplicado tampoco se entiende, vuelve a 0', () => {
    expect(impuestosAAplicar({ ...SUMAR, otros: '999' }, 'x', { modo: 'FINAL' }).impuestos.otros).toBe('0')
  })
})
