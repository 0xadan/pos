// Tamaño de la interfaz por equipo (decisión del Dueño, 2026-12-20; RNF-10: la caja sigue cómoda para tocar).
import { describe, expect, it } from 'vitest'
import { aplicarDensidad, aplicarZona, basePx, CLAVE_DENSIDAD, densidadDe, leerDensidad } from './densidad'

function almacenFalso(inicial: Record<string, string> = {}) {
  const datos = new Map(Object.entries(inicial))
  return { getItem: (k: string) => datos.get(k) ?? null, setItem: (k: string, v: string) => void datos.set(k, v), datos }
}

describe('densidad', () => {
  it('sin nada guardado o con un valor raro usa Compacto', () => {
    expect(densidadDe(null)).toBe('compacto')
    expect(densidadDe('enorme')).toBe('compacto')
    expect(densidadDe('normal')).toBe('normal')
    expect(densidadDe('grande')).toBe('grande')
  })

  it('guarda y lee la elección del equipo', () => {
    const a = almacenFalso()
    expect(leerDensidad(a)).toBe('compacto')
    a.datos.set(CLAVE_DENSIDAD, 'grande')
    expect(leerDensidad(a)).toBe('grande')
  })

  it('sin almacenamiento no falla', () => {
    expect(leerDensidad(null)).toBe('compacto')
  })

  it('la letra base mira ancho y alto: el dibujo de 1366 × 768 siempre entra', () => {
    expect(basePx(1366, 768, 18)).toBe(16)
    expect(basePx(1280, 720, 18)).toBeCloseTo(14.99, 1)
    // 1600 × 900 ya no salta a 20 px (quedaba más chico que el dibujo): manda el ancho, 18,74 px, y el tope lo baja a 18.
    expect(basePx(1600, 900, 20)).toBeCloseTo(18.74, 1)
    expect(basePx(1600, 900, 18)).toBe(18)
    expect(basePx(1920, 1080, 18)).toBe(18)
    expect(basePx(1920, 1080, 16)).toBe(16)
    expect(basePx(1024, 600, 18)).toBe(14)
  })

  it('refleja densidad y zona en la raíz', () => {
    const raiz = { dataset: {} as Record<string, string> } as unknown as HTMLElement
    aplicarDensidad('normal', raiz)
    aplicarZona('gestion', raiz)
    expect(raiz.dataset.densidad).toBe('normal')
    expect(raiz.dataset.zona).toBe('gestion')
  })
})
