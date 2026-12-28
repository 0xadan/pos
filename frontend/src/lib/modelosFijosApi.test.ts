// RF-15, RF-16 (propuesta 0068, ADR 0082): el modelo que se usa siempre y a qué productos le sirve cada etiqueta.
import { describe, expect, it } from 'vitest'
import type { Partes } from './cartelesApi'
import { seleccionInicial } from './cartelesModal'
import { modeloInicial } from './cartelesModelos'
import { sirvePara } from './modelosEtiquetaApi'
import { lugaresDe, partesDeMuestra } from './modelosFijosApi'

const con = (siempre: string | null): Partes => ({
  ...partesDeMuestra('precio_gigante'),
  modelos: { vertical: ['precio_gigante', 'semana', 'estrella'], horizontal: ['precio_gigante'], tira: ['cinta'], a4: ['precio'] },
  modelo_predeterminado: siempre,
})

describe('modeloInicial con el que se usa siempre', () => {
  it('uno del sistema: donde sirve; en los otros lugares, el primero', () => {
    expect(modeloInicial(con('estrella'), 'mostrador', null)).toBe('estrella')
    expect(modeloInicial(con('estrella'), 'gondola', null)).toBe('precio_gigante')
  })
  it('uno subido: en la Epson si todavía está; en la Vidriera no', () => {
    expect(modeloInicial(con('subido:3'), 'mostrador', null, [3])).toBe('subido:3')
    expect(modeloInicial(con('subido:3'), 'mostrador', null, [4])).toBe('precio_gigante')
    expect(modeloInicial(con('subido:3'), 'vidriera', null, [3])).toBe('precio')
    expect(seleccionInicial(con('subido:3'), null, [3]).modelo).toBe('subido:3')
  })
  it('manda sobre el último usado; sin uno de siempre queda el último usado', () => {
    const almacen = { getItem: () => 'semana', setItem: () => undefined }
    expect(modeloInicial(con('estrella'), 'mostrador', almacen)).toBe('estrella')
    expect(modeloInicial(con(null), 'mostrador', almacen)).toBe('semana')
  })
})

describe('sirvePara', () => {
  it('un pesable pide modelo con precio por kilo; la clásica sirve para todo y «Fiambre» solo para pesables', () => {
    const clasica = { clasica: true, para_pesables: true }
    const comun = { clasica: false, para_pesables: false }
    const fiambre = { clasica: false, para_pesables: true, fabrica: 'fiambre' }
    expect([sirvePara(clasica, true), sirvePara(clasica, false)]).toEqual([true, true])
    expect([sirvePara(comun, true), sirvePara(comun, false)]).toEqual([false, true])
    expect([sirvePara(fiambre, true), sirvePara(fiambre, false)]).toEqual([true, false])
  })
})

it('cada modelo del sistema tiene al menos un lugar', () => {
  for (const c of ['precio_gigante', 'semana', 'estante', 'verduleria', 'dos_por_uno', 'combo', 'precio', 'condicion', 'cinta']) expect(lugaresDe(c).length, c).toBeGreaterThan(0)
})

it('RF-16 «Estante» va en el Estante y se muestra con un producto de almacén', () => {
  expect(lugaresDe('estante')).toEqual(['estante'])
  expect(partesDeMuestra('estante').productos[0].pesable).toBe(false)
})
