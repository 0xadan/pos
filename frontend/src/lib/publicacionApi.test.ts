// RF-57 RF-73 @PC-5 HU-11 HU-22 T-PC5-02: cliente HTTP de la publicación de una oferta.
// Contrato HTTP: backend/cmd/server/ofertas_publicacion_test.go (TestRun_PublicacionOferta).
//
// Contrato (lib/publicacionApi.ts):
//
//   export type TipoOferta = 'PRECIO' | 'CANTIDAD' | 'COMBO' | 'CRUZADA'
//   export type EstadoOferta = 'BORRADOR' | 'ACTIVA' | 'FINALIZADA'
//   export interface ItemPublicacion { productoId: number; nombre: string; tipoProducto: 'NORMAL' | 'PESABLE'
//     cantidadMilesimas: number; rol: 'ITEM' | 'DISPARADOR' | 'COMPLEMENTO'; fotoUrl: string | null }
//   export interface Publicacion { ofertaId; titulo; tipo: TipoOferta; estado: EstadoOferta; vigente: boolean;
//     precioCentavos: number | null; cantidadMinima: number | null; descuentoCentavos: number | null;
//     descuentoPb: number | null; precioNormalCentavos: number; precioOfertaCentavos: number;
//     vigenciaDesde: string; vigenciaHasta: string; vigenciaTexto: string; publicadaEn: string | null;
//     items: ItemPublicacion[]; textoPropuesto: string }
//   export function crearClientePublicacion(api: Api): {
//     obtener(id: number): Promise<Publicacion>            // GET  /api/ofertas/{id}/publicacion
//     marcarPublicada(id: number): Promise<{ ofertaId: number; publicadaEn: string }>  // POST /api/ofertas/{id}/publicada
//   }
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClientePublicacion } from './publicacionApi'
import fixture from './fixtures/publicacion.json'

function respuesta(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function armar(...respuestas: Response[]) {
  const f = vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) => {
    const r = respuestas.shift()
    if (r === undefined) throw new Error('fetch falso sin respuestas')
    return r
  })
  const c = crearClientePublicacion(crearApi({ fetch: f as unknown as typeof fetch }))
  const llamada = (i: number) => {
    const [url, init] = f.mock.calls[i]
    return { url: String(url), metodo: init?.method }
  }
  return { c, f, llamada }
}

// El fixture lleva `_origen` (cita de la prueba Go); la API real no lo manda.
const JSON_API: Omit<typeof fixture, '_origen'> = (({ _origen, ...resto }) => (void _origen, resto))(fixture)

const ESPERADA = {
  ofertaId: 1,
  titulo: '2 Yogures Tregar 900ml a $3.500',
  tipo: 'CANTIDAD',
  estado: 'BORRADOR',
  vigente: false,
  precioCentavos: 350000,
  cantidadMinima: 2,
  descuentoCentavos: null,
  descuentoPb: null,
  precioNormalCentavos: 380000,
  precioOfertaCentavos: 350000,
  vigenciaDesde: '2030-12-18T03:00:00.000Z',
  vigenciaHasta: '2030-12-21T02:59:59.999Z',
  vigenciaTexto: 'Válido del 18/12 al 20/12.',
  publicadaEn: null,
  items: [
    {
      productoId: 1,
      nombre: 'Tregar Yogur Bebible 900ml',
      tipoProducto: 'NORMAL',
      cantidadMilesimas: 1000,
      rol: 'ITEM',
      fotoUrl: '/api/productos/1/foto?v=1',
    },
  ],
  textoPropuesto: '¡Oferta! 2 Yogures Tregar 900ml a $3.500\nVálido del 18/12 al 20/12.',
}

describe('publicacionApi (RF-57, RF-73)', () => {
  it('obtener: GET /api/ofertas/{id}/publicacion y mapeo exacto a camelCase', async () => {
    const { c, llamada } = armar(respuesta(200, JSON_API))
    expect(await c.obtener(1)).toEqual(ESPERADA)
    expect(llamada(0)).toEqual({ url: '/api/ofertas/1/publicacion', metodo: 'GET' })
  })

  it('obtener: una foto que no es del mismo origen se trata como sin foto (no contamina el canvas)', async () => {
    for (const url of ['https://otro.com/f.png', '//otro.com/f.png', 'foto.png']) {
      const { c } = armar(respuesta(200, { ...JSON_API, items: [{ ...JSON_API.items[0], foto_url: url }] }))
      expect((await c.obtener(1)).items[0].fotoUrl, url).toBeNull()
    }
  })

  it('obtener: conserva los null de precio_*, cantidad, descuento, foto_url y publicada_en; con fecha la pasa tal cual', async () => {
    const crudo = {
      ...JSON_API,
      tipo: 'CRUZADA',
      precio_centavos: null,
      cantidad_minima: null,
      descuento_pb: 1250,
      publicada_en: '2026-12-15T13:20:00.000Z',
      items: [{ ...JSON_API.items[0], foto_url: null }],
    }
    const { c } = armar(respuesta(200, crudo))
    const p = await c.obtener(7)
    expect(p.precioCentavos).toBeNull()
    expect(p.cantidadMinima).toBeNull()
    expect(p.descuentoCentavos).toBeNull()
    expect(p.descuentoPb).toBe(1250)
    expect(p.publicadaEn).toBe('2026-12-15T13:20:00.000Z')
    expect(p.items[0].fotoUrl).toBeNull()
  })

  it('marcarPublicada: POST /api/ofertas/{id}/publicada → { ofertaId, publicadaEn }', async () => {
    const { c, llamada } = armar(respuesta(200, { oferta_id: 1, publicada_en: '2026-12-15T13:20:00.000Z' }))
    expect(await c.marcarPublicada(1)).toEqual({ ofertaId: 1, publicadaEn: '2026-12-15T13:20:00.000Z' })
    expect(llamada(0)).toEqual({ url: '/api/ofertas/1/publicada', metodo: 'POST' })
  })

  it('409 oferta_finalizada: ErrorApi con su código y estado, y no reintenta', async () => {
    const { c, f } = armar(
      respuesta(409, { error: { codigo: 'oferta_finalizada', mensaje: 'Esa oferta ya terminó: no se puede marcar como publicada.' } }),
      respuesta(200, { oferta_id: 1, publicada_en: '2026-12-15T13:20:00.000Z' }),
    )
    const e = await c.marcarPublicada(1).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('oferta_finalizada')
    expect((e as ErrorApi).estado).toBe(409)
    expect(f).toHaveBeenCalledTimes(1)
  })

  it('obtener: 404 y respuesta sin items → ErrorApi, sin reintento', async () => {
    const a = armar(respuesta(404, { error: { codigo: 'no_existe', mensaje: 'Esa oferta no existe.' } }))
    await expect(a.c.obtener(9)).rejects.toMatchObject({ codigo: 'no_existe', estado: 404 })
    const b = armar(respuesta(200, { oferta_id: 1 }))
    await expect(b.c.obtener(1)).rejects.toBeInstanceOf(ErrorApi)
    expect(b.f).toHaveBeenCalledTimes(1)
  })
})
