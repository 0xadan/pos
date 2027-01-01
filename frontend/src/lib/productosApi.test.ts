// RF-12 RF-13 CP-13 @PC-1 HU-06: cliente HTTP de la pantalla #/productos
// (lista con filtros, ABM, códigos, historial, rubros/categorías, aumento
// masivo y precio sugerido). Enteros *_centavos / *_pb. Plan T-PC1-20, tanda C.
//
// Contrato que asumen estas pruebas (frontend/src/lib/productosApi.ts):
//
//   export type TipoProducto = 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'
//   export interface Producto {
//     id; referencia: string | null; nombre; marca: string | null; categoriaId; proveedorId: number | null
//     tipo: TipoProducto; codigoGenerico: string | null; plu: number | null; costoCentavos; costoReal: boolean
//     precioVentaCentavos: number | null; precioKgCentavos: number | null; margenEstimadoPb: number | null
//     precioActualizadoEn: string; activo: boolean; createdAt; updatedAt; deletedAt: string | null
//   }
//   export type DatosProducto = Omit<Producto, 'id'|'costoReal'|'precioActualizadoEn'|'activo'|'createdAt'|'updatedAt'|'deletedAt'>
//   export interface FiltroProductos {
//     texto?: string; categoriaId?: number | null; rubroId?: number | null; marca?: string
//     proveedorId?: number | null; incluirBajas?: boolean
//   }
//   export interface CodigoBarra { codigo; productoId; unidadesPorPack; precioPackCentavos: number | null; createdAt; updatedAt }
//   export interface CambioPrecio { id; productoId; usuarioId; campo: 'PRECIO'|'PRECIO_KG'|'COSTO'
//     valorAnteriorCentavos: number | null; valorNuevoCentavos: number | null; origen: string; fechaHora: string }
//   export interface Rubro { id; nombre; activo }
//   export interface Categoria { id; rubroId; nombre; margenObjetivoPb; activo }
//   export interface VistaAumento { filas: FilaAumento[]; packsConPrecio; multiploCentavos; huella: string }
//   export interface PrecioSugerido { precioCentavos; margenPb; multiploCentavos }
//   export function crearClienteProductos(api: Api): {
//     listar(f?: FiltroProductos): Promise<Producto[]>     // GET /api/productos?texto&categoria_id&rubro_id&marca&proveedor_id&incluir_bajas (solo los dados)
//     ver(id): Promise<Producto>; crear(d: DatosProducto): Promise<Producto>; modificar(id, d): Promise<Producto>
//     baja(id): Promise<void>; reactivar(id): Promise<void>
//     historial(id): Promise<CambioPrecio[]>
//     codigos(id): Promise<CodigoBarra[]>                   // GET /api/productos/{id}/codigos
//     agregarCodigo(id, c: { codigo; unidadesPorPack; precioPackCentavos: number | null }): Promise<CodigoBarra>
//     quitarCodigo(codigo: string): Promise<void>           // DELETE /api/codigos/{codigo}
//     listarRubros(): Promise<Rubro[]>; listarCategorias(): Promise<Categoria[]>
//     previsualizarAumento(p: PedidoAumento): Promise<VistaAumento>       // cuerpo = cuerpoAumento(p)
//     aplicarAumento(p: PedidoAumento, huella: string): Promise<{ cambiados: number }>
//     precioSugerido(costoCentavos: number, categoriaId: number): Promise<PrecioSugerido>
//   }
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import type { PedidoAumento } from './aumento'
import { crearClienteProductos, type DatosProducto } from './productosApi'

function respuesta(estado: number, cuerpo: unknown): Response {
  if (estado === 204) return new Response(null, { status: 204 })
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

function productos(f: ReturnType<typeof fetchFalso>) {
  return crearClienteProductos(crearApi({ fetch: f as unknown as typeof fetch }))
}

function llamada(f: ReturnType<typeof fetchFalso>, i: number) {
  const [url, init] = f.mock.calls[i]
  return { url: String(url), metodo: init?.method, cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) }
}

function consulta(url: string): Record<string, string> {
  const u = new URL(url, 'http://local')
  expect(u.pathname).toBe('/api/productos')
  return Object.fromEntries(u.searchParams.entries())
}

const PRODUCTO_JSON = {
  id: 12,
  referencia: null,
  nombre: 'Galletitas de agua 300 g',
  marca: 'Marca Ejemplo',
  categoria_id: 3,
  proveedor_id: null,
  tipo: 'NORMAL',
  codigo_generico: null,
  plu: null,
  costo_centavos: 80_000,
  costo_real: true,
  precio_venta_centavos: 120_000,
  precio_kg_centavos: null,
  margen_estimado_pb: null,
  precio_actualizado_en: '2026-12-06T13:00:00.000Z',
  activo: true,
  created_at: '2026-12-06T13:00:00.000Z',
  updated_at: '2026-12-06T13:00:00.000Z',
  deleted_at: null,
  foto_url: null,
}

const PRODUCTO = {
  id: 12,
  referencia: null,
  nombre: 'Galletitas de agua 300 g',
  marca: 'Marca Ejemplo',
  categoriaId: 3,
  proveedorId: null,
  tipo: 'NORMAL',
  codigoGenerico: null,
  plu: null,
  costoCentavos: 80_000,
  costoReal: true,
  costoNetoCentavos: null,
  costoImpuestosIds: [],
  precioVentaCentavos: 120_000,
  precioKgCentavos: null,
  margenEstimadoPb: null,
  precioActualizadoEn: '2026-12-06T13:00:00.000Z',
  activo: true,
  createdAt: '2026-12-06T13:00:00.000Z',
  updatedAt: '2026-12-06T13:00:00.000Z',
  deletedAt: null,
  fotoUrl: null,
  contenidoMilesimas: null,
  unidadContenido: null,
  controlaStock: false,
  controlaStockEfectivo: false,
  stockMilesimas: null,
  venceEl: null,
}

const DATOS: DatosProducto = {
  referencia: null,
  nombre: 'Galletitas de agua 300 g',
  marca: 'Marca Ejemplo',
  categoriaId: 3,
  proveedorId: null,
  tipo: 'NORMAL',
  codigoGenerico: null,
  plu: null,
  costoCentavos: 80_000,
  precioVentaCentavos: 120_000,
  precioKgCentavos: null,
  margenEstimadoPb: null,
  contenidoMilesimas: null,
  unidadContenido: null,
}

const BEBIDAS_10: PedidoAumento = {
  filtro: { categoriaId: 3, rubroId: null, marca: '', proveedorId: null },
  tipo: 'PORCENTAJE',
  valorPb: 1_000,
  valorCentavos: 0,
}

describe('productosApi: lista con filtros nuevos (RF-12, RF-13)', () => {
  it('sin filtro pide /api/productos a secas y mapea a camelCase', async () => {
    const f = fetchFalso(respuesta(200, [PRODUCTO_JSON]))
    const ps = await productos(f).listar()
    expect(llamada(f, 0)).toEqual({ url: '/api/productos', metodo: 'GET', cuerpo: undefined })
    expect(ps).toEqual([PRODUCTO])
  })
  it('trae el origen del último cambio de precio (U-014)', async () => {
    const f = fetchFalso(respuesta(200, [{ ...PRODUCTO_JSON, precio_origen: 'IMPORTACION' }, { ...PRODUCTO_JSON, precio_origen: null }]))
    expect((await productos(f).listar()).map((p) => p.precioOrigen)).toEqual(['IMPORTACION', null])
  })

  it('manda texto, rubro_id, marca, proveedor_id, categoria_id e incluir_bajas, codificados', async () => {
    const f = fetchFalso(respuesta(200, []))
    await productos(f).listar({
      texto: ' galletitas & agua ',
      categoriaId: 3,
      rubroId: 1,
      marca: 'Marca Ejemplo',
      proveedorId: 2,
      incluirBajas: true,
    })
    expect(consulta(llamada(f, 0).url)).toEqual({
      texto: 'galletitas & agua',
      categoria_id: '3',
      rubro_id: '1',
      marca: 'Marca Ejemplo',
      proveedor_id: '2',
      incluir_bajas: 'true',
    })
  })

  // RF-87, T-DIS-20: el buscador de Productos manda `buscar` (motor de la caja) junto con los filtros y la página.
  it('manda buscar, sin espacios a los costados, con los filtros y desde_id; el total no lleva desde_id', async () => {
    const f = fetchFalso(respuesta(200, []), respuesta(200, { total: 2 }))
    const c = productos(f)
    await c.listar({ buscar: ' yrba ', proveedorId: 2, incluirBajas: true, tipo: 'PESABLE', desdeId: 7 })
    expect(consulta(llamada(f, 0).url)).toEqual({ buscar: 'yrba', proveedor_id: '2', incluir_bajas: 'true', tipo: 'PESABLE', desde_id: '7' })
    expect(await c.contar?.({ buscar: 'yrba', desdeId: 7 })).toBe(2)
    expect(llamada(f, 1).url).toBe('/api/productos/total?buscar=yrba')
  })

  it('omite los filtros vacíos o nulos', async () => {
    const f = fetchFalso(respuesta(200, []))
    await productos(f).listar({ texto: '   ', buscar: ' ', categoriaId: null, rubroId: 1, marca: '', proveedorId: null, incluirBajas: false })
    expect(consulta(llamada(f, 0).url)).toEqual({ rubro_id: '1' })
  })

  it('respuesta que no es una lista → ErrorApi', async () => {
    const f = fetchFalso(respuesta(200, { productos: [] }))
    await expect(productos(f).listar()).rejects.toBeInstanceOf(ErrorApi)
  })

  // T-DIS-06 carril A: la lista trae hasta 500 por pedido (página siguiente con desde_id); el contador va por
  // /api/productos/total con los mismos filtros y sin desde_id.
  it('página siguiente con desde_id y tipo', async () => {
    const f = fetchFalso(respuesta(200, []))
    await productos(f).listar({ tipo: 'PESABLE', desdeId: 500 })
    expect(consulta(llamada(f, 0).url)).toEqual({ tipo: 'PESABLE', desde_id: '500' })
  })

  it('contar: /api/productos/total sin desde_id', async () => {
    const f = fetchFalso(respuesta(200, { total: 4012 }))
    expect(await productos(f).contar!({ incluirBajas: true, desdeId: 9 })).toBe(4012)
    expect(llamada(f, 0).url.split('?')[0]).toBe('/api/productos/total')
    expect(Object.fromEntries(new URL(llamada(f, 0).url, 'http://local').searchParams)).toEqual({ incluir_bajas: 'true' })
  })
})

describe('productosApi: ABM, historial y códigos (RF-12, CP-13)', () => {
  it('CP-13: crear manda el cuerpo completo (opcionales en null) en centavos', async () => {
    const f = fetchFalso(respuesta(201, PRODUCTO_JSON))
    const p = await productos(f).crear(DATOS)
    expect(llamada(f, 0)).toEqual({
      url: '/api/productos',
      metodo: 'POST',
      cuerpo: {
        referencia: null,
        nombre: 'Galletitas de agua 300 g',
        marca: 'Marca Ejemplo',
        categoria_id: 3,
        proveedor_id: null,
        tipo: 'NORMAL',
        codigo_generico: null,
        plu: null,
        costo_centavos: 80_000,
        precio_venta_centavos: 120_000,
        precio_kg_centavos: null,
        margen_estimado_pb: null,
        contenido_milesimas: null,
        unidad_contenido: null,
      },
    })
    expect(p).toEqual(PRODUCTO)
  })

  // RF-16, ADR 0068 (T-PC6-18): contenido neto (1 = 1 g o 1 ml) en el mapeo y en el cuerpo.
  it('RF-16: mapea el contenido neto y lo manda en POST y PUT', async () => {
    const f = fetchFalso(
      respuesta(200, { ...PRODUCTO_JSON, contenido_milesimas: 400, unidad_contenido: 'G' }),
      respuesta(200, { ...PRODUCTO_JSON, contenido_milesimas: 2250, unidad_contenido: 'ML' }),
      respuesta(200, PRODUCTO_JSON),
    )
    const c = productos(f)
    const p = await c.ver(12)
    expect(p.contenidoMilesimas).toBe(400)
    expect(p.unidadContenido).toBe('G')
    const m = await c.modificar(12, { ...DATOS, contenidoMilesimas: 2250, unidadContenido: 'ML' })
    expect(llamada(f, 1).cuerpo).toMatchObject({ contenido_milesimas: 2250, unidad_contenido: 'ML' })
    expect(m.unidadContenido).toBe('ML')
    // Sin las claves (backend viejo o Cajero): null/null.
    expect((await c.ver(12)).contenidoMilesimas).toBeNull()
  })

  it('RF-16: una unidad que no es G ni ML es una respuesta inválida', async () => {
    const f = fetchFalso(respuesta(200, { ...PRODUCTO_JSON, contenido_milesimas: 5, unidad_contenido: 'KG' }))
    await expect(productos(f).ver(12)).rejects.toBeInstanceOf(ErrorApi)
  })

  it('ver, modificar, baja y reactivar usan sus rutas', async () => {
    const f = fetchFalso(
      respuesta(200, PRODUCTO_JSON),
      respuesta(200, { ...PRODUCTO_JSON, precio_venta_centavos: 130_000 }),
      respuesta(204, null),
      respuesta(204, null),
    )
    const c = productos(f)
    await c.ver(12)
    const mod = await c.modificar(12, { ...DATOS, precioVentaCentavos: 130_000 })
    await c.baja(12)
    await c.reactivar(12)
    expect(llamada(f, 0)).toMatchObject({ url: '/api/productos/12', metodo: 'GET' })
    expect(llamada(f, 1)).toMatchObject({ url: '/api/productos/12', metodo: 'PUT' })
    expect(llamada(f, 1).cuerpo.precio_venta_centavos).toBe(130_000)
    expect(mod.precioVentaCentavos).toBe(130_000)
    expect(llamada(f, 2)).toMatchObject({ url: '/api/productos/12/baja', metodo: 'POST' })
    expect(llamada(f, 3)).toMatchObject({ url: '/api/productos/12/reactivar', metodo: 'POST' })
  })

  it('historial de precios', async () => {
    const f = fetchFalso(
      respuesta(200, [
        {
          id: 5,
          producto_id: 12,
          usuario_id: 1,
          campo: 'PRECIO',
          valor_anterior_centavos: 120_000,
          valor_nuevo_centavos: 132_000,
          origen: 'AUMENTO_MASIVO',
          fecha_hora: '2026-12-06T14:00:00.000Z',
        },
      ]),
    )
    const hs = await productos(f).historial(12)
    expect(llamada(f, 0)).toMatchObject({ url: '/api/productos/12/historial', metodo: 'GET' })
    expect(hs).toEqual([
      {
        id: 5,
        productoId: 12,
        usuarioId: 1,
        campo: 'PRECIO',
        valorAnteriorCentavos: 120_000,
        valorNuevoCentavos: 132_000,
        origen: 'AUMENTO_MASIVO',
        fechaHora: '2026-12-06T14:00:00.000Z',
      },
    ])
  })

  it('códigos: listar, agregar y quitar (código codificado en la ruta)', async () => {
    const COD = {
      codigo: '7790000000010',
      producto_id: 12,
      unidades_por_pack: 1,
      precio_pack_centavos: null,
      created_at: '2026-12-06T13:00:00.000Z',
      updated_at: '2026-12-06T13:00:00.000Z',
    }
    const f = fetchFalso(respuesta(200, [COD]), respuesta(201, COD), respuesta(204, null))
    const c = productos(f)
    const cs = await c.codigos(12)
    const nuevo = await c.agregarCodigo(12, { codigo: '7790000000010', unidadesPorPack: 1, precioPackCentavos: null })
    await c.quitarCodigo('A/1')
    const esperado = {
      codigo: '7790000000010',
      productoId: 12,
      unidadesPorPack: 1,
      precioPackCentavos: null,
      createdAt: '2026-12-06T13:00:00.000Z',
      updatedAt: '2026-12-06T13:00:00.000Z',
    }
    expect(cs).toEqual([esperado])
    expect(nuevo).toEqual(esperado)
    expect(llamada(f, 0)).toEqual({ url: '/api/productos/12/codigos', metodo: 'GET', cuerpo: undefined })
    expect(llamada(f, 1)).toEqual({
      url: '/api/productos/12/codigos',
      metodo: 'POST',
      cuerpo: { codigo: '7790000000010', unidades_por_pack: 1, precio_pack_centavos: null },
    })
    expect(llamada(f, 2)).toMatchObject({ url: '/api/codigos/A%2F1', metodo: 'DELETE' })
  })

  it('el error del backend llega con su código (p. ej. código repetido)', async () => {
    const f = fetchFalso(respuesta(409, { error: { codigo: 'codigo_en_uso', mensaje: 'Ese código ya está cargado.' } }))
    const e = await productos(f)
      .agregarCodigo(12, { codigo: '7790000000010', unidadesPorPack: 1, precioPackCentavos: null })
      .catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('codigo_en_uso')
  })
})

describe('productosApi: rubros y categorías para los filtros', () => {
  it('mapea rubros y categorías', async () => {
    const f = fetchFalso(
      respuesta(200, [
        { id: 1, nombre: 'Almacén', activo: true, created_at: 'x', updated_at: 'x', deleted_at: null },
      ]),
      respuesta(200, [
        {
          id: 3,
          rubro_id: 1,
          nombre: 'Bebidas',
          margen_objetivo_pb: 3_500,
          activo: true,
          created_at: 'x',
          updated_at: 'x',
          deleted_at: null,
        },
      ]),
    )
    const c = productos(f)
    expect(await c.listarRubros()).toEqual([{ id: 1, nombre: 'Almacén', activo: true }])
    expect(await c.listarCategorias()).toEqual([{ id: 3, rubroId: 1, nombre: 'Bebidas', margenObjetivoPb: 3_500, activo: true, controlaStock: false }])
    expect(llamada(f, 0)).toMatchObject({ url: '/api/rubros', metodo: 'GET' })
    expect(llamada(f, 1)).toMatchObject({ url: '/api/categorias', metodo: 'GET' })
  })
})

describe('productosApi: aumento masivo y precio sugerido (RF-13, RF-40)', () => {
  const VISTA_JSON = {
    filas: [
      { producto_id: 7, nombre: 'Gaseosa 2,25 L', campo: 'PRECIO', antes_centavos: 250_000, despues_centavos: 275_000 },
    ],
    packs_con_precio: 1,
    multiplo_centavos: 1_000,
    huella: 'abc123',
  }

  it('+10% Bebidas: previsualizar manda el pedido y mapea filas y huella', async () => {
    const f = fetchFalso(respuesta(200, VISTA_JSON))
    const v = await productos(f).previsualizarAumento(BEBIDAS_10)
    expect(llamada(f, 0)).toEqual({
      url: '/api/catalogo/aumento/previsualizar',
      metodo: 'POST',
      cuerpo: {
        filtro: { categoria_id: 3, rubro_id: 0, marca: '', proveedor_id: 0 },
        tipo: 'PORCENTAJE',
        valor_pb: 1_000,
        valor_centavos: 0,
      },
    })
    expect(v).toEqual({
      filas: [{ productoId: 7, nombre: 'Gaseosa 2,25 L', campo: 'PRECIO', antesCentavos: 250_000, despuesCentavos: 275_000 }],
      packsConPrecio: 1,
      multiploCentavos: 1_000,
      huella: 'abc123',
    })
  })

  it('aplicar manda el mismo pedido con la huella', async () => {
    const f = fetchFalso(respuesta(200, { cambiados: 1 }))
    const r = await productos(f).aplicarAumento(BEBIDAS_10, 'abc123')
    expect(llamada(f, 0)).toEqual({
      url: '/api/catalogo/aumento',
      metodo: 'POST',
      cuerpo: {
        filtro: { categoria_id: 3, rubro_id: 0, marca: '', proveedor_id: 0 },
        tipo: 'PORCENTAJE',
        valor_pb: 1_000,
        valor_centavos: 0,
        huella: 'abc123',
      },
    })
    expect(r).toEqual({ cambiados: 1 })
  })

  it('vista previa vencida (409) llega como ErrorApi con su código, sin reintentar', async () => {
    const f = fetchFalso(
      respuesta(409, { error: { codigo: 'vista_previa_vencida', mensaje: 'Los precios cambiaron: mirá la vista previa de nuevo.' } }),
    )
    const e = await productos(f)
      .aplicarAumento(BEBIDAS_10, 'vieja')
      .catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('vista_previa_vencida')
    expect(f).toHaveBeenCalledTimes(1)
  })

  it('precio sugerido (costo + margen de la categoría)', async () => {
    const f = fetchFalso(respuesta(200, { precio_centavos: 108_000, margen_pb: 3_500, multiplo_centavos: 1_000 }))
    const s = await productos(f).precioSugerido(80_000, 3)
    expect(llamada(f, 0)).toEqual({
      url: '/api/catalogo/precio-sugerido',
      metodo: 'POST',
      cuerpo: { costo_centavos: 80_000, categoria_id: 3 },
    })
    expect(s).toEqual({ precioCentavos: 108_000, margenPb: 3_500, multiploCentavos: 1_000 })
  })

  // RF-40 (T-DIS-13): margen propio en puntos básicos; sin categoría viaja categoria_id 0.
  it('precio sugerido con margen propio: manda margen_pb', async () => {
    const f = fetchFalso(respuesta(200, { precio_centavos: 115_000, margen_pb: 4_010, multiplo_centavos: 5_000 }))
    const s = await productos(f).precioSugerido(80_000, null, 4_010)
    expect(llamada(f, 0)).toEqual({ url: '/api/catalogo/precio-sugerido', metodo: 'POST', cuerpo: { costo_centavos: 80_000, categoria_id: 0, margen_pb: 4_010 } })
    expect(s).toEqual({ precioCentavos: 115_000, margenPb: 4_010, multiploCentavos: 5_000 })
  })

  it('precio sugerido con margen null: sin margen_pb (el de la categoría)', async () => {
    const f = fetchFalso(respuesta(200, { precio_centavos: 105_000, margen_pb: 3_000, multiplo_centavos: 5_000 }))
    await productos(f).precioSugerido(80_000, 3, null)
    expect(llamada(f, 0).cuerpo).toEqual({ costo_centavos: 80_000, categoria_id: 3 })
  })

  it('importe no entero en la respuesta → ErrorApi (RNF-12)', async () => {
    const f = fetchFalso(respuesta(200, { precio_centavos: 1080.5, margen_pb: 3_500, multiplo_centavos: 1_000 }))
    await expect(productos(f).precioSugerido(80_000, 3)).rejects.toBeInstanceOf(ErrorApi)
  })
})

// T-PC4-01, tanda 3 (10.4, ADR 0028): el botón «Exportar a la balanza» llama a
// POST /api/balanza/plu/exportar (sin cuerpo) y trae el resultado. Contrato nuevo en ClienteProductos:
//   exportarPLU(): Promise<ResultadoExportacionPLU>
//   interface ResultadoExportacionPLU { archivo: string; cantidad: number; sinPrecio: number; formato: string; cambiado: boolean }
// 503 exportacion_plu_fallida llega como ErrorApi con el mensaje del backend, sin reintentar.
describe('exportarPLU (10.4)', () => {
  const EXPORTACION_JSON = { archivo: '/mnt/balanza/plu.csv', cantidad: 4, sin_precio: 3, formato: 'generico-1', cambiado: true }

  it('POST /api/balanza/plu/exportar sin cuerpo y mapea la respuesta', async () => {
    const f = fetchFalso(respuesta(200, EXPORTACION_JSON))
    const r = await productos(f).exportarPLU()
    expect(llamada(f, 0)).toEqual({ url: '/api/balanza/plu/exportar', metodo: 'POST', cuerpo: undefined })
    expect(r).toEqual({ archivo: '/mnt/balanza/plu.csv', cantidad: 4, sinPrecio: 3, formato: 'generico-1', cambiado: true })
  })

  it('cambiado:false y cantidad 0 se mapean tal cual', async () => {
    const f = fetchFalso(respuesta(200, { ...EXPORTACION_JSON, cantidad: 0, sin_precio: 0, cambiado: false }))
    expect(await productos(f).exportarPLU()).toMatchObject({ cantidad: 0, sinPrecio: 0, cambiado: false })
  })

  it('503 exportacion_plu_fallida: ErrorApi con código y mensaje del backend, una sola llamada', async () => {
    const mensaje = 'No se pudo escribir el archivo de la balanza. Revisá la carpeta en Configuración.'
    const f = fetchFalso(respuesta(503, { error: { codigo: 'exportacion_plu_fallida', mensaje } }))
    const e = await productos(f)
      .exportarPLU()
      .catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('exportacion_plu_fallida')
    expect((e as ErrorApi).estado).toBe(503)
    expect((e as ErrorApi).message).toBe(mensaje)
    expect(f).toHaveBeenCalledTimes(1)
  })

  it('cantidad no entera en la respuesta → ErrorApi', async () => {
    const f = fetchFalso(respuesta(200, { ...EXPORTACION_JSON, cantidad: 4.5 }))
    await expect(productos(f).exportarPLU()).rejects.toBeInstanceOf(ErrorApi)
  })
})

// RN-21, T-PC4-02: con un Cajero operando el backend saca las claves de costo y margen de la respuesta.
describe('productosApi: respuesta sin costos (Cajero, RN-21)', () => {
  it('ver y listarCategorias aceptan la respuesta sin costo ni margen', async () => {
    const sinCostos: Record<string, unknown> = { ...PRODUCTO_JSON }
    delete sinCostos.costo_centavos
    delete sinCostos.costo_real
    delete sinCostos.margen_estimado_pb
    const f = fetchFalso(
      respuesta(200, sinCostos),
      respuesta(200, [{ id: 3, rubro_id: 1, nombre: 'Bebidas', activo: true, created_at: 'x', updated_at: 'x', deleted_at: null }]),
    )
    const c = productos(f)
    const p = await c.ver(12)
    expect(p).toEqual({ ...PRODUCTO, costoCentavos: 0, costoReal: false, margenEstimadoPb: null })
    expect(await c.listarCategorias()).toEqual([{ id: 3, rubroId: 1, nombre: 'Bebidas', margenObjetivoPb: 0, activo: true, controlaStock: false }])
  })

  it('un costo presente pero inválido sigue siendo un error', async () => {
    const f = fetchFalso(respuesta(200, { ...PRODUCTO_JSON, costo_centavos: 'x' }))
    await expect(productos(f).ver(12)).rejects.toThrow()
  })
})

// RF-56 (T-PC5-04, tanda 1): foto_url del producto, solo si es una ruta propia.
describe('productosApi: foto_url (RF-56)', () => {
  it('mapea foto_url a fotoUrl', async () => {
    const f = fetchFalso(respuesta(200, { ...PRODUCTO_JSON, foto_url: '/api/productos/12/foto?v=ab12cd34ef567890' }))
    const p = await productos(f).ver(12)
    expect(p.fotoUrl).toBe('/api/productos/12/foto?v=ab12cd34ef567890')
  })

  it('foto_url null o ausente es null', async () => {
    const { foto_url: _omitida, ...sinCampo } = PRODUCTO_JSON
    const f = fetchFalso(respuesta(200, PRODUCTO_JSON), respuesta(200, sinCampo))
    expect((await productos(f).ver(12)).fotoUrl).toBeNull()
    expect((await productos(f).ver(12)).fotoUrl).toBeNull()
  })

  it.each(['https://malo.example/foto.png', '//malo.example/x', 'data:image/png;base64,AAAA', '/api/otra/cosa', '/api/productos/x/foto', 7])(
    'foto_url que no es una ruta propia (%s) es null',
    async (url) => {
      const f = fetchFalso(respuesta(200, { ...PRODUCTO_JSON, foto_url: url }))
      expect((await productos(f).ver(12)).fotoUrl).toBeNull()
    },
  )
})

// RF-19, RN-05 (T-PC6-04): campos de stock del producto y de la categoría; `controla_stock` solo lo manda quien lo tiene.
describe('productosApi: stock (RF-19, RN-05)', () => {
  it('mapea la marca, el control efectivo y el saldo (negativo posible)', async () => {
    const f = fetchFalso(respuesta(200, { ...PRODUCTO_JSON, controla_stock: true, controla_stock_efectivo: true, stock_milesimas: -3_000 }))
    expect(await productos(f).ver(12)).toMatchObject({ controlaStock: true, controlaStockEfectivo: true, stockMilesimas: -3_000 })
  })

  it('sin control efectivo el saldo es null; un backend sin campos da false/false/null', async () => {
    const f = fetchFalso(respuesta(200, { ...PRODUCTO_JSON, controla_stock: true, controla_stock_efectivo: false, stock_milesimas: null }), respuesta(200, PRODUCTO_JSON))
    const c = productos(f)
    expect(await c.ver(12)).toMatchObject({ controlaStock: true, controlaStockEfectivo: false, stockMilesimas: null })
    expect(await c.ver(12)).toMatchObject({ controlaStock: false, controlaStockEfectivo: false, stockMilesimas: null })
  })

  it('dato hostil: saldo no entero o marca no booleana → ErrorApi', async () => {
    const f = fetchFalso(
      respuesta(200, { ...PRODUCTO_JSON, controla_stock_efectivo: true, stock_milesimas: 1.5 }),
      respuesta(200, { ...PRODUCTO_JSON, controla_stock: 'si' }),
      respuesta(200, { ...PRODUCTO_JSON, stock_milesimas: '3000' }),
    )
    const c = productos(f)
    for (let i = 0; i < 3; i++) await expect(c.ver(12)).rejects.toBeInstanceOf(ErrorApi)
  })

  it('el POST y el PUT mandan controla_stock solo si está definido (el Cajero no lo manda)', async () => {
    const f = fetchFalso(respuesta(201, PRODUCTO_JSON), respuesta(200, PRODUCTO_JSON), respuesta(200, PRODUCTO_JSON))
    const c = productos(f)
    await c.crear({ ...DATOS, controlaStock: true })
    await c.modificar(12, { ...DATOS, controlaStock: false })
    await c.modificar(12, DATOS)
    expect(llamada(f, 0).cuerpo.controla_stock).toBe(true)
    expect(llamada(f, 1).cuerpo.controla_stock).toBe(false)
    expect('controla_stock' in llamada(f, 2).cuerpo).toBe(false)
  })

  it('categorías: lee controla_stock y lo manda solo si está definido', async () => {
    const CAT = { id: 3, rubro_id: 1, nombre: 'Bebidas', margen_objetivo_pb: 3_500, activo: true, controla_stock: true }
    const f = fetchFalso(respuesta(200, [CAT]), respuesta(201, CAT), respuesta(200, CAT), respuesta(200, { ...CAT, controla_stock: 1 }))
    const c = productos(f)
    expect((await c.listarCategorias())[0].controlaStock).toBe(true)
    await c.crearCategoria({ rubroId: 1, nombre: 'Bebidas', margenObjetivoPb: 3_500, controlaStock: true })
    await c.modificarCategoria(3, { rubroId: 1, nombre: 'Bebidas', margenObjetivoPb: 3_500 })
    expect(llamada(f, 1).cuerpo.controla_stock).toBe(true)
    expect('controla_stock' in llamada(f, 2).cuerpo).toBe(false)
    await expect(c.modificarCategoria(3, { rubroId: 1, nombre: 'Bebidas', margenObjetivoPb: 3_500 })).rejects.toBeInstanceOf(ErrorApi)
  })
})

// RF-36 (T-PC6-05, tanda 2): nota de vencimiento.
describe('productosApi: nota de vencimiento (RF-36)', () => {
  it('mapea vence_el a venceEl; ausente o null es null', async () => {
    const { vence_el: _o, ...sinCampo } = PRODUCTO_JSON as Record<string, unknown>
    const f = fetchFalso(
      respuesta(200, { ...PRODUCTO_JSON, vence_el: '2027-01-20' }),
      respuesta(200, { ...PRODUCTO_JSON, vence_el: null }),
      respuesta(200, sinCampo),
    )
    expect((await productos(f).ver(12)).venceEl).toBe('2027-01-20')
    expect((await productos(f).ver(12)).venceEl).toBeNull()
    expect((await productos(f).ver(12)).venceEl).toBeNull()
  })

  it('cambiarVencimiento hace PUT al endpoint del vencimiento y devuelve el producto', async () => {
    const f = fetchFalso(respuesta(200, { ...PRODUCTO_JSON, vence_el: '2027-01-20' }))
    const p = await productos(f).cambiarVencimiento(12, '2027-01-20')
    expect(p.venceEl).toBe('2027-01-20')
    const [url, init] = f.mock.calls[0] as [string, RequestInit]
    expect(String(url)).toContain('/api/productos/12/vencimiento')
    expect(init.method).toBe('PUT')
    expect(JSON.parse(String(init.body))).toEqual({ vence_el: '2027-01-20' })
  })

  it('con null manda null (borrar)', async () => {
    const f = fetchFalso(respuesta(200, PRODUCTO_JSON))
    await productos(f).cambiarVencimiento(12, null)
    const [, init] = f.mock.calls[0] as [string, RequestInit]
    expect(JSON.parse(String(init.body))).toEqual({ vence_el: null })
  })

  it('el 400 del backend llega con su mensaje y un id inválido no sale', async () => {
    const f = fetchFalso(respuesta(400, { error: { codigo: 'datos_invalidos', mensaje: 'La nota de vencimiento puede tener hasta 120 letras.' } }))
    await expect(productos(f).cambiarVencimiento(12, 'x')).rejects.toMatchObject({
      codigo: 'datos_invalidos',
      message: 'La nota de vencimiento puede tener hasta 120 letras.',
    })
    await expect(productos(fetchFalso()).cambiarVencimiento(0, 'x')).rejects.toBeInstanceOf(ErrorApi)
  })
})

// RF-12 (T-DIS-13): cambiar el pack de un código del producto (PUT /api/codigos/{codigo}).
describe('modificarCodigo', () => {
  it('PUT con producto, unidades y precio del pack', async () => {
    const f = fetchFalso(respuesta(200, { codigo: '779 1', producto_id: 7, unidades_por_pack: 6, precio_pack_centavos: 850_000, created_at: '', updated_at: '' }))
    const c = await productos(f).modificarCodigo('779 1', 7, { unidadesPorPack: 6, precioPackCentavos: 850_000 })
    expect(llamada(f, 0)).toEqual({ url: '/api/codigos/779%201', metodo: 'PUT', cuerpo: { producto_id: 7, unidades_por_pack: 6, precio_pack_centavos: 850_000 } })
    expect(c).toMatchObject({ codigo: '779 1', productoId: 7, unidadesPorPack: 6, precioPackCentavos: 850_000 })
  })
})

// RF-93 (T-DIS-23): grupo de precio en el producto, en el alta, en la edición y en la vista previa del aumento.
describe('productosApi: grupo de precio (RF-93)', () => {
  const GRUPO_JSON = { id: 7, nombre: 'Coca-Cola 1,5 L', cantidad_productos: 3 }

  it('mapea grupo_precio a grupoPrecio; null y sin la clave no lo agregan como objeto', async () => {
    const f = fetchFalso(respuesta(200, { ...PRODUCTO_JSON, grupo_precio: GRUPO_JSON }), respuesta(200, { ...PRODUCTO_JSON, grupo_precio: null }), respuesta(200, PRODUCTO_JSON))
    const p = productos(f)
    expect((await p.ver(12)).grupoPrecio).toEqual({ id: 7, nombre: 'Coca-Cola 1,5 L', cantidadProductos: 3 })
    expect((await p.ver(12)).grupoPrecio).toBeNull()
    expect((await p.ver(12)).grupoPrecio).toBeUndefined()
  })

  it('alta: grupoPrecioId viaja como grupo_precio_id; sin él no viaja', async () => {
    const f = fetchFalso(respuesta(201, PRODUCTO_JSON), respuesta(201, PRODUCTO_JSON))
    await productos(f).crear({ ...DATOS, grupoPrecioId: 7 })
    await productos(f).crear(DATOS)
    expect(llamada(f, 0).cuerpo).toMatchObject({ grupo_precio_id: 7 })
    expect(llamada(f, 1).cuerpo).not.toHaveProperty('grupo_precio_id')
  })

  it('CP-77: la edición manda confirmar_grupo solo si se confirmó, y nunca grupo_precio_id', async () => {
    const f = fetchFalso(respuesta(200, PRODUCTO_JSON), respuesta(200, PRODUCTO_JSON))
    await productos(f).modificar(12, { ...DATOS, confirmarGrupo: true, grupoPrecioId: 7 })
    await productos(f).modificar(12, DATOS)
    expect(llamada(f, 0).cuerpo).toMatchObject({ confirmar_grupo: true })
    expect(llamada(f, 0).cuerpo).not.toHaveProperty('grupo_precio_id')
    expect(llamada(f, 1).cuerpo).not.toHaveProperty('confirmar_grupo')
  })

  it('10b: la vista previa del aumento mapea grupo_precio_nombre', async () => {
    const f = fetchFalso(
      respuesta(200, {
        filas: [
          { producto_id: 7, nombre: 'Coca Zero 1,5 L', campo: 'PRECIO', antes_centavos: 280_000, despues_centavos: 308_000, grupo_precio_nombre: 'Coca-Cola 1,5 L' },
          { producto_id: 8, nombre: 'Agua 2 L', campo: 'PRECIO', antes_centavos: 100_000, despues_centavos: 110_000, grupo_precio_nombre: null },
        ],
        packs_con_precio: 0,
        multiplo_centavos: 1_000,
        huella: 'h',
      }),
    )
    const v = await productos(f).previsualizarAumento(BEBIDAS_10)
    expect(v.filas[0].grupoPrecioNombre).toBe('Coca-Cola 1,5 L')
    expect(v.filas[1].grupoPrecioNombre).toBeNull()
  })
})
