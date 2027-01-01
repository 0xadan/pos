// RF-16, RF-14, RF-57 @PC-5 T-NUE-158 (láminas P-Cartel-escalera-80mm, -un-escalon- y P-Lista-ofertas-escalera-80mm):
// el cartel de la escalera, su fila en la lista impresa y la galería («Escalera» es el único modelo).
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { Component } from 'svelte'
import Molde80Vertical from './moldes/Molde80Vertical.svelte'
import MoldeLista from './moldes/MoldeLista.svelte'
import PanelCartel from './PanelCartel.svelte'
import { galeria, mediosDisponibles, medioInicial, modeloInicial, moldeDe, nombreModelo } from '../../lib/cartelesModelos'
import type { ClienteCarteles, Partes } from '../../lib/cartelesApi'
import type { ModeloCartelConSvg } from '../../lib/modelosCartelApi'
import { ESCALONES, PARTES_ESCALERA } from '../../lib/fixtures/cartelEscalera'

// eslint-disable-next-line @typescript-eslint/no-explicit-any
function svg(c: Component<any>, props: Record<string, unknown>): string {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  return render(c as any, { props }).body
}
const textos = (s: string): string[] => [...s.matchAll(/<text[^>]*>([^<]*)<\/text>/g)].map((m) => m[1].trim())
/** Todo junto y sin espacios: el precio puede ir partido en varios textos. */
const junto = (s: string): string => textos(s).join('').replace(/\s/g, '')

const UNO: Partes = { ...PARTES_ESCALERA, escalones: [ESCALONES[0]] }
const cartel = (p: Partes): string => svg(Molde80Vertical, { partes: p, modelo: 'escalera' })

describe('galería de una escalera', () => {
  it('solo Mostrador y solo el modelo «Escalera», aunque haya uno predeterminado o subido', () => {
    expect(mediosDisponibles(PARTES_ESCALERA)).toEqual(['mostrador'])
    expect(medioInicial(PARTES_ESCALERA)).toBe('mostrador')
    expect(nombreModelo('escalera', 'ESCALERA')).toBe('Escalera')
    expect(galeria(PARTES_ESCALERA, 'mostrador')).toEqual([{ id: 'escalera', nombre: 'Escalera' }])
    expect(moldeDe('mostrador', 'escalera')).toBe('vertical80')
    expect(modeloInicial({ ...PARTES_ESCALERA, modelo_predeterminado: 'subido:3' }, 'mostrador', null, [3])).toBe('escalera')
  })

  it('el panel no ofrece un modelo subido y dibuja el cartel', () => {
    const subido: ModeloCartelConSvg = { id: 3, nombre: 'Mi estrella', alto_px: 800, activo: true, marcas: ['precio'], tiene_codigo_barras: false, svg: '<svg/>' }
    const h = render(PanelCartel, { props: { api: {} as ClienteCarteles, ids: [7], vistaId: 7, cargaInicial: [PARTES_ESCALERA], subidos: [subido] } }).body
    expect(h).toContain('Escalera')
    expect(h).not.toContain('Mi estrella')
    expect(h).toContain('2 o más')
  })
})

describe('cartel de 80 mm', () => {
  it('tres escalones: «OFERTA», nombre en mayúsculas, un renglón por escalón, el precio normal y hasta cuándo', () => {
    const h = cartel(PARTES_ESCALERA)
    const t = textos(h)
    expect(t).toContain('OFERTA')
    expect(t.join(' ')).toContain('LECHE LA SERENÍSIMA 1 L')
    expect(t).toContain('Llevando 1: $1.850')
    expect(t).toContain('Hasta el 05/01/2027')
    const todo = junto(h)
    for (const s of ['2omás', '$1.750', '3omás', '$1.650', '6omás', '$1.490']) expect(todo).toContain(s)
    expect(t.filter((x) => x === 'c/u')).toHaveLength(3)
    expect(todo.indexOf('2omás')).toBeLessThan(todo.indexOf('3omás'))
    expect(todo.indexOf('3omás')).toBeLessThan(todo.indexOf('6omás'))
    expect(h).not.toMatch(/NaN|undefined|null|Antes|Ahorr/)
  })

  it('un escalón: «LLEVANDO 2 O MÁS», precio gigante y «c/u»', () => {
    const t = textos(cartel(UNO))
    expect(t).toContain('LLEVANDO 2 O MÁS')
    expect(t.filter((x) => x === 'c/u')).toHaveLength(1)
    expect(junto(cartel(UNO))).toContain('1.750')
    expect(t).toContain('Llevando 1: $1.850')
    expect(t).not.toContain('2 o más')
  })

  it('con días: «Martes y jueves» y «hasta el 05/01/2027»', () => {
    const t = textos(cartel({ ...PARTES_ESCALERA, vigencia: { ...PARTES_ESCALERA.vigencia, dias_semana: [2, 4] } }))
    expect(t).toContain('Martes y jueves')
    expect(t).toContain('hasta el 05/01/2027')
  })
})

describe('lista de ofertas impresa', () => {
  it('«Imprimir las vigentes» incluye la escalera: nombre, «Llevando 1» y un renglón por escalón, sin tachado', () => {
    const h = svg(MoldeLista, { lista: [PARTES_ESCALERA] })
    const t = textos(h)
    expect(t.join(' ')).toContain('Leche La Serenísima 1 L')
    expect(t).toContain('Llevando 1: $1.850')
    const todo = junto(h)
    for (const s of ['2omás', '$1.750', '3omás', '$1.650', '6omás', '$1.490']) expect(todo).toContain(s)
    expect(h).not.toMatch(/NaN|undefined|null|antes/)
  })
})
