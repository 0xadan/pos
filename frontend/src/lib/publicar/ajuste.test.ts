// RF-57 HU-22 @PC-5 T-PC5-02: achicar la letra para que el texto entre en 2 líneas (decisión 7).
//
// Contrato (lib/publicar/ajuste.ts):
//   export type Medir = (texto: string, tam: number) => number          // ancho en px
//   export function ajustarTexto(texto: string, anchoMax: number, tamMax: number, tamMin: number, medir: Medir):
//     { tam: number; lineas: string[] }
// Corte por palabras; la letra baja desde tamMax hasta tamMin; al mínimo, si no entra en 2 líneas, la
// segunda termina en «…». Nunca más de 2 líneas y tam siempre dentro de [tamMin, tamMax].
import { describe, expect, it } from 'vitest'
import { ajustarTexto } from './ajuste'

// Medidor falso: cada carácter mide `tam` px (determinista, sin canvas).
const medir = (t: string, tam: number) => t.length * tam

describe('ajustarTexto (HU-22)', () => {
  it('entra en una línea: tamaño máximo y una sola línea', () => {
    expect(ajustarTexto('Hamburguesa', 1100, 100, 40, medir)).toEqual({ tam: 100, lineas: ['Hamburguesa'] })
  })

  it('no entra en una pero sí en dos al tamaño máximo: parte por palabras', () => {
    expect(ajustarTexto('Yogur Tregar', 600, 100, 40, medir)).toEqual({ tam: 100, lineas: ['Yogur', 'Tregar'] })
  })

  it('hay que achicar la letra: entra en 2 líneas, ninguna pasa el ancho y no se pierde texto', () => {
    const texto = 'Tregar Yogur Bebible 900ml'
    const r = ajustarTexto(texto, 1000, 100, 40, medir)
    expect(r.tam).toBeLessThan(100)
    expect(r.tam).toBeGreaterThanOrEqual(40)
    expect(r.lineas.length).toBeLessThanOrEqual(2)
    for (const l of r.lineas) expect(medir(l, r.tam)).toBeLessThanOrEqual(1000)
    expect(r.lineas.join(' ')).toBe(texto)
  })

  it('al tamaño mínimo y sin lugar: 2 líneas, la última corta con «…» y cabe', () => {
    const r = ajustarTexto('uno dos tres cuatro cinco seis siete ocho nueve', 400, 100, 40, medir)
    expect(r.tam).toBe(40)
    expect(r.lineas).toHaveLength(2)
    expect(r.lineas[1].endsWith('…')).toBe(true)
    for (const l of r.lineas) expect(medir(l, r.tam)).toBeLessThanOrEqual(400)
  })

  it('una palabra más ancha que la línea al mínimo se corta con «…»', () => {
    const r = ajustarTexto('Supercalifragilisticoespialidoso', 300, 100, 40, medir)
    expect(r.tam).toBe(40)
    expect(r.lineas.length).toBeLessThanOrEqual(2)
    expect(r.lineas.at(-1)!.endsWith('…')).toBe(true)
    for (const l of r.lineas) expect(medir(l, r.tam)).toBeLessThanOrEqual(300)
  })
})
