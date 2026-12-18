// RF-16: selección de ofertas para el lote de carteles.
import { describe, expect, it } from 'vitest'
import { alternar, conservar, enOrdenDeLista, textoElegidas, TOPE_ELEGIDAS } from './ofertasSeleccion'

describe('ofertasSeleccion (RF-16)', () => {
  it('alterna: agrega y saca', () => {
    expect(alternar([], 3)).toEqual([3])
    expect(alternar([3, 5], 3)).toEqual([5])
  })
  it('no pasa del tope del lote', () => {
    expect(TOPE_ELEGIDAS).toBe(20)
    const llena = Array.from({ length: 20 }, (_, i) => i + 1)
    const igual = alternar(llena, 99)
    expect(igual).toEqual(llena)
    expect(igual).toHaveLength(20)
    expect(alternar(llena, 1)).toEqual(llena.slice(1))
    expect(alternar(llena.slice(1), 99)).toEqual([...llena.slice(1), 99])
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
