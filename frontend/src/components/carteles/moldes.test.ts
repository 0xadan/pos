// RF-16, CP-73 (ADR 0068, plan T-PC5-03): los moldes SVG de los carteles, copiados de los artboards del
// lienzo y llenados con `Partes` del backend. La pantalla no calcula plata: solo da forma a lo que llega.
// Se prueba el SVG que genera Svelte en el servidor (`render` de svelte/server).
import { existsSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { Component } from 'svelte'
import Molde80Vertical from './moldes/Molde80Vertical.svelte'
import Molde80Horizontal from './moldes/Molde80Horizontal.svelte'
import MoldeTira from './moldes/MoldeTira.svelte'
import MoldeA4 from './moldes/MoldeA4.svelte'
import MoldeFiambre from './moldes/MoldeFiambre.svelte'
import MoldeLista from './moldes/MoldeLista.svelte'
import { buscarLetra, LETRAS } from '../../lib/cartelesLetras'
import type { Partes } from '../../lib/cartelesApi'

// 3 × $2.500 sobre $1.000 con 500 g: antes $3.000, ahorro $500, 16 %, por kilo $1.666,67.
const PARTES: Partes = {
  oferta_id: 5,
  version: '0123456789abcdef',
  tipo: 'CANTIDAD',
  estado: 'ACTIVA',
  vigente_ahora: true,
  titulo: 'Coca-Cola 2,25 L',
  banda: 'LLEVANDO 3',
  comercio: 'Almacén Don José',
  productos: [
    { producto_id: 1, nombre: 'Coca-Cola 2,25 L', cantidad_milesimas: 1000, pesable: false, presentacion: 'Botella de 2,25 L', codigo_barras: '7790895000997', precio_normal_centavos: 100000, importe_centavos: 100000 },
  ],
  precio_centavos: 250000,
  antes_centavos: 300000,
  ahorro_centavos: 50000,
  porcentaje: 16,
  cada_una_centavos: 83333,
  condicion: null,
  descuento_centavos: null,
  descuento_pb: null,
  precio_unidad: { unidad: 'KG', por_unidad_centavos: 166667, por_100_centavos: 16667, llevando: null },
  vigencia: { desde: '2026-12-14T03:00:00Z', hasta: '2026-12-20T03:00:00Z', dias: 6, dias_semana: [], solo_hoy: false, texto: 'Del 14/12/2026 al 19/12/2026' },
  modelos: { vertical: [], horizontal: [], tira: [], a4: [] },
}
const SIN_NETO: Partes = { ...PARTES, precio_unidad: null }
const COMBO: Partes = {
  ...PARTES,
  tipo: 'COMBO',
  titulo: 'Combo sándwich',
  banda: 'COMBO',
  productos: [
    { producto_id: 1, nombre: 'Jamón cocido', cantidad_milesimas: 100, pesable: true, presentacion: null, codigo_barras: null, precio_normal_centavos: 1200000, importe_centavos: 120000 },
    { producto_id: 2, nombre: 'Queso de máquina', cantidad_milesimas: 100, pesable: true, presentacion: null, codigo_barras: null, precio_normal_centavos: 900000, importe_centavos: 90000 },
  ],
  precio_centavos: 180000,
  antes_centavos: 210000,
  ahorro_centavos: 30000,
  porcentaje: 14,
  cada_una_centavos: null,
  precio_unidad: null,
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
function svg(c: Component<any>, props: Record<string, unknown>): string {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  return render(c as any, { props }).body
}
const textos = (s: string): string => [...s.matchAll(/<text[^>]*>([^<]*)<\/text>/g)].map((m) => m[1]).join('|')

const M80 = ['precio_gigante', 'estrella', 'antes_ahora', 'cinta', 'semana']
const TODOS: { nombre: string; html: string; completo: boolean }[] = []
for (const m of M80) {
  TODOS.push({ nombre: `80 vertical ${m}`, html: svg(Molde80Vertical, { partes: PARTES, modelo: m }), completo: true })
  TODOS.push({ nombre: `80 horizontal ${m}`, html: svg(Molde80Horizontal, { partes: PARTES, modelo: m }), completo: true })
}
for (const m of ['estante', 'verduleria', 'dos_por_uno', 'combo', 'tira']) TODOS.push({ nombre: `tira ${m}`, html: svg(MoldeTira, { partes: PARTES, modelo: m }), completo: false })
for (const m of ['precio', 'porcentaje', 'dos_por_uno', 'segunda_al_50', 'pesable', 'solo_hoy', 'condicion']) {
  for (const o of ['vertical', 'horizontal']) TODOS.push({ nombre: `A4 ${m} ${o}`, html: svg(MoldeA4, { partes: PARTES, modelo: m, orientacion: o, porHoja: 1 }), completo: false })
}
for (const n of [2, 4]) TODOS.push({ nombre: `A4 por hoja ${n}`, html: svg(MoldeA4, { partes: PARTES, modelo: 'precio', orientacion: 'horizontal', porHoja: n }), completo: false })
for (const n of [1, 2, 4] as const) TODOS.push({ nombre: `fiambre por hoja ${n}`, html: svg(MoldeFiambre, { partes: COMBO, porHoja: n }), completo: false })
TODOS.push({ nombre: 'lista', html: svg(MoldeLista, { lista: [PARTES, COMBO] }), completo: false })

describe('moldes de carteles', () => {
  it('RF-16 trae el precio, el ahorro y el 16 % de Partes en cada tamaño', () => {
    const v = textos(svg(Molde80Vertical, { partes: PARTES, modelo: 'precio_gigante' }))
    expect(v).toContain('2.500')
    expect(v).toContain('Antes $3.000')
    const e = textos(svg(Molde80Vertical, { partes: PARTES, modelo: 'estrella' }))
    expect(e).toContain('2.500')
    expect(e).toContain('$500')
    const h = textos(svg(Molde80Horizontal, { partes: PARTES, modelo: 'estrella' }))
    expect(h).toContain('2.500')
    expect(h).toContain('$500')
    const s = textos(svg(Molde80Vertical, { partes: PARTES, modelo: 'semana' }))
    expect(s).toContain('AHORRÁS $500')
    const a = textos(svg(MoldeA4, { partes: PARTES, modelo: 'precio', orientacion: 'vertical', porHoja: 1 }))
    expect(a).toContain('2.500')
    expect(a).toContain('Ahorrás $500')
  })

  it('RF-16 (0134) la tira «Estante» dice OFERTA y sirve para cualquier rubro; «Verdulería» sigue igual', () => {
    const e = textos(svg(MoldeTira, { partes: { ...PARTES, tipo: 'PRECIO' }, modelo: 'estante' }))
    expect(e).toContain('OFERTA')
    expect(e).not.toContain('VERDULERÍA')
    for (const t of ['Coca-Cola 2,25 L', '2.500', 'Antes $3.000', 'AHORRÁS $500', 'Del 14/12/2026|al 19/12/2026', 'Precio por kilo $1.666,67']) expect(e).toContain(t)
    const v = textos(svg(MoldeTira, { partes: { ...PARTES, tipo: 'PRECIO' }, modelo: 'verduleria' }))
    expect(v).toContain('HOY EN|VERDULERÍA|SÁBADO 19/12')
  })

  it('RF-16 (0134) en «Estante» la vigencia se lee entera, sin apretar la letra ni salirse de la tira', () => {
    const casos: [string, string[]][] = [
      ['Válida el 24/12/2026', ['Válida el 24/12/2026']],
      ['Del 24/12/2026 al 30/12/2026, viernes y sábados', ['Del 24/12/2026', 'al 30/12/2026', 'viernes y sábados']],
      ['Del 24/12/2026 al 30/12/2026, lunes, martes, miércoles, jueves y viernes', ['Del 24/12/2026', 'al 30/12/2026', 'lunes, martes,', 'miércoles, jueves', 'y viernes']],
      ['Del 24/12/2026 al 30/12/2026, martes, miércoles, jueves, viernes, sábados y domingos', ['Del 24/12/2026', 'al 30/12/2026', 'martes, miércoles,', 'jueves, viernes,', 'sábados y domingos']],
    ]
    for (const [texto, renglones] of casos) {
      const html = svg(MoldeTira, { partes: { ...PARTES, tipo: 'PRECIO', vigencia: { ...PARTES.vigencia, texto } }, modelo: 'estante' })
      const columna = [...html.matchAll(/<text([^>]*)>([^<]*)<\/text>/g)].filter((m) => m[1].includes(' x="24"') && m[2] !== 'OFERTA')
      expect(columna.map((m) => m[2]), texto).toEqual(renglones)
      for (const [, atributos, t] of columna) {
        expect(atributos, t).not.toContain('textLength')
        const y = Number(/ y="([\d.]+)"/.exec(atributos)![1])
        expect(y, t).toBeGreaterThan(42)
        expect(y, t).toBeLessThan(69)
      }
    }
  })

  it('RF-16 el 16 % solo sale en la Cinta (y en el A4 por porcentaje)', () => {
    expect(textos(svg(Molde80Vertical, { partes: PARTES, modelo: 'cinta' }))).toContain('16 %')
    expect(textos(svg(Molde80Horizontal, { partes: PARTES, modelo: 'cinta' }))).toContain('16 %')
    for (const m of ['precio_gigante', 'estrella', 'antes_ahora', 'semana']) {
      expect(textos(svg(Molde80Vertical, { partes: PARTES, modelo: m }))).not.toContain('16 %')
    }
    expect(textos(svg(MoldeA4, { partes: PARTES, modelo: 'porcentaje', orientacion: 'vertical', porHoja: 1 }))).toContain('16 %')
  })

  it('RF-16 Precio por kilo $1.666,67 cuando hay precio_unidad', () => {
    for (const t of TODOS.filter((x) => x.completo || x.nombre.startsWith('A4 precio'))) {
      if (t.nombre.includes('semana') && t.nombre.includes('horizontal')) continue
      expect(textos(t.html), t.nombre).toContain('Precio por kilo $1.666,67')
    }
  })

  it('RF-16 sin precio_unidad no dice «Precio por kilo» (CartelGondolaSinNeto)', () => {
    for (const m of M80) {
      expect(textos(svg(Molde80Vertical, { partes: SIN_NETO, modelo: m })), `v ${m}`).not.toContain('Precio por')
      expect(textos(svg(Molde80Horizontal, { partes: SIN_NETO, modelo: m })), `h ${m}`).not.toContain('Precio por')
    }
    expect(textos(svg(MoldeA4, { partes: SIN_NETO, modelo: 'precio', orientacion: 'vertical', porHoja: 1 }))).not.toContain('Precio por')
    expect(textos(svg(MoldeTira, { partes: SIN_NETO, modelo: 'dos_por_uno' }))).not.toContain('Precio por')
  })

  it('RF-16 fiambrería trae el precio de cada producto', () => {
    const t = textos(svg(MoldeFiambre, { partes: COMBO, porHoja: 1 }))
    expect(t).toContain('$ 12.000 el kilo · 100 g = $ 1.200')
    expect(t).toContain('$ 9.000 el kilo · 100 g = $ 900')
    expect(t).toContain('1.800')
    expect(t).toContain('AHORRÁS $ 300')
    expect(textos(svg(MoldeFiambre, { partes: COMBO, porHoja: 2 }))).toContain('$ 12.000 el kilo · 100 g = $ 1.200')
    // De a 4: el mismo cartel cuatro veces, a la mitad.
    const cuatro = textos(svg(MoldeFiambre, { partes: COMBO, porHoja: 4 }))
    expect(cuatro.split('AHORRÁS $ 300').length - 1).toBe(4)
  })

  it('RF-16 un producto por unidad en un combo de fiambrería queda sin línea de precio por kilo', () => {
    const mixto: Partes = { ...COMBO, productos: [COMBO.productos[0], { ...COMBO.productos[1], pesable: false, cantidad_milesimas: 2000 }] }
    const t = textos(svg(MoldeFiambre, { partes: mixto, porHoja: 1 }))
    expect(t).toContain('$ 12.000 el kilo · 100 g = $ 1.200')
    expect(t).not.toContain('$ 9.000 el kilo')
  })

  it('RF-16 la lista trae el precio de cada oferta', () => {
    const t = textos(svg(MoldeLista, { lista: [PARTES, COMBO] }))
    expect(t).toContain('OFERTAS')
    expect(t).toContain('2.500')
    expect(t).toContain('1.800')
    expect(t).toContain('DEL 14/12 AL 19/12')
  })

  it('RF-16 un nombre largo se parte en renglones con la misma letra y no repite el precio', () => {
    const largo: Partes = { ...PARTES, tipo: 'PRECIO', cada_una_centavos: null, antes_centavos: null, productos: [], titulo: 'Llevando Hamburguesas Paty y Pan lactal: descuento en Manteca Sancor a $2.500' }
    const html = svg(MoldeLista, { lista: [largo] })
    const t = textos(html)
    expect(t).toContain('|Hamburguesas Paty|')
    expect(t).not.toContain('a $2.500')
    expect(t).not.toContain('Llevando Hamburguesas Paty y Pan lactal')
    expect(html).not.toMatch(/textLength="33"[^>]*>Llevando/)
  })

  it('RF-16 la lista dice cuántas unidades cubre el precio de una oferta por cantidad', () => {
    const renglon = (p: Partes): string => textos(svg(MoldeLista, { lista: [p] }))
    // Con precio de antes: el precio es de las 3, no de una.
    expect(renglon(PARTES)).toContain('3 × Coca-Cola 2,25 L|antes $3.000|')
    // Sin ahorro no hay «antes», pero la cantidad se dice igual.
    expect(renglon({ ...PARTES, antes_centavos: null, ahorro_centavos: null, porcentaje: null })).toContain('3 × Coca-Cola 2,25 L|')
    // El 2x1 ya lo dice con su etiqueta, y las demás ofertas no llevan cantidad.
    const dosPorUno = renglon({ ...PARTES, banda: 'LLEVANDO 2', modelos: { ...PARTES.modelos, a4: ['dos_por_uno'] } })
    expect(dosPorUno).toContain('|Coca-Cola 2,25 L|2x1|las dos|')
    expect(renglon({ ...PARTES, tipo: 'PRECIO', banda: 'OFERTA', cada_una_centavos: null })).toContain('|Coca-Cola 2,25 L|antes $3.000|')
    expect(renglon(COMBO)).not.toContain('×')
  })

  it('RF-16 el código de barras solo se dibuja si es un EAN válido', () => {
    const con = svg(Molde80Vertical, { partes: PARTES, modelo: 'precio_gigante' })
    expect(con).toContain('7790895000997')
    expect(con).toContain('<rect')
    const malo: Partes = { ...PARTES, productos: [{ ...PARTES.productos[0], codigo_barras: '7790895000998' }] }
    expect(svg(Molde80Vertical, { partes: malo, modelo: 'precio_gigante' })).not.toContain('7790895000998')
  })

  it('RF-16 font-family solo CartelSans o CartelSerif', () => {
    for (const t of TODOS) {
      const fams = [...t.html.matchAll(/font-family="([^"]*)"/g)].map((m) => m[1])
      expect(fams.length, t.nombre).toBeGreaterThan(0)
      for (const f of fams) expect(['CartelSans', 'CartelSerif'], `${t.nombre}: ${f}`).toContain(f)
      expect(t.html, t.nombre).not.toMatch(/Liberation|Arial|Helvetica|sans-serif/)
    }
  })

  it('RF-16 los números grandes conservan textLength y lengthAdjust', () => {
    const t = svg(Molde80Vertical, { partes: PARTES, modelo: 'precio_gigante' })
    expect(t).toMatch(/font-size="50"[^>]*textLength="[\d.]+"[^>]*lengthAdjust="spacingAndGlyphs"/)
    const a = svg(MoldeA4, { partes: PARTES, modelo: 'precio', orientacion: 'vertical', porHoja: 1 })
    expect(a).toMatch(/font-size="118"[^>]*textLength="[\d.]+"[^>]*lengthAdjust="spacingAndGlyphs"/)
  })

  it('RF-16 cada letra usada tiene su archivo', () => {
    const letrasDir = join(__dirname, 'letras')
    const usadas = new Set<string>()
    for (const t of TODOS) {
      for (const m of t.html.matchAll(/<text\b([^>]*)>/g)) {
        const atr = (n: string): string | undefined => new RegExp(`(?:^|\\s)${n}="([^"]*)"`).exec(m[1])?.[1]
        const peso = Number(atr('font-weight'))
        usadas.add(`${atr('font-family')}|${peso}|${atr('font-style') ?? 'normal'}`)
      }
    }
    expect(usadas.size).toBeGreaterThan(0)
    for (const u of usadas) {
      const [fam, peso, estilo] = u.split('|')
      const l = buscarLetra(fam, Number(peso), estilo)
      expect(l, `sin letra para ${u}`).toBeDefined()
      expect(existsSync(join(letrasDir, l!.archivo)), `falta el archivo de ${u}`).toBe(true)
    }
    // Lo que se usa es solo Sans 400/700, Serif 700 y Serif italic 400 (800/900 pasan a 700).
    expect([...usadas].sort()).toEqual(
      expect.arrayContaining(['CartelSans|400|normal', 'CartelSans|700|normal', 'CartelSerif|400|italic', 'CartelSerif|700|normal']),
    )
    expect(LETRAS.length).toBeGreaterThanOrEqual(usadas.size)
  })
})

// RF-16 CP-88, propuesta 0130 (T-NUE-135), lámina 0130-2: en grande va el kilo y, en fiambrería, los 100 g; siempre con su
// unidad al lado del precio, en todos los modelos.
describe('oferta por kilo', () => {
  const kilo = (destacar: 'KG' | '100'): Partes => ({
    ...PARTES, tipo: 'PRECIO',
    banda: 'OFERTA',
    productos: [{ producto_id: 9, nombre: 'Tomate redondo', cantidad_milesimas: 1000, pesable: true, presentacion: null, codigo_barras: null, precio_normal_centavos: 240_000, importe_centavos: 240_000 }],
    precio_centavos: 190_000, antes_centavos: 240_000, ahorro_centavos: 50_000, porcentaje: 20, cada_una_centavos: null,
    precio_unidad: { unidad: 'KG', por_unidad_centavos: 190_000, por_100_centavos: 19_000, llevando: null, destacar, antes_por_100_centavos: 24_000, ahorro_por_100_centavos: 5_000 },
  })
  const casos: [string, (p: Partes) => string][] = [
    ...['precio_gigante', 'estrella', 'antes_ahora', 'cinta', 'semana'].flatMap((m): [string, (p: Partes) => string][] => [
      [`mostrador ${m}`, (p) => svg(Molde80Vertical, { partes: p, modelo: m })],
      [`góndola ${m}`, (p) => svg(Molde80Horizontal, { partes: p, modelo: m })],
    ]),
    ...['estante', 'verduleria'].map((m): [string, (p: Partes) => string] => [`estante ${m}`, (p) => svg(MoldeTira, { partes: p, modelo: m })]),
    ...['precio', 'pesable', 'solo_hoy'].flatMap((m): [string, (p: Partes) => string][] => [
      [`A4 ${m}`, (p) => svg(MoldeA4, { partes: p, modelo: m, orientacion: 'vertical', porHoja: 1 })],
      [`A4 apaisado ${m}`, (p) => svg(MoldeA4, { partes: p, modelo: m, orientacion: 'horizontal', porHoja: 1 })],
    ]),
    ['lista', (p) => svg(MoldeLista, { lista: [p] })],
  ]
  it.each(casos)('%s: verdulería, el kilo', (_n, dibujar) => {
    const t = textos(dibujar(kilo('KG')))
    expect(t).toMatch(/(^|\|)1\.900(\||$)/)
    expect(t.toLowerCase()).toContain('el kilo')
    expect(t).not.toContain('Precio por kilo')
  })
  it.each(casos)('%s: fiambrería, los 100 g y el kilo en chico', (n, dibujar) => {
    const t = textos(dibujar(kilo('100')))
    expect(t).toMatch(/(^|\|)190(\||$)/)
    expect(t.toLowerCase()).toContain('los 100 g')
    if (n !== 'lista') expect(t).toContain('$1.900 el kilo')
    expect(t).not.toMatch(/\$500|\$2\.400/) // el «antes» y el ahorro son de lo mismo que el precio grande
  })
  it('A4 «Por kilo»: debajo del precio va grande de cuánto es; en fiambrería el kilo va en chico y en verdulería no hay 100 g', () => {
    const letra = (html: string, t: string): number => Number(/font-size="([\d.]+)"/.exec([...html.matchAll(/<text([^>]*)>([^<]*)<\/text>/g)].find((m) => m[2] === t)?.[1] ?? '')?.[1] ?? 0)
    const vertical = (p: Partes): string => svg(MoldeA4, { partes: p, modelo: 'pesable', orientacion: 'vertical', porHoja: 1 })
    expect(letra(vertical(kilo('KG')), 'el kilo')).toBe(20)
    expect(letra(vertical(kilo('100')), 'los 100 g')).toBe(20)
    expect(letra(vertical(kilo('100')), '$1.900 el kilo')).toBe(9)
    const apaisado = (p: Partes): string => textos(svg(MoldeA4, { partes: p, modelo: 'pesable', orientacion: 'horizontal', porHoja: 1 }))
    expect(apaisado(kilo('KG'))).toContain('|el kilo|antes $2.400|')
    expect(apaisado(kilo('100'))).toContain('|los 100 g|antes $240 · $1.900 el kilo|')
    for (const t of [textos(vertical(kilo('KG'))), apaisado(kilo('KG'))]) expect(t).not.toContain('100 g')
  })
  it('góndola «De la semana»: el renglón de cuánto es no toca el borde de abajo', () => {
    const html = svg(Molde80Horizontal, { partes: kilo('100'), modelo: 'semana' })
    const alto = Number(/viewBox="0 0 72 ([\d.]+)"/.exec(html)?.[1])
    const y = Number(/ y="([\d.]+)"[^>]*>los 100 g · /.exec(html)?.[1])
    expect(alto - y).toBeGreaterThanOrEqual(2.6) // como «Cinta» y «Estrella»
  })
  it('porcentaje: «Queda a» dice de cuánto', () => {
    expect(textos(svg(MoldeA4, { partes: kilo('KG'), modelo: 'porcentaje', orientacion: 'vertical', porHoja: 1 }))).toContain('Queda a $1.900 el kilo')
    expect(textos(svg(MoldeA4, { partes: kilo('100'), modelo: 'porcentaje', orientacion: 'vertical', porHoja: 1 }))).toContain('Queda a $190 los 100 g')
  })
  it('«Antes y ahora» del mostrador: el precio entra en el recuadro (se salía por la derecha y se cortaba)', () => {
    const s = svg(Molde80Vertical, { partes: kilo('KG'), modelo: 'antes_ahora' })
    const m = /<text([^>]*)>1\.900</.exec(s)
    expect(m?.[1]).toBeDefined()
    expect(Number(/ x="([\d.]+)"/.exec(m![1])?.[1])).toBeLessThan(40)
  })
})
