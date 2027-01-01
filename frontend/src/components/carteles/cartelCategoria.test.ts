// RF-16, RF-14 @PC-5 T-NUE-159 (láminas P-Cartel-categoria-80mm, -nombre-largo-80mm, -A4 y P-Lista-ofertas-categoria-80mm):
// el cartel de la oferta por categoría dice el porcentaje y «en productos participantes», nunca un precio.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { Component } from 'svelte'
import Molde80Vertical from './moldes/Molde80Vertical.svelte'
import MoldeA4 from './moldes/MoldeA4.svelte'
import MoldeLista from './moldes/MoldeLista.svelte'
import { admiteSubidos, galeria, mediosDisponibles, modeloInicial, moldeDe } from '../../lib/cartelesModelos'
import type { Partes } from '../../lib/cartelesApi'
import { PARTES_CATEGORIA } from '../../lib/fixtures/cartelCategoria'

// eslint-disable-next-line @typescript-eslint/no-explicit-any
function svg(c: Component<any>, props: Record<string, unknown>): string {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  return render(c as any, { props }).body
}
const textos = (s: string): string[] => [...s.matchAll(/<text[^>]*>([^<]*)<\/text>/g)].map((m) => m[1].trim())
/** Todo junto y sin espacios: el porcentaje puede ir partido en varios textos. */
const junto = (s: string): string => textos(s).join('').replace(/\s/g, '')

const cartel80 = (p: Partes): string => svg(Molde80Vertical, { partes: p, modelo: 'categoria' })
const cartelA4 = (p: Partes): string => svg(MoldeA4, { partes: p, modelo: 'categoria', orientacion: 'vertical', porHoja: 1 })
const SIN_PRECIOS = /\$|NaN|undefined|null|Antes|Ahorr/

describe('galería de una oferta por categoría', () => {
  it('Mostrador y Vidriera, con un solo modelo y sin carteles subidos', () => {
    expect(mediosDisponibles(PARTES_CATEGORIA)).toEqual(['mostrador', 'vidriera'])
    expect(admiteSubidos(PARTES_CATEGORIA)).toBe(false)
    for (const medio of ['mostrador', 'vidriera'] as const) {
      const g = galeria(PARTES_CATEGORIA, medio)
      expect(g.map((x) => x.id)).toEqual(['categoria'])
      expect(g[0].nombre).not.toBe('categoria')
      expect(modeloInicial({ ...PARTES_CATEGORIA, modelo_predeterminado: 'subido:3' }, medio, null, [3])).toBe('categoria')
    }
    expect(moldeDe('mostrador', 'categoria')).toBe('vertical80')
    expect(moldeDe('vidriera', 'categoria')).toBe('a4')
  })
})

describe.each([
  ['80 mm', cartel80],
  ['A4', cartelA4],
])('cartel %s', (_n, cartel) => {
  it('«OFERTA / LÁCTEOS / 10 % / MENOS / en productos participantes», con los días y hasta cuándo', () => {
    const h = cartel(PARTES_CATEGORIA)
    const t = textos(h)
    for (const s of ['OFERTA', 'LÁCTEOS', 'MENOS', 'en productos participantes', 'Martes y jueves', 'hasta el 31/01/2027']) expect(t).toContain(s)
    expect(junto(h)).toContain('10%')
    expect(h).not.toMatch(SIN_PRECIOS)
  })

  it('todos los días: «Hasta el 31/01/2027» en un renglón', () => {
    const t = textos(cartel({ ...PARTES_CATEGORIA, vigencia: { ...PARTES_CATEGORIA.vigencia, dias_semana: [] } }))
    expect(t).toContain('Hasta el 31/01/2027')
    expect(t).not.toContain('Martes y jueves')
  })
})

describe('nombre de categoría largo', () => {
  it('en 80 mm va en dos renglones: «YERBAS E» / «INFUSIONES»', () => {
    const p = { ...PARTES_CATEGORIA, titulo: 'Yerbas e infusiones 10 % menos', categoria: { id: 9, nombre: 'Yerbas e infusiones' } } as Partes
    const t = textos(cartel80(p))
    expect(t).toContain('YERBAS E')
    expect(t).toContain('INFUSIONES')
  })
})

describe('lista de ofertas impresa', () => {
  it('«Lácteos», «en productos participantes» y «10 %» con «menos», sin precios', () => {
    const h = svg(MoldeLista, { lista: [PARTES_CATEGORIA] })
    const t = textos(h)
    expect(t.join(' ')).toContain('Lácteos')
    expect(t).toContain('en productos participantes')
    expect(t).toContain('menos')
    expect(junto(h)).toContain('10%')
    // `\bantes\b`: «participantes» está en el texto de la lámina.
    expect(h).not.toMatch(/\$|NaN|undefined|null|\bantes\b/i)
  })
})
