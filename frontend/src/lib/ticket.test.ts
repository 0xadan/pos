// RF-01 (registro de ventas y alta mínima), RF-05 (ticket en curso), RF-20
// (sin_turno), RF-68 (unidades y último ítem), RN-20 (códigos), RN-21
// (Supr), CP-01, CP-02 y RNF-12 (enteros en centavos y milésimas): cliente de
// la API del ticket de caja (plan T-PC1-10). Un error de red no reintenta
// POST. fetch falso, sin red ni DOM.
//
// Contrato que asumen estas pruebas (frontend/src/lib/ticket.ts):
//
//   export type TipoItem = 'PRODUCTO' | 'GENERICO' | 'PESABLE' | 'AJUSTE' | 'SENA' | 'ENVASE'
//   export type OrigenCodigo = 'lector' | 'teclado'
//   export interface ItemTicket {
//     id: number
//     productoId: number | null
//     tipo: TipoItem
//     descripcion: string
//     cantidadMilesimas: number
//     unidadesPorPack: number
//     precioUnitarioCentavos: number
//     importeCentavos: number
//   }
//   export interface VentaTicket {
//     id: number
//     numeroTicket: number
//     turnoId: number
//     estado: string
//     fechaHora: string
//     totalBrutoCentavos: number
//     ajustesCentavos: number
//     totalFinalCentavos: number
//     unidades: number
//     ultimoItemId: number | null
//     items: ItemTicket[]
//   }
//   export interface ProductoRapidoCreado {
//     id: number
//     nombre: string
//     marca: string | null
//     categoriaId: number
//     precioVentaCentavos: number
//     costoCentavos: number
//     costoReal: boolean
//     codigo: string
//   }
//   export interface CategoriaActiva {
//     id: number
//     rubroId: number
//     nombre: string
//     margenObjetivoPb: number
//   }
//   export interface PedidoEscanear {
//     codigo: string
//     origen: OrigenCodigo
//     multiplicador?: number
//     importeCentavos?: number | null
//   }
//   export interface PedidoProductoRapido {
//     codigo: string
//     nombre: string
//     precioVentaCentavos: number
//     categoriaId: number
//     marca?: string | null
//     costoCentavos?: number
//     multiplicador?: number
//   }
//   export interface PedidoAgregarPesable {
//     productoId: number
//     gramosMilesimas?: number
//     importeCentavos?: number
//   }
//   export interface PedidoAgregarProducto {
//     productoId: number
//     multiplicador?: number
//   }
//   export interface ClienteTicket {
//     obtener(): Promise<VentaTicket | null>
//     escanear(p: PedidoEscanear): Promise<VentaTicket>
//     suprimirItem(itemId: number): Promise<VentaTicket>
//     crearProductoRapido(p: PedidoProductoRapido): Promise<{ venta: VentaTicket; producto: ProductoRapidoCreado }>
//     listarCategoriasActivas(): Promise<CategoriaActiva[]>
//     agregarPesable(p: PedidoAgregarPesable): Promise<VentaTicket>
//     agregarProducto(p: PedidoAgregarProducto): Promise<VentaTicket>
//   }
//   export function crearClienteTicket(api: Api): ClienteTicket
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteTicket } from './ticket'

const VENTA_JSON = {
  id: 10,
  numero_ticket: 1,
  turno_id: 2,
  estado: 'EnCurso',
  fecha_hora: '2026-12-02T00:30:00.000Z',
  total_bruto_centavos: 750_000,
  ajustes_centavos: 0,
  total_final_centavos: 750_000,
  unidades: 5,
  ultimo_item_id: 1,
  items: [
    {
      id: 1,
      producto_id: 7,
      tipo: 'PRODUCTO',
      descripcion: 'Coca-Cola 2.25L',
      cantidad_milesimas: 4000,
      unidades_por_pack: 1,
      precio_unitario_centavos: 150_000,
      importe_centavos: 600_000,
    },
    {
      id: 2,
      producto_id: 2,
      tipo: 'GENERICO',
      descripcion: 'Pan',
      cantidad_milesimas: 1000,
      unidades_por_pack: 1,
      precio_unitario_centavos: 150_000,
      importe_centavos: 150_000,
    },
  ],
}

const VENTA_ESP = {
  id: 10,
  numeroTicket: 1,
  turnoId: 2,
  estado: 'EnCurso',
  fechaHora: '2026-12-02T00:30:00.000Z',
  totalBrutoCentavos: 750_000,
  ajustesCentavos: 0,
  totalFinalCentavos: 750_000,
  unidades: 5,
  ultimoItemId: 1,
  items: [
    {
      id: 1,
      productoId: 7,
      tipo: 'PRODUCTO',
      descripcion: 'Coca-Cola 2.25L',
      cantidadMilesimas: 4000,
      unidadesPorPack: 1,
      precioUnitarioCentavos: 150_000,
      importeCentavos: 600_000,
    },
    {
      id: 2,
      productoId: 2,
      tipo: 'GENERICO',
      descripcion: 'Pan',
      cantidadMilesimas: 1000,
      unidadesPorPack: 1,
      precioUnitarioCentavos: 150_000,
      importeCentavos: 150_000,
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
  return crearClienteTicket(crearApi({ fetch: f as unknown as typeof fetch }))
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

describe('ticket API: GET /api/caja/ticket nulo y activo', () => {
  it('mapea {venta: null} y venta activa con *_centavos, *_milesimas, unidades y ultimo_item_id', async () => {
    const f = fetchFalso(respuesta(200, { venta: null }), respuesta(200, { venta: VENTA_JSON }))
    const c = cliente(f)

    expect(await c.obtener()).toBeNull()
    expect(f.mock.calls[0][0]).toBe('/api/caja/ticket')
    expect(f.mock.calls[0][1]?.method).toBe('GET')

    expect(await c.obtener()).toEqual(VENTA_ESP)
  })
})

describe('ticket API: POST escanear, supr y producto-rapido', () => {
  it('envía payloads JSON enteros y valida antes de llamar', async () => {
    const prodJSON = {
      id: 9,
      nombre: 'Alfajor Jorgito',
      marca: 'Jorgito',
      categoria_id: 1,
      precio_venta_centavos: 80_000,
      costo_centavos: 50_000,
      costo_real: true,
      codigo: '7799999000011',
    }
    const f = fetchFalso(
      respuesta(200, { venta: VENTA_JSON }),
      respuesta(200, { venta: VENTA_JSON }),
      respuesta(201, { venta: VENTA_JSON, producto: prodJSON }),
    )
    const c = cliente(f)

    const v1 = await c.escanear({ codigo: '7790895000997', origen: 'teclado', multiplicador: 3 })
    expect(v1).toEqual(VENTA_ESP)
    expect(f.mock.calls[0][0]).toBe('/api/caja/ticket/escanear')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({
      codigo: '7790895000997',
      origen: 'teclado',
      multiplicador: 3,
      importe_centavos: null,
    })

    const v2 = await c.suprimirItem(1)
    expect(v2).toEqual(VENTA_ESP)
    expect(f.mock.calls[1][0]).toBe('/api/caja/ticket/items/1/supr')
    expect(f.mock.calls[1][1]?.method).toBe('POST')

    const res = await c.crearProductoRapido({
      codigo: '7799999000011',
      nombre: 'Alfajor Jorgito',
      precioVentaCentavos: 80_000,
      categoriaId: 1,
      marca: 'Jorgito',
      costoCentavos: 50_000,
      multiplicador: 2,
    })
    expect(res.venta).toEqual(VENTA_ESP)
    expect(res.producto).toEqual({
      id: 9,
      nombre: 'Alfajor Jorgito',
      marca: 'Jorgito',
      categoriaId: 1,
      precioVentaCentavos: 80_000,
      costoCentavos: 50_000,
      costoReal: true,
      codigo: '7799999000011',
    })
    expect(f.mock.calls[2][0]).toBe('/api/caja/ticket/producto-rapido')
    expect(JSON.parse(String(f.mock.calls[2][1]?.body))).toEqual({
      codigo: '7799999000011',
      nombre: 'Alfajor Jorgito',
      precio_venta_centavos: 80_000,
      categoria_id: 1,
      marca: 'Jorgito',
      costo_centavos: 50_000,
      multiplicador: 2,
    })
  })

  it('traduce 404, 409 y 400 a ErrorApi y no reintenta POST tras error de red', async () => {
    const casos: Array<[number, string, string]> = [
      [404, 'codigo_inexistente', 'Ese código no existe.'],
      [409, 'sin_turno', 'Abrí la caja con F antes de vender.'],
      [409, 'no_disponible', 'Los pesables llegan en la próxima versión.'],
      [400, 'datos_invalidos', 'Ingresá un importe válido.'],
    ]
    for (const [estado, codigo, mensaje] of casos) {
      const f = fetchFalso(respuesta(estado, { error: { codigo, mensaje } }))
      const e = await capturar(cliente(f).escanear({ codigo: '7799999000011', origen: 'lector' }))
      expect(e.codigo).toBe(codigo)
      expect(e.message).toBe(mensaje)
      expect(e.estado).toBe(estado)
    }

    const fRed = fetchFalso(new TypeError('Failed to fetch'), respuesta(200, { venta: VENTA_JSON }))
    const errRed = await capturar(cliente(fRed).escanear({ codigo: '7790895000997', origen: 'lector' }))
    expect(errRed.codigo).toBe('sin_conexion')
    expect(fRed).toHaveBeenCalledTimes(1)

    // Rechaza importes/multiplicadores no enteros sin enviar nada.
    const fNoLlamar = fetchFalso(respuesta(200, { venta: VENTA_JSON }))
    await expect(
      cliente(fNoLlamar).crearProductoRapido({
        codigo: '7799999000011',
        nombre: 'X',
        precioVentaCentavos: 100.5,
        categoriaId: 1,
      }),
    ).rejects.toThrow()
    expect(fNoLlamar).not.toHaveBeenCalled()
  })
})

describe('ticket API: listarCategoriasActivas', () => {
  it('consulta /api/categorias y devuelve categorías activas para preseleccionar General', async () => {
    const f = fetchFalso(
      respuesta(200, [
        { id: 1, rubro_id: 1, nombre: 'General', margen_objetivo_pb: 3000, activo: true, created_at: '2026-12-01T00:00:00.000Z', updated_at: '2026-12-01T00:00:00.000Z', deleted_at: null },
        { id: 2, rubro_id: 1, nombre: 'Almacén', margen_objetivo_pb: 3000, activo: true, created_at: '2026-12-01T00:00:00.000Z', updated_at: '2026-12-01T00:00:00.000Z', deleted_at: null },
      ]),
    )
    const cats = await cliente(f).listarCategoriasActivas()
    expect(f.mock.calls[0][0]).toBe('/api/categorias')
    expect(f.mock.calls[0][1]?.method).toBe('GET')
    expect(cats).toEqual([
      { id: 1, rubroId: 1, nombre: 'General', margenObjetivoPb: 3000 },
      { id: 2, rubroId: 1, nombre: 'Almacén', margenObjetivoPb: 3000 },
    ])
  })
})

// RF-29, RF-60, RF-63, RF-68, RN-06, RNF-12, HU-02, CP-40:
// POST /api/caja/ticket/pesables por gramos o por importe sin recálculo ni reintentos.
describe('ticket API: agregarPesable', () => {
  const VENTA_PESABLE_GRAMOS = {
    ...VENTA_JSON,
    total_bruto_centavos: 300_000,
    total_final_centavos: 300_000,
    unidades: 1,
    ultimo_item_id: 5,
    items: [
      {
        id: 5,
        producto_id: 11,
        tipo: 'PESABLE' as const,
        descripcion: 'Jamón cocido',
        cantidad_milesimas: 250,
        unidades_por_pack: 1,
        precio_unitario_centavos: 1_200_000,
        importe_centavos: 300_000,
      },
    ],
  }

  const VENTA_PESABLE_CP40 = {
    ...VENTA_JSON,
    total_bruto_centavos: 100_000,
    total_final_centavos: 100_000,
    unidades: 1,
    ultimo_item_id: 6,
    items: [
      {
        id: 6,
        producto_id: 11,
        tipo: 'PESABLE' as const,
        descripcion: 'Jamón cocido',
        cantidad_milesimas: 83,
        unidades_por_pack: 1,
        precio_unitario_centavos: 1_200_000,
        importe_centavos: 100_000,
      },
    ],
  }

  it('envía solo gramos_milesimas o solo importe_centavos (CP-40) y mapea la venta', async () => {
    const f = fetchFalso(
      respuesta(200, { venta: VENTA_PESABLE_GRAMOS }),
      respuesta(200, { venta: VENTA_PESABLE_CP40 }),
    )
    const c = cliente(f)

    const vGramos = await c.agregarPesable({ productoId: 11, gramosMilesimas: 250 })
    expect(f.mock.calls[0][0]).toBe('/api/caja/ticket/pesables')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    const body1 = JSON.parse(String(f.mock.calls[0][1]?.body))
    expect(body1).toEqual({ producto_id: 11, gramos_milesimas: 250 })
    expect('importe_centavos' in body1).toBe(false)
    expect(vGramos.items[0]).toMatchObject({
      id: 5,
      productoId: 11,
      tipo: 'PESABLE',
      cantidadMilesimas: 250,
      precioUnitarioCentavos: 1_200_000,
      importeCentavos: 300_000,
    })

    const vCP40 = await c.agregarPesable({ productoId: 11, importeCentavos: 100_000 })
    expect(f.mock.calls[1][0]).toBe('/api/caja/ticket/pesables')
    const body2 = JSON.parse(String(f.mock.calls[1][1]?.body))
    expect(body2).toEqual({ producto_id: 11, importe_centavos: 100_000 })
    expect('gramos_milesimas' in body2).toBe(false)
    expect(vCP40.items[0]).toMatchObject({
      id: 6,
      tipo: 'PESABLE',
      cantidadMilesimas: 83,
      importeCentavos: 100_000,
    })
  })

  it('exige enteros estrictos y exactamente un campo antes de llamar a fetch; no reintenta POST', async () => {
    const fNoLlamar = fetchFalso(respuesta(200, { venta: VENTA_PESABLE_GRAMOS }))
    const cNoLlamar = cliente(fNoLlamar)

    const invalidos = [
      { productoId: 11 },
      { productoId: 11, gramosMilesimas: 250, importeCentavos: 300_000 },
      { productoId: 0, gramosMilesimas: 250 },
      { productoId: 1.5, gramosMilesimas: 250 },
      { productoId: 11, gramosMilesimas: 0 },
      { productoId: 11, gramosMilesimas: -10 },
      { productoId: 11, gramosMilesimas: 1_000_001 },
      { productoId: 11, gramosMilesimas: 250.5 },
      { productoId: 11, gramosMilesimas: Number.NaN },
      { productoId: 11, importeCentavos: 0 },
      { productoId: 11, importeCentavos: -100 },
      { productoId: 11, importeCentavos: 10_000_000_001 },
      { productoId: 11, importeCentavos: 100.5 },
      { productoId: 11, importeCentavos: Number.NaN },
    ]
    for (const p of invalidos) {
      const err = await capturar(cNoLlamar.agregarPesable(p))
      expect(err.codigo).toBe('datos_invalidos')
    }
    expect(fNoLlamar).not.toHaveBeenCalled()

    const fError = fetchFalso(
      respuesta(409, { error: { codigo: 'pesable_sin_precio', mensaje: 'Ese pesable no tiene precio por kilo cargado.' } }),
    )
    const errApi = await capturar(cliente(fError).agregarPesable({ productoId: 11, gramosMilesimas: 250 }))
    expect(errApi.codigo).toBe('pesable_sin_precio')
    expect(errApi.estado).toBe(409)

    const fRed = fetchFalso(new TypeError('Failed to fetch'), respuesta(200, { venta: VENTA_PESABLE_GRAMOS }))
    const errRed = await capturar(cliente(fRed).agregarPesable({ productoId: 11, gramosMilesimas: 250 }))
    expect(errRed.codigo).toBe('sin_conexion')
    expect(fRed).toHaveBeenCalledTimes(1)
  })
})

// RF-01, RF-60, RF-63, RF-68, RNF-12: POST /api/caja/ticket/productos para
// NORMAL sin código desde Más usados, con multiplicador y sin reintentos.
describe('ticket API: agregarProducto', () => {
  it('envía producto_id y multiplicador entero (default 1) y mapea la venta', async () => {
    const f = fetchFalso(respuesta(200, { venta: VENTA_JSON }), respuesta(200, { venta: VENTA_JSON }))
    const c = cliente(f)

    expect(await c.agregarProducto({ productoId: 25 })).toEqual(VENTA_ESP)
    expect(f.mock.calls[0][0]).toBe('/api/caja/ticket/productos')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({ producto_id: 25, multiplicador: 1 })

    expect(await c.agregarProducto({ productoId: 25, multiplicador: 3 })).toEqual(VENTA_ESP)
    expect(JSON.parse(String(f.mock.calls[1][1]?.body))).toEqual({ producto_id: 25, multiplicador: 3 })
  })

  it('rechaza valores no enteros o fuera de rango sin llamar y no reintenta POST', async () => {
    const fNoLlamar = fetchFalso(respuesta(200, { venta: VENTA_JSON }))
    const cNoLlamar = cliente(fNoLlamar)

    for (const p of [
      { productoId: 0 },
      { productoId: -1 },
      { productoId: 2.5 },
      { productoId: 25, multiplicador: 0 },
      { productoId: 25, multiplicador: -2 },
      { productoId: 25, multiplicador: 1001 },
      { productoId: 25, multiplicador: 1.5 },
    ]) {
      const err = await capturar(cNoLlamar.agregarProducto(p))
      expect(err.codigo).toBe('datos_invalidos')
    }
    expect(fNoLlamar).not.toHaveBeenCalled()

    const fRed = fetchFalso(new TypeError('Failed to fetch'), respuesta(200, { venta: VENTA_JSON }))
    const errRed = await capturar(cliente(fRed).agregarProducto({ productoId: 25, multiplicador: 2 }))
    expect(errRed.codigo).toBe('sin_conexion')
    expect(fRed).toHaveBeenCalledTimes(1)
  })
})
