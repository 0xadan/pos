// RF-16, RF-57, RF-73 @PC-5 T-NUE-160, tanda 4: el contrato del cartel y de la publicación de un descuento por monto,
// y la imagen de WhatsApp (lámina P-WhatsApp-monto): «Llevando $30.000 o más», «en productos participantes» y
// «5 % menos», sin precios ni tachado.
//
// Contrato que asumen estas pruebas: Publicacion.tipo suma 'MONTO' y trae montoMinimoCentavos (solo en esa);
// TipoOfertaCartel suma 'MONTO' y Partes.monto_minimo_centavos.
import { describe, expect, it, vi } from 'vitest'
import { crearApi } from './api'
import { crearClienteCarteles } from './cartelesApi'
import { PARTES_MONTO } from './fixtures/ofertaMonto'
import fixture from './fixtures/publicacion.json'
import { mapearPublicacion } from './publicacionApi'
import { armarPiezaFotos } from './publicar/piezaFotos'
import { armarPiezaVarias, type Operacion } from './publicar/piezaVarias'

const AMARILLO = '#FFC627'
const medir = (t: string, tam: number) => t.length * tam * 0.5

const WIRE = {
  ...fixture,
  titulo: '5 % llevando $30.000 o más',
  tipo: 'MONTO',
  precio_centavos: null,
  cantidad_minima: null,
  descuento_pb: 500,
  monto_minimo_centavos: 3_000_000,
  precio_normal_centavos: 0,
  precio_oferta_centavos: 0,
  items: [],
  texto_propuesto: '• *5 % menos* llevando $30.000 o más, en productos participantes',
}
const publicacion = () => mapearPublicacion(WIRE)

type Texto = Extract<Operacion, { tipo: 'texto' }>
const textosDe = (ops: Operacion[]): Texto[] => ops.filter((o): o is Texto => o.tipo === 'texto')
const todo = (ops: Operacion[]): string => textosDe(ops).map((o) => o.texto).join(' ').replace(/\s+/g, ' ')

function soloElImporte(ops: Operacion[]): void {
  const t = todo(ops)
  expect(t).toContain('Llevando $30.000 o más')
  expect(t).toContain('en productos participantes')
  expect(t).toContain('5 % menos')
  expect(t.match(/\$/g)).toHaveLength(1)
  expect(ops.filter((o) => o.tipo === 'tachado')).toHaveLength(0)
}

describe('la API', () => {
  it('las vigentes traen el importe y el porcentaje, sin precios', async () => {
    const f = vi.fn(async () => new Response(JSON.stringify({ carteles: [PARTES_MONTO], total: 1, truncada: false, salteadas: 0, version: 'v' }), { headers: { 'Content-Type': 'application/json' } })) as unknown as typeof fetch
    const [p] = (await crearClienteCarteles(crearApi({ fetch: f }), f).vigentes()).carteles
    expect(p).toMatchObject({ tipo: 'MONTO', monto_minimo_centavos: 3_000_000, descuento_pb: 500, precio_centavos: null })
  })

  it('la publicación acepta MONTO y trae el importe; las demás no lo suman', () => {
    expect(publicacion()).toMatchObject({ tipo: 'MONTO', montoMinimoCentavos: 3_000_000, descuentoPb: 500, precioCentavos: null })
    expect(mapearPublicacion(fixture)).not.toHaveProperty('montoMinimoCentavos')
  })
})

describe('imagen de WhatsApp', () => {
  it('sola en la pieza de la PC, con «5 % menos» en amarillo', () => {
    const ops = armarPiezaVarias([publicacion()], 'El Molino', 'posteo', medir).operaciones
    soloElImporte(ops)
    expect(textosDe(ops).filter((o) => o.color === AMARILLO).map((o) => o.texto)).toEqual(['5 % menos'])
  })

  it('entre otras ofertas ocupa un renglón', () => {
    const t = todo(armarPiezaVarias([mapearPublicacion(fixture), publicacion()], 'El Molino', 'estado', medir).operaciones)
    expect(t).toContain('Llevando $30.000 o más')
    expect(t).toContain('5 % menos')
    expect(t).not.toContain('$0')
  })

  it('en la imagen del celular, lo mismo', () => {
    soloElImporte(armarPiezaFotos([publicacion()], { comercio: 'El Molino', direccion: '' }, 'azul', 1350, medir).operaciones)
  })
})
