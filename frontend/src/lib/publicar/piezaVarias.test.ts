// RF-57 RF-73 @PC-5 (propuesta 0130, lámina 0130-2, T-NUE-135): el renglón de una oferta por kilo en la imagen de WhatsApp.
import { describe, expect, it } from 'vitest'
import { mapearPublicacion } from '../publicacionApi'
import fixture from '../fixtures/publicacion.json'
import { armarPiezaVarias, renglonDe } from './piezaVarias'

const porKilo = (extra: object = {}) =>
  mapearPublicacion({
    ...fixture, tipo: 'PRECIO', cantidad_minima: null, precio_centavos: 1_190_000, precio_normal_centavos: 1_490_000, precio_oferta_centavos: 1_190_000,
    items: [{ ...fixture.items[0], nombre: 'Jamón cocido', tipo_producto: 'PESABLE' }], ...extra,
  })
const EN_100 = { precio_100g_centavos: 119_000, normal_100g_centavos: 149_000 }

describe('renglón de una oferta por kilo', () => {
  it('en fiambrería manda los 100 g y suma el kilo; en los demás rubros, el kilo como siempre', () => {
    expect(renglonDe(porKilo(EN_100))).toEqual({ nombre: 'Jamón cocido', antes: '$1.490/100 g', precio: '$1.190/100 g', kilo: '$11.900 el kilo' })
    expect(renglonDe(porKilo())).toEqual({ nombre: 'Jamón cocido', antes: '$14.900/kg', precio: '$11.900/kg', kilo: '' })
  })
  it('sin «antes» si los 100 g redondeados quedan iguales', () => {
    expect(renglonDe(porKilo({ precio_100g_centavos: 119_000, normal_100g_centavos: 119_000 })).antes).toBe('')
  })
  it('el kilo se escribe en la imagen, debajo del precio, sin salirse del renglón', () => {
    for (const n of [1, 6]) {
      const ops = armarPiezaVarias(Array.from({ length: n }, () => porKilo(EN_100)), 'El Molino', 'posteo', (t, tam) => t.length * tam * 0.5).operaciones
      const kilos = ops.filter((o) => o.tipo === 'texto' && o.texto === '$11.900 el kilo')
      expect(kilos).toHaveLength(n)
      const lineas = ops.filter((o) => o.tipo === 'rect' && o.alto === 3).map((o) => o.y)
      kilos.slice(0, -1).forEach((k, i) => expect(k.y).toBeLessThan(lineas[i + 1]))
    }
  })
})

// Punto 2 de la revisión visual del 2026-12-28: la suma de los productos no es un precio que se ofrezca.
describe('renglón de una venta cruzada', () => {
  const cruzada = () =>
    mapearPublicacion({
      ...fixture, tipo: 'CRUZADA', cantidad_minima: null, precio_centavos: null, descuento_centavos: 30_000, precio_normal_centavos: 990_000, precio_oferta_centavos: 960_000,
      cruzada: { lleva: 'Hamburguesas y Pan', menos: '$300 menos', en: 'Manteca' },
    })
  it('dice el descuento y qué hay que llevar, nunca un total', () => {
    expect(renglonDe(cruzada())).toEqual({ nombre: 'Manteca', antes: '', precio: '$300 menos', kilo: '', condicion: 'Llevando Hamburguesas y Pan' })
    const textos = armarPiezaVarias([cruzada()], 'El Molino', 'posteo', (t, tam) => t.length * tam * 0.5).operaciones.flatMap((o) => (o.tipo === 'texto' ? [o.texto] : []))
    expect(textos).toContain('Llevando Hamburguesas y Pan')
    expect(textos.join(' ')).not.toMatch(/9\.[69]00/)
  })
})

// RN-31 (T-NUE-159, hallazgo D4; lámina P-WhatsApp-categoria): «en productos participantes» va partido en la columna del nombre.
describe('renglón de una oferta por categoría', () => {
  const deCategoria = (nombre: string) =>
    mapearPublicacion({ ...fixture, tipo: 'CATEGORIA', cantidad_minima: null, precio_centavos: null, descuento_pb: 1000, items: [], categoria: { id: 1, nombre } })
  const medir = (t: string, tam: number) => t.length * tam * 0.55
  const textosDe = (n: number, formato: 'posteo' | 'estado', nombre = 'Lácteos') => {
    const pieza = armarPiezaVarias(Array.from({ length: n }, () => deCategoria(nombre)), 'El Molino', formato, medir)
    return { pieza, textos: pieza.operaciones.flatMap((o) => (o.tipo === 'texto' ? [o] : [])), lineas: pieza.operaciones.flatMap((o) => (o.tipo === 'rect' && o.alto === 3 ? [o.y] : [])) }
  }

  it('parte la condición en dos renglones, y con una o seis ofertas no se pisan ni se salen', () => {
    for (const formato of ['posteo', 'estado'] as const) {
      for (const n of [1, 2, 6]) {
        const { pieza, textos, lineas } = textosDe(n, formato)
        const primeros = textos.filter((o) => o.texto === 'en productos')
        const segundos = textos.filter((o) => o.texto === 'participantes')
        const nombres = textos.filter((o) => o.texto === 'Lácteos')
        expect([primeros.length, segundos.length, nombres.length]).toEqual([n, n, n])
        const pie = textos.at(-1)!
        segundos.forEach((s, i) => {
          expect(primeros[i].y).toBeGreaterThanOrEqual(nombres[i].y + primeros[i].tam)
          expect(s.y).toBeGreaterThanOrEqual(primeros[i].y + s.tam)
          expect(s.y + s.tam * 0.25).toBeLessThan(lineas[i + 1] ?? pie.y - pie.tam)
        })
        expect(pie.y).toBeLessThan(pieza.alto)
      }
    }
  })

  it('un nombre largo se corta dentro de su columna, con aire hasta «10 % menos»', () => {
    for (const n of [1, 2]) {
      const { textos } = textosDe(n, 'posteo', 'Quesos, fiambres y embutidos de la casa')
      const nombres = textos.filter((o) => o.texto.startsWith('Quesos'))
      const precios = textos.filter((o) => o.texto === '10 % menos')
      expect(nombres).toHaveLength(n)
      nombres.forEach((o, i) => {
        expect(o.texto.endsWith('…')).toBe(true)
        const cifra = precios[i].x - medir(precios[i].texto, precios[i].tam)
        expect(cifra - (o.x + medir(o.texto, o.tam))).toBeGreaterThanOrEqual(48)
      })
    }
  })
})
