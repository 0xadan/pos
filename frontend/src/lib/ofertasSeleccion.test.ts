// RF-16: selección de ofertas para el lote de carteles.
import { describe, expect, it } from 'vitest'
import { alternar, conservar, enOrdenDeLista, textoElegidas, TOPE_ELEGIDAS } from './ofertasSeleccion'

describe('ofertasSeleccion (RF-16)', () => {
  it('alterna: agrega y saca', () => {
    expect(alternar([], 3)).toEqual([3])
    expect(alternar([3, 5], 3)).toEqual([5])
  })
  it('no pasa del tope del lote', () => {
    const llena = Array.from({ length: TOPE_ELEGIDAS }, (_, i) => i + 1)
    expect(alternar(llena, 99)).toEqual(llena)
    expect(alternar(llena, 1)).toHaveLength(TOPE_ELEGIDAS - 1)
  })
  it('conserva solo las que siguen en la lista', () => {
    expect(conservar([1, 2, 3], [2, 3, 4])).toEqual([2, 3])
  })
  it('textos', () => {
    expect(textoElegidas(1)).toBe('1 elegida')
    expect(textoElegidas(3)).toBe('3 elegidas')
  })
  it('ordena como la lista', () => {
    expect(enOrdenDeLista([5, 2], [2, 9, 5])).toEqual([2, 5])
  })
})
