// RF-57 RF-73 @PC-5 HU-11 HU-22 T-PC5-02: la pieza como lista pura de operaciones de dibujo.
// Medidas de los dibujos ../pos-rediseno/almacen/project/Pieza*.dc.html; acá solo propiedades robustas
// (lienzo, textos presentes, zonas seguras de Estado, cantidad de tarjetas, rótulo y paleta), no píxeles.
//
// Contrato (lib/publicar/pieza.ts):
//   export type Formato = 'posteo' | 'estado'                       // 1080×1350 | 1080×1920
//   export interface DatosPieza { publicacion: Publicacion; comercio: string }   // comercio = nombre_fantasia
//   export type Operacion =
//     | { tipo: 'rect'; x; y; ancho; alto; color: string; radio?: number }
//     | { tipo: 'circulo'; cx; cy; r; color: string }
//     | { tipo: 'curva'; ...; color: string }                       // la onda de la franja (forma libre)
//     | { tipo: 'texto'; texto: string; x; y /* línea de base */; tam: number; color: string; peso: number; alinear: 'start'|'middle'|'end' }
//     | { tipo: 'foto'; url: string; x; y; ancho; alto }
//     | { tipo: 'tachado'; x; y; ancho; color: string }              // línea sobre el precio «Antes»
//   export interface Pieza { ancho: number; alto: number; operaciones: Operacion[] }
//   export function armarPieza(datos: DatosPieza, formato: Formato, plantilla: Plantilla, medir: Medir): Pieza
//   export const ZONAS_ESTADO: { arriba: 230; abajo: 270 }
// Cada texto que no entra en una línea sale como varias operaciones `texto` consecutivas (ajustarTexto).
import { describe, expect, it } from 'vitest'
import type { ItemPublicacion, Publicacion } from '../publicacionApi'
import type { Plantilla } from './plantillas'
import { ZONAS_ESTADO, armarPieza, type Formato, type Operacion } from './pieza'
import { rotuloItem } from './textos'

const medir = (t: string, tam: number) => t.length * tam * 0.4

function item(nombre: string, foto: string | null, cant = 1000): ItemPublicacion {
  return { productoId: 1, nombre, tipoProducto: 'NORMAL', cantidadMilesimas: cant, rol: 'ITEM', fotoUrl: foto }
}

function pub(parcial: Partial<Publicacion> = {}): Publicacion {
  return {
    ofertaId: 1,
    titulo: '2 Yogures Tregar 900ml a $3.500',
    tipo: 'CANTIDAD',
    estado: 'ACTIVA',
    vigente: true,
    precioCentavos: 350000,
    cantidadMinima: 2,
    descuentoCentavos: null,
    descuentoPb: null,
    precioNormalCentavos: 420000,
    precioOfertaCentavos: 350000,
    vigenciaDesde: '2030-12-18T03:00:00.000Z',
    vigenciaHasta: '2030-12-21T02:59:59.999Z',
    vigenciaTexto: 'Válido del 18/12 al 20/12.',
    publicadaEn: null,
    items: [item('Tregar Yogur Bebible 900ml', '/api/productos/1/foto?v=1')],
    textoPropuesto: '',
    ...parcial,
  }
}

const COMERCIO = 'Almacén La Esquina'
const armar = (p: Publicacion, formato: Formato, plantilla: Plantilla) => armarPieza({ publicacion: p, comercio: COMERCIO }, formato, plantilla, medir)
const textos = (ops: Operacion[]) => ops.flatMap((o) => (o.tipo === 'texto' ? [o] : []))
const fotos = (ops: Operacion[]) => ops.flatMap((o) => (o.tipo === 'foto' ? [o] : []))
/** Cantidad de «+»: cada uno son dos barras blancas de 64×12 (trazo de 52 con puntas redondas) escaladas con el círculo, una acostada y una de pie. */
const mases = (ops: Operacion[]) => ops.filter((o) => o.tipo === 'rect' && o.color.toUpperCase() === '#FFFFFF' && o.radio === Math.min(o.ancho, o.alto) / 2 && Math.max(o.ancho, o.alto) / Math.min(o.ancho, o.alto) >= 4).length / 2
const hayTexto = (ops: Operacion[], t: string) => textos(ops).some((o) => o.texto === t)
const colores = (ops: Operacion[]) => ops.flatMap((o) => (o.tipo === 'rect' || o.tipo === 'circulo' ? [o.color.toUpperCase()] : []))

const COMBO = pub({
  tipo: 'COMBO',
  titulo: 'Combo hamburguesa',
  cantidadMinima: null,
  precioNormalCentavos: 260000,
  precioOfertaCentavos: 230000,
  items: [item('Hamburguesas', '/api/productos/2/foto?v=1', 4000), item('Pan lactal', '/api/productos/3/foto?v=1')],
})

describe('Oferta única, Posteo (HU-11)', () => {
  const pz = armar(pub(), 'posteo', 'unica')
  it('lienzo 1080×1350 y fondo verde #123F33 a pantalla completa', () => {
    expect([pz.ancho, pz.alto]).toEqual([1080, 1350])
    const fondo = pz.operaciones[0]
    expect(fondo).toMatchObject({ tipo: 'rect', x: 0, y: 0, ancho: 1080, alto: 1350 })
    expect((fondo as { color: string }).color.toUpperCase()).toBe('#123F33')
  })
  it('precio de oferta $3.500, título con cantidad, vigencia sin punto y nombre del comercio', () => {
    expect(hayTexto(pz.operaciones, '$3.500')).toBe(true)
    expect(hayTexto(pz.operaciones, 'Válido del 18/12 al 20/12')).toBe(true)
    expect(hayTexto(pz.operaciones, COMERCIO)).toBe(true)
    const unido = textos(pz.operaciones).map((o) => o.texto).join(' ')
    expect(unido).toContain('2 Tregar Yogur Bebible 900ml')
  })
  it('con ahorro: «Antes $4.200» tachado y «Ahorrás $700»', () => {
    expect(hayTexto(pz.operaciones, 'Antes')).toBe(true)
    expect(hayTexto(pz.operaciones, '$4.200')).toBe(true)
    expect(hayTexto(pz.operaciones, 'Ahorrás $700')).toBe(true)
    expect(pz.operaciones.some((o) => o.tipo === 'tachado')).toBe(true)
  })
  it('sin ahorro (normal igual a oferta): sin «Antes», sin «Ahorrás» y sin tachado', () => {
    const sin = armar(pub({ precioNormalCentavos: 350000 }), 'posteo', 'unica')
    expect(hayTexto(sin.operaciones, 'Antes')).toBe(false)
    expect(textos(sin.operaciones).some((o) => o.texto.startsWith('Ahorrás'))).toBe(false)
    expect(sin.operaciones.some((o) => o.tipo === 'tachado')).toBe(false)
    expect(hayTexto(sin.operaciones, '$3.500')).toBe(true)
  })
  it('trae la foto real del producto (fotoUrl)', () => {
    expect(fotos(pz.operaciones).map((f) => f.url)).toEqual(['/api/productos/1/foto?v=1'])
  })
  it('es pura: dos llamadas dan lo mismo', () => {
    expect(armar(pub(), 'posteo', 'unica')).toEqual(pz)
  })
})

describe('Estado 1080×1920 y zonas seguras (HU-22)', () => {
  const pz = armar(pub(), 'estado', 'unica')
  it('zonas: 230 arriba y 270 abajo', () => {
    expect(ZONAS_ESTADO).toEqual({ arriba: 230, abajo: 270 })
  })
  it('lienzo 1080×1920 con foto, precio y vigencia', () => {
    expect([pz.ancho, pz.alto]).toEqual([1080, 1920])
    expect(fotos(pz.operaciones)).toHaveLength(1)
    expect(hayTexto(pz.operaciones, '$3.500')).toBe(true)
    expect(hayTexto(pz.operaciones, 'Válido del 18/12 al 20/12')).toBe(true)
  })
  it('ningún texto empieza en la zona de arriba ni en la de abajo (tope = línea de base − tamaño)', () => {
    for (const o of textos(pz.operaciones)) {
      expect(o.y - o.tam, o.texto).toBeGreaterThanOrEqual(ZONAS_ESTADO.arriba)
      expect(o.y - o.tam, o.texto).toBeLessThan(1920 - ZONAS_ESTADO.abajo)
    }
  })
  it('la foto queda entre las zonas', () => {
    for (const f of fotos(pz.operaciones)) {
      expect(f.y).toBeGreaterThanOrEqual(ZONAS_ESTADO.arriba)
      expect(f.y + f.alto).toBeLessThanOrEqual(1920 - ZONAS_ESTADO.abajo)
    }
  })
  it('Posteo no tiene zonas: el comercio arriba queda por encima de 230', () => {
    const p = armar(pub(), 'posteo', 'unica')
    const c = textos(p.operaciones).find((o) => o.texto === COMERCIO)!
    expect(c.y).toBeLessThan(ZONAS_ESTADO.arriba)
  })
})

describe('Sin foto (decisión 4)', () => {
  const sinFoto = pub({ tipo: 'PRECIO', titulo: 'Súper alfajor', cantidadMinima: null, items: [item('Alfajor Triple', null)] })
  it('no hay operación foto y el nombre va grande en el círculo (posteo y estado)', () => {
    for (const f of ['posteo', 'estado'] as const) {
      const pz = armar(sinFoto, f, 'unica')
      expect(fotos(pz.operaciones), f).toHaveLength(0)
      expect(pz.operaciones.some((o) => o.tipo === 'circulo'), f).toBe(true)
      expect(textos(pz.operaciones).some((o) => o.tam >= 70 && o.texto.includes('Alfajor')), f).toBe(true)
    }
  })
  it('un solo ítem sin foto: el nombre va solo en el disco, sin título repetido sobre el precio', () => {
    const pz = armar(sinFoto, 'posteo', 'unica')
    expect(textos(pz.operaciones).filter((o) => o.texto.includes('Alfajor'))).toHaveLength(1)
  })
  it('un nombre largo sin foto usa hasta 3 renglones dentro del disco', () => {
    const largo = pub({ tipo: 'PRECIO', cantidadMinima: null, items: [item('Alfajor Triple Chocolate Blanco Relleno Dulce de Leche Cubierto', null)] })
    const filas = textos(armar(largo, 'posteo', 'unica').operaciones).filter((o) => o.tam >= 44 && o.peso === 900 && o.texto !== '$3.500' && !o.texto.startsWith('$'))
    expect(filas.length).toBeGreaterThanOrEqual(3)
  })
})

describe('Oferta PRECIO de un pesable (precio por kg)', () => {
  const pes = pub({ tipo: 'PRECIO', cantidadMinima: null, items: [{ ...item('Salame Milán', '/api/productos/2/foto?v=1', 250), tipoProducto: 'PESABLE' }] })
  it('rotula «por kg» y el título es solo el nombre', () => {
    const pz = armar(pes, 'posteo', 'unica')
    expect(hayTexto(pz.operaciones, 'por kg')).toBe(true)
    expect(hayTexto(pz.operaciones, 'Salame Milán')).toBe(true)
    expect(textos(pz.operaciones).some((o) => o.texto.includes('250 g'))).toBe(false)
  })
  it('un producto normal no lleva «por kg»', () => {
    expect(hayTexto(armar(pub({ tipo: 'PRECIO', cantidadMinima: null }), 'posteo', 'unica').operaciones, 'por kg')).toBe(false)
  })
})

describe('Combo (decisión 5)', () => {
  it('ítems en fila: un rótulo por ítem, un «+» entre ellos y una foto por ítem con foto', () => {
    const pz = armar(COMBO, 'posteo', 'combo')
    expect([pz.ancho, pz.alto]).toEqual([1080, 1350])
    for (const it of COMBO.items) expect(hayTexto(pz.operaciones, rotuloItem(it))).toBe(true)
    expect(mases(pz.operaciones)).toBe(1)
    expect(fotos(pz.operaciones)).toHaveLength(2)
    expect(hayTexto(pz.operaciones, '$2.300')).toBe(true)
  })
  it('un producto sin foto: una foto menos y el nombre sigue en la pieza', () => {
    const p = pub({ ...COMBO, items: [COMBO.items[0], { ...COMBO.items[1], fotoUrl: null }] })
    const pz = armar(p, 'estado', 'combo')
    expect(fotos(pz.operaciones)).toHaveLength(1)
    expect(textos(pz.operaciones).some((o) => o.texto.includes('Pan lactal'))).toBe(true)
  })
  it('3 productos: dos «+»', () => {
    const p = pub({ ...COMBO, items: [...COMBO.items, item('Queso', '/api/productos/4/foto?v=1')] })
    expect(mases(armar(p, 'posteo', 'combo').operaciones)).toBe(2)
  })
})

describe('Grilla (decisión 5)', () => {
  const cinco = pub({
    ...COMBO,
    items: ['Hamburguesas', 'Pan lactal', 'Queso', 'Jamón', 'Mayonesa'].map((n, i) => item(n, `/api/productos/${i + 1}/foto?v=1`)),
  })
  it('con 5 productos dibuja las 4 primeras tarjetas y no la quinta', () => {
    const pz = armar(cinco, 'posteo', 'grilla')
    for (const it of cinco.items.slice(0, 4)) expect(hayTexto(pz.operaciones, rotuloItem(it))).toBe(true)
    expect(textos(pz.operaciones).some((o) => o.texto.includes('Mayonesa'))).toBe(false)
    expect(fotos(pz.operaciones)).toHaveLength(4)
  })
  it('con 2 productos: 2 tarjetas; también en Estado', () => {
    const dos = armar(COMBO, 'estado', 'grilla')
    expect([dos.ancho, dos.alto]).toEqual([1080, 1920])
    expect(fotos(dos.operaciones)).toHaveLength(2)
  })
})

describe('Fin de semana (decisión 6: bordó y naranja)', () => {
  it('rótulo «FIN DE SEMANA», fondo bordó #6E1B34 y sin el verde de la única', () => {
    const pz = armar(pub(), 'posteo', 'finde')
    expect(hayTexto(pz.operaciones, 'FIN DE SEMANA')).toBe(true)
    expect(colores(pz.operaciones)).toContain('#6E1B34')
    expect(colores(pz.operaciones)).not.toContain('#123F33')
    expect(hayTexto(pz.operaciones, '$3.500')).toBe(true)
  })
  it('con dos productos usa la pieza combo con su paleta', () => {
    const pz = armar(COMBO, 'estado', 'finde')
    expect([pz.ancho, pz.alto]).toEqual([1080, 1920])
    expect(hayTexto(pz.operaciones, 'FIN DE SEMANA')).toBe(true)
    expect(colores(pz.operaciones)).toContain('#6E1B34')
    expect(mases(pz.operaciones)).toBe(1)
  })
  it('las otras plantillas no llevan el rótulo ni el bordó', () => {
    const pz = armar(pub(), 'posteo', 'unica')
    expect(hayTexto(pz.operaciones, 'FIN DE SEMANA')).toBe(false)
    expect(colores(pz.operaciones)).not.toContain('#6E1B34')
  })
})

describe('Todas las plantillas caben en el lienzo', () => {
  const casos: [string, Publicacion, Plantilla][] = [
    ['única', pub(), 'unica'],
    ['combo', COMBO, 'combo'],
    ['grilla', COMBO, 'grilla'],
    ['finde', pub(), 'finde'],
  ]
  for (const [nombre, p, plantilla] of casos) {
    for (const formato of ['posteo', 'estado'] as const) {
      it(`${nombre} ${formato}: textos y fotos dentro de 1080×alto`, () => {
        const pz = armar(p, formato, plantilla)
        expect(pz.ancho).toBe(1080)
        expect(pz.alto).toBe(formato === 'posteo' ? 1350 : 1920)
        for (const o of textos(pz.operaciones)) {
          expect(o.x, o.texto).toBeGreaterThanOrEqual(0)
          expect(o.x, o.texto).toBeLessThanOrEqual(1080)
          expect(o.y, o.texto).toBeGreaterThan(0)
          expect(o.y, o.texto).toBeLessThanOrEqual(pz.alto)
        }
        for (const f of fotos(pz.operaciones)) {
          expect(f.x).toBeGreaterThanOrEqual(0)
          expect(f.x + f.ancho).toBeLessThanOrEqual(1080)
          expect(f.y + f.alto).toBeLessThanOrEqual(pz.alto)
        }
      })
    }
  }
})
