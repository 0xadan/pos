// Letra base de la interfaz (RNF-10: la caja sigue cómoda para tocar).
import { describe, expect, it, vi } from 'vitest'
import { aplicarZona, basePx, olvidarTamanoGuardado } from './densidad'

describe('densidad', () => {
  it('sin almacenamiento no falla', () => {
    const roto = { removeItem: vi.fn(() => void JSON.parse('{')) }
    expect(() => olvidarTamanoGuardado(roto)).not.toThrow()
    expect(() => olvidarTamanoGuardado()).not.toThrow()
  })

  it('la letra base mira ancho y alto: el dibujo de 1366 × 768 siempre entra', () => {
    expect(basePx(1366, 768, 18)).toBe(16)
    expect(basePx(1280, 720, 18)).toBeCloseTo(14.99, 1)
    // 1600 × 900 ya no salta a 20 px (quedaba más chico que el dibujo): manda el ancho, 18,74 px, y el tope lo baja a 18.
    expect(basePx(1600, 900, 20)).toBeCloseTo(18.74, 1)
    expect(basePx(1600, 900, 18)).toBe(18)
    expect(basePx(1920, 1080, 18)).toBe(18)
    expect(basePx(1920, 1080, 15)).toBe(15)
    expect(basePx(1024, 600, 18)).toBe(14)
  })

  it('refleja la zona en la raíz', () => {
    const raiz = { dataset: {} as Record<string, string> } as unknown as HTMLElement
    aplicarZona('gestion', raiz)
    expect(raiz.dataset.zona).toBe('gestion')
  })
})
