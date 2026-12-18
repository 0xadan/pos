// RF-16 (plan T-PC5-03, decisión 2): el recorte de una hoja A4 de a 2 o a 4 a un solo cartel.
import { describe, expect, it } from 'vitest'
import { recortarArribaIzquierda } from './cartelesImprimir'

describe('recortarArribaIzquierda', () => {
  it('se queda con la esquina de arriba a la izquierda, fila por fila', () => {
    // 4 × 3: filas 0123 / 4567 / 89ab → recorte 2 × 2 = 0 1 / 4 5
    const p = Uint8Array.from([0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11])
    expect([...recortarArribaIzquierda(p, 4, 3, 2, 2)]).toEqual([0, 1, 4, 5])
  })
  it('la mitad de arriba de una hoja es un recorte a todo el ancho', () => {
    const p = Uint8Array.from([1, 2, 3, 4, 5, 6])
    expect([...recortarArribaIzquierda(p, 2, 3, 2, 1)]).toEqual([1, 2])
  })
  it('un recorte más grande que la imagen falla', () => {
    expect(() => recortarArribaIzquierda(new Uint8Array(4), 2, 2, 3, 1)).toThrow()
  })
})
