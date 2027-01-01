// RF-16, RF-57, RF-73 @PC-5 T-NUE-159: el contrato del cartel y de la publicación de una oferta por categoría, y la
// imagen de WhatsApp (lámina P-WhatsApp-categoria): categoría, «en productos participantes» y «10 % menos», sin precios.
import { describe, expect, it, vi } from 'vitest'
import { crearApi } from './api'
import { crearClienteCarteles } from './cartelesApi'
import { PARTES_CATEGORIA } from './fixtures/cartelCategoria'
import fixture from './fixtures/publicacion.json'
import { mapearPublicacion } from './publicacionApi'
import { armarPiezaFotos } from './publicar/piezaFotos'
import { armarPiezaVarias, type Operacion } from './publicar/piezaVarias'

const AMARILLO = '#FFC627'
const medir = (t: string, tam: number) => t.length * tam * 0.5

const WIRE = {
  ...fixture,
  titulo: 'Lácteos 10 % menos',
  tipo: 'CATEGORIA',
  categoria: { id: 7, nombre: 'Lácteos' },
  precio_centavos: null,
  cantidad_minima: null,
  descuento_pb: 1000,
  precio_normal_centavos: 0,
  precio_oferta_centavos: 0,
  items: [],
  texto_propuesto: '10 % menos en Lácteos, en productos participantes',
}
const publicacion = () => mapearPublicacion(WIRE)

type Texto = Extract<Operacion, { tipo: 'texto' }>
const textosDe = (ops: Operacion[]): Texto[] => ops.filter((o): o is Texto => o.tipo === 'texto')
const todo = (ops: Operacion[]): string => textosDe(ops).map((o) => o.texto).join(' ')

function sinPrecios(ops: Operacion[]): void {
  const t = todo(ops)
  expect(t).toContain('Lácteos')
  expect(t).toContain('en productos participantes')
  expect(t).toContain('10 % menos')
  expect(t).not.toContain('$')
  expect(ops.filter((o) => o.tipo === 'tachado')).toHaveLength(0)
}

describe('la API', () => {
  it('las vigentes traen la categoría y el porcentaje, sin precios', async () => {
    const f = vi.fn(async () => new Response(JSON.stringify({ carteles: [PARTES_CATEGORIA], total: 1, truncada: false, salteadas: 0, version: 'v' }), { headers: { 'Content-Type': 'application/json' } })) as unknown as typeof fetch
    const [p] = (await crearClienteCarteles(crearApi({ fetch: f }), f).vigentes()).carteles
    expect(p).toMatchObject({ tipo: 'CATEGORIA', categoria: { id: 7, nombre: 'Lácteos' }, descuento_pb: 1000, precio_centavos: null })
  })

  it('la publicación acepta CATEGORIA y trae la categoría', () => {
    expect(publicacion()).toMatchObject({ tipo: 'CATEGORIA', categoria: { id: 7, nombre: 'Lácteos' }, descuentoPb: 1000, precioOfertaCentavos: 0, precioCentavos: null })
  })

  it('las demás publicaciones no suman la categoría', () => {
    expect(mapearPublicacion(fixture)).not.toHaveProperty('categoria')
    expect(mapearPublicacion({ ...fixture, categoria: null })).not.toHaveProperty('categoria')
  })
})

describe('imagen de WhatsApp', () => {
  it('sola en la pieza de la PC, con «10 % menos» en amarillo', () => {
    const ops = armarPiezaVarias([publicacion()], 'El Molino', 'posteo', medir).operaciones
    sinPrecios(ops)
    expect(textosDe(ops).filter((o) => o.color === AMARILLO).map((o) => o.texto)).toEqual(['10 % menos'])
  })

  it('entre otras ofertas ocupa un renglón', () => {
    const ops = armarPiezaVarias([mapearPublicacion(fixture), publicacion()], 'El Molino', 'estado', medir).operaciones
    const t = todo(ops)
    expect(t).toContain('en productos participantes')
    expect(t).toContain('10 % menos')
    // La pieza corta con «…» el nombre que no entra al lado del precio (`cortarConPuntos`).
    expect(t).toContain('Tregar Yogur Bebible 900…')
    expect(t).not.toContain('$0')
  })

  it('en la imagen del celular, lo mismo', () => {
    sinPrecios(armarPiezaFotos([publicacion()], { comercio: 'El Molino', direccion: '' }, 'azul', 1350, medir).operaciones)
  })
})
