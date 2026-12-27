// RF-30 (auditoría 2026-12-26, U-034): el consultor no muestra renglones vacíos de stock, de oferta ni de grupo.
import { describe, expect, it } from 'vitest'
import { renglonesFicha } from './consultorFichaApi'

describe('renglonesFicha', () => {
  it('sin stock controlado, oferta ni grupo, esos renglones no van', () => {
    expect(renglonesFicha({ stock: null, oferta: null, grupo: null })).toEqual([])
  })
  it('con datos van los tres, en orden', () => {
    expect(renglonesFicha({ stock: '18', oferta: '2 × $5.800', grupo: 'Yerbas' })).toEqual([
      ['Stock', 'Quedan 18'],
      ['Oferta vigente', '2 × $5.800'],
      ['Grupo de precio', 'Yerbas'],
    ])
  })
})
