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
//   // T-PC1-16 (RF-05, RF-06, RF-47, RF-71, RN-21, RNF-03, RNF-09, RNF-12, RNF-15):
//   export interface PagoCobroTicket {
//     id: number
//     ventaId: number
//     turnoId: number
//     medio: 'EFECTIVO' | 'FIADO'
//     montoCentavos: number
//     vueltoCentavos: number
//     estado: string
//     autorizadoPor: number | null
//     createdAt: string
//   }
//   export interface PedidoCobrar {
//     pagos: Array<{ medio: 'EFECTIVO' | 'FIADO'; montoCentavos: number; efectivoRecibidoCentavos?: number | null }>
//     imprimir?: boolean
//     pin?: string
//   }
//   export interface ResultadoCobroTicket {
//     venta: VentaTicket
//     pagos: PagoCobroTicket[]
//     vueltoCentavos: number
//     efectivoRecibidoCentavos: number
//     imprimir: boolean
//   }
//   export interface ClienteTicket {
//     obtener(): Promise<VentaTicket | null>
//     escanear(p: PedidoEscanear): Promise<VentaTicket>
//     suprimirItem(itemId: number): Promise<VentaTicket>
//     crearProductoRapido(p: PedidoProductoRapido): Promise<{ venta: VentaTicket; producto: ProductoRapidoCreado }>
//     listarCategoriasActivas(): Promise<CategoriaActiva[]>
//     agregarPesable(p: PedidoAgregarPesable): Promise<VentaTicket>
//     agregarProducto(p: PedidoAgregarProducto): Promise<VentaTicket>
//     cobrar?(p: PedidoCobrar): Promise<ResultadoCobroTicket>
//     cancelar?(motivo?: string): Promise<VentaTicket>
//   }
//   export function crearClienteTicket(api: Api): ClienteTicket
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { AVISO_COBRO_EN_CURSO, AVISO_FALTA_COBRAR, avisoReaperturaFallida, cobroHabilitado, crearClienteTicket, mapearVenta } from './ticket'
import fixtureTicketOferta from './fixtures/ticketOferta.json'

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

describe('ticket API: POST sumar (T-DIS-05 1.2)', () => {
  it('llama a /items/{id}/sumar y valida el id antes', async () => {
    const f = fetchFalso(respuesta(200, { venta: VENTA_JSON }))
    const c = cliente(f)
    expect(await c.sumarItem(1)).toEqual(VENTA_ESP)
    expect(f.mock.calls[0][0]).toBe('/api/caja/ticket/items/1/sumar')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    await expect(c.sumarItem(0)).rejects.toMatchObject({ codigo: 'datos_invalidos' })
    expect(f.mock.calls).toHaveLength(1)
  })

  it('llama a /items/{id}/quitar y valida el id antes', async () => {
    const f = fetchFalso(respuesta(200, { venta: VENTA_JSON }))
    const c = cliente(f)
    expect(await c.quitarItem(1)).toEqual(VENTA_ESP)
    expect(f.mock.calls[0][0]).toBe('/api/caja/ticket/items/1/quitar')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    await expect(c.quitarItem(0)).rejects.toMatchObject({ codigo: 'datos_invalidos' })
    expect(f.mock.calls).toHaveLength(1)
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
      respuesta(200, [{ id: 1, nombre: 'ALMACÉN', activo: true }]),
    )
    const cats = await cliente(f).listarCategoriasActivas()
    expect(f.mock.calls[0][0]).toBe('/api/categorias')
    expect(f.mock.calls[0][1]?.method).toBe('GET')
    // El rubro (rótulo del alta rápida) sale de /api/rubros.
    expect(f.mock.calls[1][0]).toBe('/api/rubros')
    expect(cats).toEqual([
      { id: 1, rubroId: 1, nombre: 'General', margenObjetivoPb: 3000, rubroNombre: 'ALMACÉN' },
      { id: 2, rubroId: 1, nombre: 'Almacén', margenObjetivoPb: 3000, rubroNombre: 'ALMACÉN' },
    ])
  })

  it('si /api/rubros falla, las categorías llegan igual con el rubro vacío', async () => {
    const f = fetchFalso(respuesta(200, [{ id: 1, rubro_id: 1, nombre: 'General', margen_objetivo_pb: 3000, activo: true }]), respuesta(500, { error: 'x' }))
    const cats = await cliente(f).listarCategoriasActivas()
    expect(cats[0].rubroNombre).toBe('')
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

// RF-05, RF-06, RF-47, RF-71, RN-21, RNF-03, RNF-09, RNF-12, RNF-15 (T-PC1-16):
// POST /api/caja/ticket/cobrar y POST /api/caja/ticket/cancelar en centavos
// enteros, errores 400/403/409 y cero reintentos offline.
describe('ticket API: cobrar y cancelar F11 (T-PC1-16)', () => {
  const VENTA_CONFIRMADA_JSON = { ...VENTA_JSON, estado: 'Confirmada', total_bruto_centavos: 495_000, total_final_centavos: 495_000 }
  const VENTA_CANCELADA_JSON = { ...VENTA_JSON, estado: 'Cancelada', motivo_cancelacion: 'Cliente desistió' }

  it('POST /api/caja/ticket/cobrar envía tramos en centavos, imprimir y pin opcional; mapea ResultadoCobroTicket', async () => {
    const f = fetchFalso(
      respuesta(200, {
        venta: VENTA_CONFIRMADA_JSON,
        pagos: [
          {
            id: 12,
            venta_id: 10,
            turno_id: 2,
            medio: 'EFECTIVO',
            monto_centavos: 495_000,
            vuelto_centavos: 5_000,
            estado: 'APROBADO',
            autorizado_por: null,
            created_at: '2026-12-05T15:00:00.000Z',
          },
        ],
        vuelto_centavos: 5_000,
        efectivo_recibido_centavos: 500_000,
        imprimir: false,
      }),
      respuesta(200, {
        venta: { ...VENTA_CONFIRMADA_JSON, total_bruto_centavos: 600_000, total_final_centavos: 600_000 },
        pagos: [
          {
            id: 13,
            venta_id: 10,
            turno_id: 2,
            medio: 'FIADO',
            monto_centavos: 600_000,
            vuelto_centavos: 0,
            estado: 'APROBADO',
            autorizado_por: 1,
            created_at: '2026-12-05T15:01:00.000Z',
          },
        ],
        vuelto_centavos: 0,
        efectivo_recibido_centavos: 0,
        imprimir: true,
      }),
    )
    const c = cliente(f)

    const res1 = await c.cobrar!({
      pagos: [{ medio: 'EFECTIVO', montoCentavos: 495_000, efectivoRecibidoCentavos: 500_000 }],
      imprimir: false,
    })
    expect(f.mock.calls[0][0]).toBe('/api/caja/ticket/cobrar')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({
      pagos: [{ medio: 'EFECTIVO', monto_centavos: 495_000, efectivo_recibido_centavos: 500_000 }],
      imprimir: false,
    })
    expect(res1.vueltoCentavos).toBe(5_000)
    expect(res1.efectivoRecibidoCentavos).toBe(500_000)
    expect(res1.imprimir).toBe(false)
    expect(res1.venta.estado).toBe('Confirmada')
    expect(res1.pagos[0]).toEqual({
      id: 12,
      ventaId: 10,
      turnoId: 2,
      medio: 'EFECTIVO',
      montoCentavos: 495_000,
      vueltoCentavos: 5_000,
      estado: 'APROBADO',
      autorizadoPor: null,
      createdAt: '2026-12-05T15:00:00.000Z',
    })

    const res2 = await c.cobrar!({
      pagos: [{ medio: 'FIADO', montoCentavos: 600_000 }],
      imprimir: true,
      pin: '7391',
    })
    expect(JSON.parse(String(f.mock.calls[1][1]?.body))).toEqual({
      pagos: [{ medio: 'FIADO', monto_centavos: 600_000 }],
      imprimir: true,
      pin: '7391',
    })
    expect(res2.imprimir).toBe(true)
    expect(res2.pagos[0].autorizadoPor).toBe(1)
  })

  it('cobrar valida localmente enteros, propaga 400/403/409 y no reintenta POST offline', async () => {
    const fNoLlamar = fetchFalso(respuesta(200, {}))
    const cNoLlamar = cliente(fNoLlamar)
    for (const malo of [
      { pagos: [] },
      { pagos: [{ medio: 'EFECTIVO' as const, montoCentavos: 0, efectivoRecibidoCentavos: 0 }] },
      { pagos: [{ medio: 'EFECTIVO' as const, montoCentavos: 100.5, efectivoRecibidoCentavos: 100 }] },
      { pagos: [{ medio: 'EFECTIVO' as const, montoCentavos: 200_000, efectivoRecibidoCentavos: 100_000 }] },
      { pagos: [{ medio: 'FIADO' as const, montoCentavos: 100_000, efectivoRecibidoCentavos: 100_000 }] },
      {
        pagos: [
          { medio: 'EFECTIVO' as const, montoCentavos: 50_000, efectivoRecibidoCentavos: 50_000 },
          { medio: 'EFECTIVO' as const, montoCentavos: 50_000, efectivoRecibidoCentavos: 50_000 },
        ],
      },
    ]) {
      const e = await capturar(cNoLlamar.cobrar!(malo))
      expect(e.codigo).toBe('datos_invalidos')
    }
    expect(fNoLlamar).not.toHaveBeenCalled()

    for (const [estado, codigo] of [
      [400, 'pin_formato'],
      [403, 'pin_incorrecto'],
      [409, 'pin_requerido'],
      [409, 'cliente_requerido'],
      [409, 'sin_turno'],
      [409, 'ticket_vacio'],
      [409, 'falta_dueno'],
      [409, 'ticket_modificado'],
    ] as const) {
      const fErr = fetchFalso(respuesta(estado, { error: { codigo, mensaje: 'Mensaje de dominio.' } }))
      const e = await capturar(
        cliente(fErr).cobrar!({ pagos: [{ medio: 'EFECTIVO', montoCentavos: 100_000, efectivoRecibidoCentavos: 100_000 }] }),
      )
      expect(e.estado).toBe(estado)
      expect(e.codigo).toBe(codigo)
    }

    const fRed = fetchFalso(new TypeError('Failed to fetch'), respuesta(200, {}))
    const eRed = await capturar(
      cliente(fRed).cobrar!({ pagos: [{ medio: 'EFECTIVO', montoCentavos: 100_000, efectivoRecibidoCentavos: 100_000 }] }),
    )
    expect(eRed.codigo).toBe('sin_conexion')
    expect(fRed).toHaveBeenCalledTimes(1)
  })

  it('POST /api/caja/ticket/cancelar envía motivo opcional, valida <= 500 chars y no reintenta offline', async () => {
    const f = fetchFalso(
      respuesta(200, { venta: null, cancelada: VENTA_CANCELADA_JSON }),
      respuesta(200, { venta: null, cancelada: { ...VENTA_JSON, estado: 'Cancelada', motivo_cancelacion: null } }),
    )
    const c = cliente(f)

    const c1 = await c.cancelar!('  Cliente desistió  ')
    expect(f.mock.calls[0][0]).toBe('/api/caja/ticket/cancelar')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({ motivo: 'Cliente desistió' })
    expect(c1.estado).toBe('Cancelada')

    const c2 = await c.cancelar!()
    expect(JSON.parse(String(f.mock.calls[1][1]?.body))).toEqual({})
    expect(c2.estado).toBe('Cancelada')

    const fNoLlamar = fetchFalso()
    const eLargo = await capturar(cliente(fNoLlamar).cancelar!('a'.repeat(501)))
    expect(eLargo.codigo).toBe('datos_invalidos')
    expect(fNoLlamar).not.toHaveBeenCalled()

    const fRed = fetchFalso(new TypeError('Failed to fetch'), respuesta(200, {}))
    const eRed = await capturar(cliente(fRed).cancelar!('Se cortó la luz'))
    expect(eRed.codigo).toBe('sin_conexion')
    expect(fRed).toHaveBeenCalledTimes(1)
  })
})

// T-PC2-07 Tanda 1. RF-06, CP-05, CP-36 @PC-2: la caja habilita Cobrar leyendo solo GET /api/caja/ticket.
//
// Contrato nuevo (frontend/src/lib/ticket.ts):
//   GET /api/caja/ticket -> { venta, pagos_parciales?: [{medio, cuenta_cobro_id, monto_centavos, pasado_manual?}],
//                             restante_centavos?: number, cobro_abierto?: boolean }   (hermanos de `venta`)
//   obtener() devuelve VentaTicket con, solo si vienen: pagosParciales?: PagoParcialCobro[],
//     restanteCentavos?: number, cobroAbierto?: boolean (sin claves extra si no vienen: el golden no cambia).
//   export function cobroHabilitado(venta: VentaTicket | null): { habilitado: boolean; montoCentavos: number }
//     - null, sin ítems o venta que no está EnCurso/EsperandoPago -> { false, 0 }
//     - EnCurso sin parciales -> { true, totalFinalCentavos }
//     - con parciales (EsperandoPago) y cobroAbierto === false y restante > 0 -> { true, restanteCentavos }
//     - con parciales y cobroAbierto === true (o restante <= 0 o ausente) -> { false, 0 }
describe('ticket API: pagos parciales y habilitación de Cobrar (T-PC2-07)', () => {
  const PARCIALES_JSON = [{ medio: 'QR', cuenta_cobro_id: 1, monto_centavos: 300_000 }]

  it('obtener mapea pagos_parciales, restante_centavos y cobro_abierto', async () => {
    const f = fetchFalso(
      respuesta(200, {
        venta: { ...VENTA_JSON, estado: 'EsperandoPago' },
        pagos_parciales: PARCIALES_JSON,
        restante_centavos: 450_000,
        cobro_abierto: false,
      }),
    )
    const v = await cliente(f).obtener()
    expect(v?.estado).toBe('EsperandoPago')
    expect(v?.pagosParciales).toEqual([{ medio: 'QR', cuentaCobroId: 1, montoCentavos: 300_000 }])
    expect(v?.restanteCentavos).toBe(450_000)
    expect(v?.cobroAbierto).toBe(false)
  })

  it('sin parciales no agrega claves nuevas', async () => {
    const v = await cliente(fetchFalso(respuesta(200, { venta: VENTA_JSON }))).obtener()
    expect(v).not.toHaveProperty('pagosParciales')
    expect(v).not.toHaveProperty('restanteCentavos')
    expect(v).not.toHaveProperty('cobroAbierto')
  })

  it('cobroHabilitado: parcial sin cobro abierto habilita por el restante (botón y Espacio)', async () => {
    const mk = async (extra: Record<string, unknown>, estado = 'EsperandoPago') =>
      (await cliente(fetchFalso(respuesta(200, { venta: { ...VENTA_JSON, estado }, ...extra }))).obtener())!
    const parcial = { pagos_parciales: PARCIALES_JSON, restante_centavos: 450_000 }

    expect(cobroHabilitado(await mk({ ...parcial, cobro_abierto: false }))).toEqual({ habilitado: true, montoCentavos: 450_000 })
    expect(cobroHabilitado(await mk({ ...parcial, cobro_abierto: true }))).toEqual({ habilitado: false, montoCentavos: 0 })
    expect(cobroHabilitado(await mk({ ...parcial, restante_centavos: 0, cobro_abierto: false }))).toEqual({ habilitado: false, montoCentavos: 0 })
    expect(cobroHabilitado(await mk({}, 'EnCurso'))).toEqual({ habilitado: true, montoCentavos: 750_000 })
    expect(cobroHabilitado(await mk({}, 'Pausada'))).toEqual({ habilitado: false, montoCentavos: 0 })
    expect(cobroHabilitado(null)).toEqual({ habilitado: false, montoCentavos: 0 })
  })

  it('cobroHabilitado: sin ítems no habilita', async () => {
    const v = (await cliente(fetchFalso(respuesta(200, { venta: { ...VENTA_JSON, items: [] } }))).obtener())!
    expect(cobroHabilitado(v)).toEqual({ habilitado: false, montoCentavos: 0 })
  })
})

describe('avisoReaperturaFallida (T-PC2-07, H6)', () => {
  it('sin venta o sin cobro abierto avisa que falta cobrar una parte', async () => {
    expect(avisoReaperturaFallida(null)).toBe(AVISO_FALTA_COBRAR)
    const v = (await cliente(fetchFalso(respuesta(200, { venta: VENTA_JSON }))).obtener())!
    expect(avisoReaperturaFallida(v)).toBe(AVISO_FALTA_COBRAR)
  })
  it('con un pago parcial en curso avisa del cobro en curso', async () => {
    const v = (await cliente(fetchFalso(respuesta(200, { venta: VENTA_JSON }))).obtener())!
    const conParcial = { ...v, pagosParciales: [{ pasadoManual: false }] } as unknown as typeof v
    expect(avisoReaperturaFallida(conParcial)).toBe(AVISO_COBRO_EN_CURSO)
  })
})

// RF-84 RN-25 CP-26 @PC-5 HU-11 «La oferta se aplica en caja» (T-PC5-01, tanda 3): el ítem del ticket trae `oferta_id` y el
// ajuste de la oferta trae el mismo `oferta_id` más `item_ajustado_id`. Fixture con la forma real del backend
// (`TestEscenarioOfertaSeAplicaEnCaja`, `ventaHTTP`): 2 yogures de $1.900 con ajuste de −$300, total $3.500.
describe('mapearVenta con ofertas (T-PC5-01 tanda 3)', () => {
  const venta = mapearVenta(fixtureTicketOferta.venta as unknown as Parameters<typeof mapearVenta>[0])
  const item = (id: number) => venta.items.find((i) => i.id === id)

  // CP-26 RF-84
  it('mapea ofertaId en la línea y en su ajuste, y el importe del ajuste en centavos', () => {
    expect(item(1)?.ofertaId).toBe(9)
    expect(item(2)?.ofertaId).toBe(9)
    expect(item(2)?.tipo).toBe('AJUSTE')
    expect(item(2)?.itemAjustadoId).toBe(1)
    expect(item(2)?.importeCentavos).toBe(-30_000)
    expect(venta.totalFinalCentavos).toBe(350_000)
    expect(venta.ajustesCentavos).toBe(-30_000)
  })

  // RF-84: un ítem sin oferta no inventa ofertaId
  it('un ítem sin oferta queda sin ofertaId', () => {
    expect(item(3)?.ofertaId ?? null).toBeNull()
  })

  // AD-8: el ajuste de oferta anulado (cantidad 0) no sale entre los ítems que se dibujan; si el mapeo lo conserva, lo
  // saca ordenarTicket (lineaTicket.test.ts). Acá se afirma que el vivo y el anulado se distinguen por la cantidad.
  it('el ajuste anulado trae cantidad 0 y se distingue del vivo', () => {
    expect(item(4)?.cantidadMilesimas ?? 0).toBe(0)
    expect(item(2)?.cantidadMilesimas).toBeGreaterThan(0)
  })
})
