// 0161 punto 15 (U-035): sin «· con productos» y «Borrar» solo donde se puede.
import { describe, expect, it } from 'vitest'
import { detalleRubro, sePuedeBorrarRubro } from './rubrosVista'

describe('detalleRubro', () => {
  it('con productos dice solo las categorías', () => {
    expect(detalleRubro(24, { noBorrable: 'con_productos', productos: 90 })).toBe('24 categorías')
    expect(detalleRubro(1, undefined)).toBe('1 categoría')
  })
  it('por qué no se puede borrar, o que se puede (ADR 0086)', () => {
    expect(detalleRubro(2, { noBorrable: 'cuit', productos: 0 })).toBe('Lo usa un CUIT')
    expect(detalleRubro(2, { noBorrable: 'cuenta', productos: 0 })).toBe('Lo usa una cuenta de cobro')
    expect(detalleRubro(2, { noBorrable: null, productos: 0 })).toBe('Se puede borrar')
  })
})

describe('sePuedeBorrarRubro', () => {
  it('solo cuando el backend dice que no hay nada que lo impida', () => {
    expect(sePuedeBorrarRubro({ noBorrable: null, productos: 0 })).toBe(true)
    expect(sePuedeBorrarRubro({ noBorrable: 'con_productos', productos: 3 })).toBe(false)
    expect(sePuedeBorrarRubro({ noBorrable: 'cuit', productos: 0 })).toBe(false)
    expect(sePuedeBorrarRubro(undefined)).toBe(false)
  })
})
