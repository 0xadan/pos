// RF-64, CP-42.
// Barras del Informe de ventas (T-DIS-04 carril C; relevamiento §13.5): el ancho sale de una escala fija de
// clases (sin style=, por la CSP). Paso de 0 a 20 (de a 5 %) con aritmética entera, redondeo a la mitad hacia arriba.
import { describe, expect, it } from 'vitest'
import { PASOS_BARRA, pasoBarra } from './barras'

describe('barras: pasoBarra', () => {
  const casos: Array<[string, number, number, number]> = [
    ['lienzo: Efectivo $142.300 de $240.400 (59 %) → 12 (60 %)', 14_230_000, 24_040_000, 12],
    ['lienzo: Fiado $12.000 de $240.400 (5 %) → 1', 1_200_000, 24_040_000, 1],
    ['todo → 20', 500, 500, 20],
    ['cero → 0', 0, 500, 0],
    ['total cero → 0', 0, 0, 0],
    ['negativo → 0', -1_500, 10_000, 0],
    ['mitad exacta de un paso (2,5 %) → 1', 25, 1_000, 1],
    ['apenas menos de la mitad → 0', 24, 1_000, 0],
    ['más que el total (no debería pasar) → 20', 2_000, 1_000, 20],
  ]
  for (const [nombre, monto, total, paso] of casos) it(nombre, () => expect(pasoBarra(monto, total)).toBe(paso))
  it('importes grandes siguen enteros', () => expect(pasoBarra(9_999_999_999, 10_000_000_000)).toBe(20))
  it('20 pasos', () => expect(PASOS_BARRA).toBe(20))
})
