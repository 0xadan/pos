// RF-57 HU-22 @PC-5 T-PC5-02: el texto que no entra en la pieza termina en «…».
import { describe, expect, it } from 'vitest'
import { cortarConPuntos } from './ajuste'

// Medidor falso: cada carácter mide `tam` px (determinista, sin canvas).
const medir = (t: string, tam: number) => t.length * tam

describe('cortarConPuntos (HU-22)', () => {
  it('recorta hasta que entre con los puntos', () => {
    const r = cortarConPuntos('Supercalifragilisticoespialidoso', 300, 40, medir)
    expect(r.endsWith('…')).toBe(true)
    expect(medir(r, 40)).toBeLessThanOrEqual(300)
  })
})
