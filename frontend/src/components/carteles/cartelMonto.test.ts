// RF-16, RF-14 @PC-5 T-NUE-160, tanda 4 (láminas P-Cartel-monto-80mm, -A4, -A4-de-a-2 y P-Lista-ofertas-monto-80mm):
// «5 % MENOS llevando $30.000 o más, en productos participantes», sin precios.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { Component } from 'svelte'
import Molde80Vertical from './moldes/Molde80Vertical.svelte'
import MoldeA4 from './moldes/MoldeA4.svelte'
import MoldeLista from './moldes/MoldeLista.svelte'
import { admiteSubidos, galeria, mediosDisponibles, modeloInicial, moldeDe, orientacionEfectiva } from '../../lib/cartelesModelos'
import type { Partes } from '../../lib/cartelesApi'
import { PARTES_MONTO } from '../../lib/fixtures/ofertaMonto'

// eslint-disable-next-line @typescript-eslint/no-explicit-any
function svg(c: Component<any>, props: Record<string, unknown>): string {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  return render(c as any, { props }).body
}
const textos = (s: string): string[] => [...s.matchAll(/<text[^>]*>([^<]*)<\/text>/g)].map((m) => m[1].trim())
const junto = (s: string): string => textos(s).join('').replace(/\s/g, '')
/** Todo el texto en una línea: «llevando $30.000 o más» puede ir en dos renglones. */
const corrido = (s: string): string => textos(s).join(' ').replace(/\s+/g, ' ')

const cartel80 = (p: Partes): string => svg(Molde80Vertical, { partes: p, modelo: 'monto' })
const cartelA4 = (p: Partes): string => svg(MoldeA4, { partes: p, modelo: 'monto', orientacion: 'vertical', porHoja: 1 })

describe('galería de un descuento por monto', () => {
  it('Mostrador y Vidriera, con un solo modelo y sin carteles subidos', () => {
    expect(mediosDisponibles(PARTES_MONTO)).toEqual(['mostrador', 'vidriera'])
    expect(admiteSubidos(PARTES_MONTO)).toBe(false)
    for (const medio of ['mostrador', 'vidriera'] as const) {
      const g = galeria(PARTES_MONTO, medio)
      expect(g.map((x) => x.id)).toEqual(['monto'])
      expect(g[0].nombre).not.toBe('monto')
      expect(modeloInicial({ ...PARTES_MONTO, modelo_predeterminado: 'subido:3' }, medio, null, [3])).toBe('monto')
    }
    expect(moldeDe('mostrador', 'monto')).toBe('vertical80')
    expect(moldeDe('vidriera', 'monto')).toBe('a4')
    expect(orientacionEfectiva('horizontal', 'monto', 1)).toBe('vertical')
  })
})

describe.each([
  ['80 mm', cartel80],
  ['A4', cartelA4],
])('cartel %s', (_n, cartel) => {
  it('«OFERTA / 5 % / MENOS / llevando $30.000 o más / en productos participantes / Hasta el 10/01/2027»', () => {
    const h = cartel(PARTES_MONTO)
    const t = textos(h)
    for (const s of ['OFERTA', 'MENOS', 'Hasta el 10/01/2027']) expect(t).toContain(s)
    expect(junto(h)).toContain('5%')
    expect(corrido(h)).toContain('llevando $30.000 o más')
    expect(corrido(h)).toContain('en productos participantes')
    // El único importe es el de desde cuánto vale; no va el título de nombre arriba.
    expect(h.match(/\$/g)).toHaveLength(1)
    expect(corrido(h)).not.toMatch(/NaN|undefined|null|Antes|Ahorr|5 % LLEVANDO/)
  })

  it('con días: «Martes y jueves» y debajo «hasta el 10/01/2027»', () => {
    const t = textos(cartel({ ...PARTES_MONTO, vigencia: { ...PARTES_MONTO.vigencia, dias_semana: [2, 4] } }))
    expect(t).toContain('Martes y jueves')
    expect(t).toContain('hasta el 10/01/2027')
  })
})

describe('A4 de a 2', () => {
  it('el mismo cartel dos veces', () => {
    const t = textos(svg(MoldeA4, { partes: PARTES_MONTO, modelo: 'monto', orientacion: 'vertical', porHoja: 2 }))
    expect(t.filter((x) => x === 'MENOS')).toHaveLength(2)
    expect(t.filter((x) => x === 'Hasta el 10/01/2027')).toHaveLength(2)
  })
})

describe('lista de ofertas impresa', () => {
  it('«Llevando $30.000 o más», «en productos participantes» y «5 %» con «menos»', () => {
    const h = svg(MoldeLista, { lista: [PARTES_MONTO] })
    expect(corrido(h)).toContain('Llevando $30.000 o más')
    expect(corrido(h)).toContain('en productos participantes')
    expect(textos(h)).toContain('menos')
    expect(junto(h)).toContain('5%')
    expect(h).not.toMatch(/NaN|undefined|null|\bantes\b/i)
  })
})
