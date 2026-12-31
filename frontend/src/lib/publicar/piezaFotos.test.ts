// RF-57 RF-73 HU-11 @AND-3 (T-AND3-02): la imagen con foto que se comparte desde el celular.
import { describe, expect, it } from 'vitest'
import { mapearPublicacion, type Publicacion } from '../publicacionApi'
import fixture from '../fixtures/publicacion.json'
import { armarPiezaFotos } from './piezaFotos'
import type { Operacion } from './piezaVarias'

const LOCAL = { comercio: 'El Molino', direccion: 'Luis Braille 763' }
const medir = (t: string, tam: number) => t.length * tam * 0.55
const oferta = (extra: object = {}): Publicacion => mapearPublicacion({ ...fixture, estado: 'ACTIVA', vigente: true, ...extra })
const conFotos = (n: number) => oferta({ items: Array.from({ length: n }, (_, i) => ({ ...fixture.items[0], producto_id: i + 1, foto_url: `/api/productos/${i + 1}/foto?v=1` })) })
const sinFoto = (nombre = fixture.items[0].nombre) => oferta({ items: [{ ...fixture.items[0], nombre, foto_url: null }] })
const armar = (ofertas: Publicacion[], alto: 1350 | 1920 = 1350) => armarPiezaFotos(ofertas, LOCAL, 'azul', alto, medir).operaciones
const textos = (ops: Operacion[]) => ops.flatMap((o) => (o.tipo === 'texto' ? [o] : []))
const fotos = (ops: Operacion[]) => ops.flatMap((o) => (o.tipo === 'foto' ? [o] : []))

describe('una oferta', () => {
  it('foto, nombre, precio, vigencia y local', () => {
    const p = armarPiezaFotos([oferta()], LOCAL, 'azul', 1350, medir)
    expect([p.ancho, p.alto]).toEqual([1080, 1350])
    expect(fotos(p.operaciones).map((f) => f.url)).toEqual(['/api/productos/1/foto?v=1'])
    const t = textos(p.operaciones).map((o) => o.texto)
    expect(t[0]).toBe('El Molino')
    expect(t).toContain('2 × $3.800')
    expect(t).toContain('2 × $3.500')
    expect(t.at(-1)).toBe('Hasta el 20/12 · Luis Braille 763')
    expect(p.operaciones.filter((o) => o.tipo === 'tachado')).toHaveLength(1)
  })
  it('sin foto, el nombre va grande y una sola vez', () => {
    const ops = armar([sinFoto('Yerba')])
    expect(fotos(ops)).toEqual([])
    const nombre = textos(ops).filter((o) => o.texto === 'Yerba')
    expect(nombre).toHaveLength(1)
    expect(nombre[0].tam).toBe(120)
  })
  it('un combo lleva las fotos de sus productos, sin repetir y hasta cuatro', () => {
    expect(fotos(armar([conFotos(3)]))).toHaveLength(3)
    expect(fotos(armar([conFotos(6)]))).toHaveLength(4)
    const iguales = oferta({ items: [fixture.items[0], fixture.items[0]] })
    expect(fotos(armar([iguales]))).toHaveLength(1)
  })
  it('la venta cruzada dice qué hay que llevar y no muestra un total', () => {
    const t = textos(armar([oferta({ tipo: 'CRUZADA', cruzada: { lleva: 'Fernet', menos: '$500 menos', en: 'Coca-Cola' } })])).map((o) => o.texto)
    expect(t).toEqual(['El Molino', 'Coca-Cola', 'Llevando Fernet', '$500 menos', 'Hasta el 20/12 · Luis Braille 763'])
  })
})

describe('entra todo en la imagen', () => {
  const largo = 'Galletitas surtidas Bagley Variedad Familiar con chips de chocolate por 400 g'
  const casos = ([1350, 1920] as const).flatMap((alto) =>
    [1, 2, 3, 4, 5, 6].flatMap((n) => [
      { alto, n, que: 'con foto', ofertas: Array.from({ length: n }, () => conFotos(4)) },
      { alto, n, que: 'sin foto y con nombre largo', ofertas: Array.from({ length: n }, () => sinFoto(largo)) },
      { alto, n, que: 'por 100 g', ofertas: Array.from({ length: n }, () => oferta({ tipo: 'PRECIO', precio_100g_centavos: 11_900_00, normal_100g_centavos: 14_900_00 })) },
    ]),
  )
  it.each(casos)('$n $que, de $alto', ({ alto, n, ofertas }) => {
    const ops = armar(ofertas, alto)
    // En un Estado, WhatsApp tapa 230 arriba y 270 abajo.
    const [arriba, abajo] = alto === 1920 ? [230, 1650] : [0, 1350]
    for (const o of ops.slice(1)) {
      if (o.tipo === 'texto') {
        const w = medir(o.texto, o.tam)
        expect(o.x - w / 2).toBeGreaterThanOrEqual(0)
        expect(o.x + w / 2).toBeLessThanOrEqual(1080)
        expect(o.y - o.tam * 0.8).toBeGreaterThanOrEqual(arriba)
        expect(o.y).toBeLessThanOrEqual(abajo)
      }
      if (o.tipo === 'rect' || o.tipo === 'foto') {
        expect(o.ancho).toBeGreaterThan(60)
        expect(o.alto).toBeGreaterThan(60)
        expect(o.y).toBeGreaterThanOrEqual(arriba)
        expect(o.y + o.alto).toBeLessThanOrEqual(abajo)
      }
    }
    // Ningún texto pisa una foto.
    for (const f of fotos(ops))
      for (const t of textos(ops))
        if (Math.abs(t.x - (f.x + f.ancho / 2)) < f.ancho / 2) expect(t.y <= f.y || t.y - t.tam * 0.75 >= f.y + f.alto).toBe(true)
    // El precio de cada oferta está, entero.
    expect(textos(ops).filter((t) => t.peso === 900 && t.texto.includes('$') && !t.texto.endsWith('…'))).toHaveLength(n)
  })
})
