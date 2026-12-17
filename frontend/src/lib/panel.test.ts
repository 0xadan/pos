// RF-28 (genéricos 01–09), RF-29 (venta por importe), RF-59 (convivencia con
// pesables), RF-63 (panel lateral y PLU 100–399), RN-20 (consulta de códigos),
// RNF-12 (importes enteros *_centavos), HU-02: cliente HTTP de GET
// /api/caja/panel y GET /api/caja/ticket/codigo/{codigo}. Plan T-PC1-12.
// fetch falso, sin red ni DOM.
//
// Contrato que asumen estas pruebas (frontend/src/lib/panel.ts):
//
//   export type TipoProductoPanel = 'NORMAL' | 'PRECIO_LIBRE' | 'PESABLE'
//   export interface ProductoPanel {
//     posicion: number | null
//     productoId: number
//     nombre: string
//     tipo: TipoProductoPanel
//     codigoGenerico: string | null
//     plu: number | null
//     precioVentaCentavos: number | null
//     precioKgCentavos: number | null
//     categoriaId: number
//     categoriaNombre: string
//     rubroId: number
//     rubroNombre: string
//     activo: boolean
//   }
//   export interface CategoriaPanel {
//     categoriaId: number
//     categoriaNombre: string
//     rubroId: number
//     rubroNombre: string
//     atajo: string | null
//     productos: ProductoPanel[]
//   }
//   export interface PanelLateral {
//     turnoId: number
//     masUsados: ProductoPanel[]
//     categorias: CategoriaPanel[]
//   }
//   export interface ProductoCodigoCaja {
//     productoId: number
//     nombre: string
//     tipo: TipoProductoPanel
//     codigoGenerico: string | null
//     plu: number | null
//     precioVentaCentavos: number | null
//     precioKgCentavos: number | null
//     rubroId: number
//     rubroNombre: string
//     categoriaNombre: string
//   }
//   export interface ClientePanel {
//     obtener(): Promise<PanelLateral>
//     consultarCodigo(codigo: string): Promise<ProductoCodigoCaja>
//   }
//   export function crearClientePanel(api: Api): ClientePanel
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClientePanel } from './panel'

const PANEL_JSON = {
  turno_id: 4,
  mas_usados: [
    {
      posicion: 1,
      producto_id: 2,
      nombre: 'Pan',
      tipo: 'PRECIO_LIBRE',
      codigo_generico: '02',
      plu: null,
      precio_venta_centavos: null,
      precio_kg_centavos: null,
      categoria_id: 4,
      categoria_nombre: 'Panadería',
      rubro_id: 3,
      rubro_nombre: 'Panadería',
      activo: true,
    },
    {
      posicion: 2,
      producto_id: 11,
      nombre: 'Jamón cocido',
      tipo: 'PESABLE',
      codigo_generico: null,
      plu: 101,
      precio_venta_centavos: null,
      precio_kg_centavos: 1_200_000,
      categoria_id: 3,
      categoria_nombre: 'Fiambrería',
      rubro_id: 2,
      rubro_nombre: 'Fiambrería',
      activo: true,
    },
    {
      posicion: 3,
      producto_id: 25,
      nombre: 'Hielo 2 kg',
      tipo: 'NORMAL',
      codigo_generico: null,
      plu: null,
      precio_venta_centavos: 100_000,
      precio_kg_centavos: null,
      categoria_id: 1,
      categoria_nombre: 'General',
      rubro_id: 1,
      rubro_nombre: 'Almacén',
      activo: true,
    },
    {
      posicion: 4,
      producto_id: 26,
      nombre: 'Salame picado fino',
      tipo: 'PESABLE',
      codigo_generico: null,
      plu: 109,
      precio_venta_centavos: null,
      precio_kg_centavos: 900_000,
      categoria_id: 3,
      categoria_nombre: 'Fiambrería',
      rubro_id: 2,
      rubro_nombre: 'Fiambrería',
      activo: false,
    },
  ],
  categorias: [
    {
      categoria_id: 3,
      categoria_nombre: 'Fiambrería',
      rubro_id: 2,
      rubro_nombre: 'Fiambrería',
      atajo: 'Alt+2',
      productos: [
        {
          producto_id: 1,
          nombre: 'Fiambres',
          tipo: 'PRECIO_LIBRE',
          codigo_generico: '01',
          plu: null,
          precio_venta_centavos: null,
          precio_kg_centavos: null,
          categoria_id: 3,
          categoria_nombre: 'Fiambrería',
          rubro_id: 2,
          rubro_nombre: 'Fiambrería',
          activo: true,
        },
        {
          producto_id: 11,
          nombre: 'Jamón cocido',
          tipo: 'PESABLE',
          codigo_generico: null,
          plu: 101,
          precio_venta_centavos: null,
          precio_kg_centavos: 1_200_000,
          categoria_id: 3,
          categoria_nombre: 'Fiambrería',
          rubro_id: 2,
          rubro_nombre: 'Fiambrería',
          activo: true,
        },
      ],
    },
    {
      categoria_id: 7,
      categoria_nombre: 'Rotisería',
      rubro_id: 1,
      rubro_nombre: 'Almacén',
      atajo: null,
      productos: [
        {
          producto_id: 31,
          nombre: 'Pollo arrollado',
          tipo: 'PESABLE',
          codigo_generico: null,
          plu: 350,
          precio_venta_centavos: null,
          precio_kg_centavos: 900_000,
          categoria_id: 7,
          categoria_nombre: 'Rotisería',
          rubro_id: 1,
          rubro_nombre: 'Almacén',
          activo: true,
        },
      ],
    },
  ],
}

function respuesta(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function fetchFalso(...respuestas: Array<Response | Error>) {
  return vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) => {
    const r = respuestas.shift()
    if (r === undefined) throw new Error('fetch falso sin respuestas')
    if (r instanceof Error) throw r
    return r
  })
}

function cliente(f: ReturnType<typeof fetchFalso>) {
  return crearClientePanel(crearApi({ fetch: f as unknown as typeof fetch }))
}

async function capturar(p: Promise<unknown>): Promise<ErrorApi> {
  try {
    await p
  } catch (e) {
    expect(e).toBeInstanceOf(ErrorApi)
    return e as ErrorApi
  }
  throw new Error('se esperaba un error')
}

// RF-28, RF-59, RF-63, HU-02: GET /api/caja/panel.
describe('panel API: GET /api/caja/panel', () => {
  it('mapea turno_id, mas_usados (con NORMAL e inactivos) y categorias (con y sin atajo)', async () => {
    const f = fetchFalso(respuesta(200, PANEL_JSON))
    const panel = await cliente(f).obtener()

    expect(f.mock.calls[0][0]).toBe('/api/caja/panel')
    expect(f.mock.calls[0][1]?.method).toBe('GET')
    expect(panel).toEqual({
      turnoId: 4,
      masUsados: [
        {
          posicion: 1,
          productoId: 2,
          nombre: 'Pan',
          tipo: 'PRECIO_LIBRE',
          codigoGenerico: '02',
          plu: null,
          precioVentaCentavos: null,
          precioKgCentavos: null,
          categoriaId: 4,
          categoriaNombre: 'Panadería',
          rubroId: 3,
          rubroNombre: 'Panadería',
          activo: true,
          fotoUrl: null,
        },
        {
          posicion: 2,
          productoId: 11,
          nombre: 'Jamón cocido',
          tipo: 'PESABLE',
          codigoGenerico: null,
          plu: 101,
          precioVentaCentavos: null,
          precioKgCentavos: 1_200_000,
          categoriaId: 3,
          categoriaNombre: 'Fiambrería',
          rubroId: 2,
          rubroNombre: 'Fiambrería',
          activo: true,
          fotoUrl: null,
        },
        {
          posicion: 3,
          productoId: 25,
          nombre: 'Hielo 2 kg',
          tipo: 'NORMAL',
          codigoGenerico: null,
          plu: null,
          precioVentaCentavos: 100_000,
          precioKgCentavos: null,
          categoriaId: 1,
          categoriaNombre: 'General',
          rubroId: 1,
          rubroNombre: 'Almacén',
          activo: true,
          fotoUrl: null,
        },
        {
          posicion: 4,
          productoId: 26,
          nombre: 'Salame picado fino',
          tipo: 'PESABLE',
          codigoGenerico: null,
          plu: 109,
          precioVentaCentavos: null,
          precioKgCentavos: 900_000,
          categoriaId: 3,
          categoriaNombre: 'Fiambrería',
          rubroId: 2,
          rubroNombre: 'Fiambrería',
          activo: false,
          fotoUrl: null,
        },
      ],
      categorias: [
        {
          categoriaId: 3,
          categoriaNombre: 'Fiambrería',
          rubroId: 2,
          rubroNombre: 'Fiambrería',
          atajo: 'Alt+2',
          productos: [
            {
              posicion: null,
              productoId: 1,
              nombre: 'Fiambres',
              tipo: 'PRECIO_LIBRE',
              codigoGenerico: '01',
              plu: null,
              precioVentaCentavos: null,
              precioKgCentavos: null,
              categoriaId: 3,
              categoriaNombre: 'Fiambrería',
              rubroId: 2,
              rubroNombre: 'Fiambrería',
              activo: true,
              fotoUrl: null,
            },
            {
              posicion: null,
              productoId: 11,
              nombre: 'Jamón cocido',
              tipo: 'PESABLE',
              codigoGenerico: null,
              plu: 101,
              precioVentaCentavos: null,
              precioKgCentavos: 1_200_000,
              categoriaId: 3,
              categoriaNombre: 'Fiambrería',
              rubroId: 2,
              rubroNombre: 'Fiambrería',
              activo: true,
              fotoUrl: null,
            },
          ],
        },
        {
          categoriaId: 7,
          categoriaNombre: 'Rotisería',
          rubroId: 1,
          rubroNombre: 'Almacén',
          atajo: null,
          productos: [
            {
              posicion: null,
              productoId: 31,
              nombre: 'Pollo arrollado',
              tipo: 'PESABLE',
              codigoGenerico: null,
              plu: 350,
              precioVentaCentavos: null,
              precioKgCentavos: 900_000,
              categoriaId: 7,
              categoriaNombre: 'Rotisería',
              rubroId: 1,
              rubroNombre: 'Almacén',
              activo: true,
              fotoUrl: null,
            },
          ],
        },
      ],
    })
  })

  it('traduce 409 sin_turno y no reintenta tras error de red', async () => {
    const fTurno = fetchFalso(respuesta(409, { error: { codigo: 'sin_turno', mensaje: 'Abrí la caja con F antes de vender.' } }))
    const errTurno = await capturar(cliente(fTurno).obtener())
    expect(errTurno.codigo).toBe('sin_turno')
    expect(errTurno.estado).toBe(409)
    expect(errTurno.message).toBe('Abrí la caja con F antes de vender.')

    const fRed = fetchFalso(new TypeError('Failed to fetch'), respuesta(200, PANEL_JSON))
    const errRed = await capturar(cliente(fRed).obtener())
    expect(errRed.codigo).toBe('sin_conexion')
    expect(fRed).toHaveBeenCalledTimes(1)
  })
})

// RF-28, RF-59, RF-63, RN-20, HU-02: GET /api/caja/ticket/codigo/{codigo}.
describe('panel API: GET /api/caja/ticket/codigo/{codigo}', () => {
  it('mapea genérico 02 y pesable PLU 101 en Fiambrería', async () => {
    const f = fetchFalso(
      respuesta(200, {
        producto: {
          producto_id: 2,
          nombre: 'Pan',
          tipo: 'PRECIO_LIBRE',
          codigo_generico: '02',
          plu: null,
          precio_venta_centavos: null,
          precio_kg_centavos: null,
          rubro_id: 3,
          rubro_nombre: 'Panadería',
          categoria_nombre: 'Panadería',
        },
      }),
      respuesta(200, {
        producto: {
          producto_id: 11,
          nombre: 'Jamón cocido',
          tipo: 'PESABLE',
          codigo_generico: null,
          plu: 101,
          precio_venta_centavos: null,
          precio_kg_centavos: 1_200_000,
          rubro_id: 2,
          rubro_nombre: 'Fiambrería',
          categoria_nombre: 'Fiambrería',
        },
      }),
    )
    const c = cliente(f)

    expect(await c.consultarCodigo('02')).toEqual({
      productoId: 2,
      nombre: 'Pan',
      tipo: 'PRECIO_LIBRE',
      codigoGenerico: '02',
      plu: null,
      precioVentaCentavos: null,
      precioKgCentavos: null,
      rubroId: 3,
      rubroNombre: 'Panadería',
      categoriaNombre: 'Panadería',
    })
    expect(f.mock.calls[0][0]).toBe('/api/caja/ticket/codigo/02')
    expect(f.mock.calls[0][1]?.method).toBe('GET')

    expect(await c.consultarCodigo(' 101 ')).toEqual({
      productoId: 11,
      nombre: 'Jamón cocido',
      tipo: 'PESABLE',
      codigoGenerico: null,
      plu: 101,
      precioVentaCentavos: null,
      precioKgCentavos: 1_200_000,
      rubroId: 2,
      rubroNombre: 'Fiambrería',
      categoriaNombre: 'Fiambrería',
    })
    expect(f.mock.calls[1][0]).toBe('/api/caja/ticket/codigo/101')
  })

  it('traduce 404 generico_no_cargado/plu_no_cargado y 409 pesable_sin_precio/sin_turno sin reintentos', async () => {
    const casos: Array<[string, number, string, string]> = [
      ['07', 404, 'generico_no_cargado', 'No hay un genérico cargado con el código 07.'],
      ['199', 404, 'plu_no_cargado', 'No hay un pesable cargado con el PLU 199.'],
      ['105', 409, 'pesable_sin_precio', 'Ese pesable no tiene precio por kilo cargado.'],
      ['101', 409, 'sin_turno', 'Abrí la caja con F antes de vender.'],
    ]
    for (const [codEntrada, estado, codigo, mensaje] of casos) {
      const f = fetchFalso(respuesta(estado, { error: { codigo, mensaje } }))
      const e = await capturar(cliente(f).consultarCodigo(codEntrada))
      expect(e.codigo).toBe(codigo)
      expect(e.estado).toBe(estado)
      expect(e.message).toBe(mensaje)
    }

    const fRed = fetchFalso(new TypeError('Failed to fetch'), respuesta(200, { producto: {} }))
    const errRed = await capturar(cliente(fRed).consultarCodigo('101'))
    expect(errRed.codigo).toBe('sin_conexion')
    expect(fRed).toHaveBeenCalledTimes(1)

    const fNoLlamar = fetchFalso(respuesta(200, { producto: {} }))
    for (const malo of ['', '   ', 'abc', '02/extra']) {
      const e = await capturar(cliente(fNoLlamar).consultarCodigo(malo))
      expect(e.codigo).toBe('datos_invalidos')
    }
    expect(fNoLlamar).not.toHaveBeenCalled()
  })
})

// RF-56, RF-63: foto_url de cada botón del panel (solo rutas propias; si no, null).
describe('panel API: foto_url de los botones', () => {
  const base = PANEL_JSON.mas_usados[0]
  function conFoto(valor: unknown): ReturnType<typeof fetchFalso> {
    return fetchFalso(respuesta(200, { ...PANEL_JSON, mas_usados: [{ ...base, foto_url: valor }], categorias: [] }))
  }

  it('acepta la ruta propia con y sin ?v=', async () => {
    const a = await cliente(conFoto('/api/productos/2/foto')).obtener()
    expect(a.masUsados[0].fotoUrl).toBe('/api/productos/2/foto')
    const b = await cliente(conFoto('/api/productos/2/foto?v=ab12')).obtener()
    expect(b.masUsados[0].fotoUrl).toBe('/api/productos/2/foto?v=ab12')
  })

  it.each([undefined, null, '', 'https://ejemplo.com/a.png', '//ejemplo.com/api/productos/2/foto', '/api/productos/x/foto', 'data:image/png;base64,AA', 7])(
    'cualquier otra cosa (%s) es null',
    async (valor) => {
      const r = await cliente(conFoto(valor)).obtener()
      expect(r.masUsados[0].fotoUrl).toBeNull()
    },
  )

  it('también en las categorías', async () => {
    const cat = { ...PANEL_JSON.categorias[0], productos: [{ ...PANEL_JSON.categorias[0].productos[0], foto_url: '/api/productos/1/foto?v=z9' }] }
    const r = await cliente(fetchFalso(respuesta(200, { ...PANEL_JSON, categorias: [cat] }))).obtener()
    expect(r.categorias[0].productos[0].fotoUrl).toBe('/api/productos/1/foto?v=z9')
  })
})
