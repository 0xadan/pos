// RF-13 RF-15 @PC-1 "Cola de etiquetas": cliente HTTP de la cola (listar
// pendientes, agregar a mano por producto o por código, descartar, imprimir).
// Una falla de la impresora no es error HTTP: viene en la respuesta. Plan
// T-PC1-20, tanda C.
//
// Contrato que asumen estas pruebas (frontend/src/lib/etiquetasApi.ts):
//
//   export type MotivoEtiqueta = 'AUMENTO_MASIVO' | 'PRECIO_MANUAL' | 'MANUAL'
//   export type EstadoEtiqueta = 'PENDIENTE' | 'IMPRESA' | 'DESCARTADA'
//   export interface Etiqueta {
//     id: number; productoId: number; nombre: string; motivo: MotivoEtiqueta; estado: EstadoEtiqueta
//     impresaEn: string | null; createdAt: string; updatedAt: string
//   }
//   export interface ResultadoImpresion { impresas: number[]; fallidaId: number | null; mensaje: string }
//   export function crearClienteEtiquetas(api: Api): {
//     pendientes(): Promise<Etiqueta[]>                        // GET /api/etiquetas?estado=PENDIENTE
//     agregarProducto(productoId: number): Promise<Etiqueta>   // POST /api/etiquetas {producto_id}
//     agregarCodigo(codigo: string): Promise<Etiqueta>         // POST /api/etiquetas {codigo} (recortado)
//     descartar(id: number): Promise<void>                     // POST /api/etiquetas/{id}/descartar
//     imprimir(ids: number[]): Promise<ResultadoImpresion>     // POST /api/etiquetas/imprimir {ids}
//   }
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteEtiquetas, textoMotivo } from './etiquetasApi'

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

function etiquetas(f: ReturnType<typeof fetchFalso>) {
  return crearClienteEtiquetas(crearApi({ fetch: f as unknown as typeof fetch }))
}

function llamada(f: ReturnType<typeof fetchFalso>, i: number) {
  const [url, init] = f.mock.calls[i]
  return { url: String(url), metodo: init?.method, cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) }
}

const ETIQUETA_JSON = {
  id: 4,
  producto_id: 7,
  nombre: 'Gaseosa 2,25 L',
  motivo: 'AUMENTO_MASIVO',
  estado: 'PENDIENTE',
  impresa_en: null,
  created_at: '2026-12-06T14:00:00.000Z',
  updated_at: '2026-12-06T14:00:00.000Z',
}

const ETIQUETA = {
  id: 4,
  productoId: 7,
  nombre: 'Gaseosa 2,25 L',
  motivo: 'AUMENTO_MASIVO',
  estado: 'PENDIENTE',
  impresaEn: null,
  createdAt: '2026-12-06T14:00:00.000Z',
  updatedAt: '2026-12-06T14:00:00.000Z',
}

describe('etiquetasApi: cola (RF-13, RF-15)', () => {
  it('pendientes: GET /api/etiquetas?estado=PENDIENTE y mapeo', async () => {
    const f = fetchFalso(respuesta(200, [ETIQUETA_JSON]))
    const ls = await etiquetas(f).pendientes()
    expect(llamada(f, 0)).toEqual({ url: '/api/etiquetas?estado=PENDIENTE', metodo: 'GET', cuerpo: undefined })
    expect(ls).toEqual([ETIQUETA])
  })

  it('respuesta que no es lista, o con motivo desconocido → ErrorApi', async () => {
    const f = fetchFalso(respuesta(200, {}), respuesta(200, [{ ...ETIQUETA_JSON, motivo: 'OTRO' }]))
    const c = etiquetas(f)
    await expect(c.pendientes()).rejects.toBeInstanceOf(ErrorApi)
    await expect(c.pendientes()).rejects.toBeInstanceOf(ErrorApi)
  })

  it('agregar a mano por producto o por código (lectura del lector)', async () => {
    const manual = { ...ETIQUETA_JSON, motivo: 'MANUAL' }
    const f = fetchFalso(respuesta(201, manual), respuesta(201, manual))
    const c = etiquetas(f)
    const a = await c.agregarProducto(7)
    const b = await c.agregarCodigo(' 7790000000010 ')
    expect(llamada(f, 0)).toEqual({ url: '/api/etiquetas', metodo: 'POST', cuerpo: { producto_id: 7 } })
    expect(llamada(f, 1)).toEqual({ url: '/api/etiquetas', metodo: 'POST', cuerpo: { codigo: '7790000000010' } })
    expect(a.motivo).toBe('MANUAL')
    expect(b).toEqual({ ...ETIQUETA, motivo: 'MANUAL' })
  })

  // RF-13, CP-74: la cola trae etiquetas de producto nuevo sin romper la lista.
  it('motivo PRODUCTO_NUEVO se acepta y se muestra como «Producto nuevo»', async () => {
    const f = fetchFalso(respuesta(200, [{ ...ETIQUETA_JSON, motivo: 'PRODUCTO_NUEVO' }]))
    const [e] = await etiquetas(f).pendientes()
    expect(e.motivo).toBe('PRODUCTO_NUEVO')
    expect(textoMotivo(e.motivo)).toBe('Producto nuevo')
  })

  it('código desconocido: el 404 llega con su código', async () => {
    const f = fetchFalso(respuesta(404, { error: { codigo: 'no_encontrado', mensaje: 'No hay un producto con ese código.' } }))
    const e = await etiquetas(f)
      .agregarCodigo('123')
      .catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('no_encontrado')
  })

  it('descartar: POST /api/etiquetas/{id}/descartar sin cuerpo', async () => {
    const f = fetchFalso(respuesta(204, null))
    await etiquetas(f).descartar(4)
    expect(llamada(f, 0)).toEqual({ url: '/api/etiquetas/4/descartar', metodo: 'POST', cuerpo: undefined })
  })

  it('imprimir todo bien', async () => {
    const f = fetchFalso(respuesta(200, { impresas: [4, 5], fallida_id: null, mensaje: '' }))
    const r = await etiquetas(f).imprimir([4, 5])
    expect(llamada(f, 0)).toEqual({ url: '/api/etiquetas/imprimir', metodo: 'POST', cuerpo: { ids: [4, 5] } })
    expect(r).toEqual({ impresas: [4, 5], fallidaId: null, mensaje: '' })
  })

  it('falla de la impresora a mitad: 200 con lo impreso, la fallida y el mensaje (no tira)', async () => {
    const f = fetchFalso(respuesta(200, { impresas: [4], fallida_id: 5, mensaje: 'La impresora no responde.' }))
    const r = await etiquetas(f).imprimir([4, 5, 6])
    expect(r).toEqual({ impresas: [4], fallidaId: 5, mensaje: 'La impresora no responde.' })
    expect(f).toHaveBeenCalledTimes(1) // sin reintento
  })
})

// RF-83 (T-PC6-09): origen y paso del asistente.
describe('origen de la etiqueta (RF-83)', () => {
  it('ASISTENTE con su paso; sin los campos, quedan ausentes', async () => {
    const f = fetchFalso(respuesta(200, [{ ...ETIQUETA_JSON, origen: 'ASISTENTE', asistente_paso_id: 22 }, ETIQUETA_JSON]))
    const r = await etiquetas(f).pendientes()
    expect(r[0]).toMatchObject({ origen: 'ASISTENTE', asistentePasoId: 22 })
    expect(r[1]!.origen).toBeUndefined()
  })
})
