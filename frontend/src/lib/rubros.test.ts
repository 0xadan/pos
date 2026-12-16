// T-DIS-07 tanda 1, D2, GUIA-ALMACEN §1 «Rubros». ADR 0076.
// Contrato esperado en frontend/src/lib/rubros.ts:
//   claveRubro(nombre: string): ClaveRubro   // sin acentos, mayúsculas ni espacios; desconocido → 'neutro'
//   clasesRubro(nombre: string): { tinte: string; borde: string; punto: string; icono: string }
//   Las clases son literales completos (CSP/Tailwind: nada de style= ni interpolaciones).
import { describe, expect, it } from 'vitest'
import { clasesRubro, claveRubro } from './rubros'

const SIETE = [
  ['Fiambrería', 'fiambreria'],
  ['Panadería', 'panaderia'],
  ['Verdulería', 'verduleria'],
  ['Almacén', 'almacen'],
  ['Bebidas', 'bebidas'],
  ['Lácteos', 'lacteos'],
  ['Perfumería', 'perfumeria'],
] as const

describe('claveRubro (T-DIS-07 D2)', () => {
  it.each(SIETE)('%s → %s', (nombre, clave) => {
    expect(claveRubro(nombre)).toBe(clave)
  })

  it('ignora acentos, mayúsculas y espacios de los bordes', () => {
    expect(claveRubro('FIAMBRERIA')).toBe('fiambreria')
    expect(claveRubro('  lácteos ')).toBe('lacteos')
    expect(claveRubro('ALMACÉN')).toBe('almacen')
    expect(claveRubro('perfumeria')).toBe('perfumeria')
  })

  it('un rubro sin color propio (o vacío) es neutro', () => {
    expect(claveRubro('Rotisería')).toBe('neutro')
    expect(claveRubro('Bebidas y Copetín')).toBe('neutro')
    expect(claveRubro('')).toBe('neutro')
  })
})

describe('clasesRubro (T-DIS-07 D2, CSP: clases literales)', () => {
  it('Fiambrería: tinte, borde, punto e ícono con su token', () => {
    expect(clasesRubro('Fiambrería')).toEqual({
      tinte: 'bg-rubro-fiambreria-tinte',
      borde: 'border-rubro-fiambreria/40',
      punto: 'bg-rubro-fiambreria',
      icono: 'text-rubro-fiambreria',
    })
  })

  it.each(SIETE)('%s usa su propio token y ninguna clase queda a medias', (nombre, clave) => {
    const c = clasesRubro(nombre)
    expect(c.tinte).toBe(`bg-rubro-${clave}-tinte`)
    expect(c.borde).toBe(`border-rubro-${clave}/40`)
    expect(c.punto).toBe(`bg-rubro-${clave}`)
    expect(c.icono).toBe(`text-rubro-${clave}`)
    for (const v of Object.values(c)) expect(v).not.toMatch(/undefined|\$\{|\s/)
  })

  it('desconocido: superficie-2 y tinta-2 (guía §1)', () => {
    expect(clasesRubro('Rotisería')).toEqual({
      tinte: 'bg-superficie-2',
      borde: 'border-borde',
      punto: 'bg-tinta-2',
      icono: 'text-tinta-2',
    })
  })
})
