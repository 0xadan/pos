// T-PC3-06 (revisión ronda 1, hallazgo caja 2): respuestas viejas descartadas.
import { describe, expect, it } from 'vitest'
import { crearVigencia } from './vigencia'

describe('vigencia', () => {
  it('solo el último pedido es vigente', () => {
    const v = crearVigencia()
    const a = v.nueva()
    expect(v.esVigente(a)).toBe(true)
    const b = v.nueva()
    expect(v.esVigente(a)).toBe(false)
    expect(v.esVigente(b)).toBe(true)
  })
  it('invalidar descarta lo que está en vuelo', () => {
    const v = crearVigencia()
    const a = v.nueva()
    v.invalidar()
    expect(v.esVigente(a)).toBe(false)
  })
})
