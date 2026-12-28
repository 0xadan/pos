// RF-16, CP-73: rutas exactas del cliente de carteles y texto de errores. Plan T-PC5-03, Tanda 1.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteCarteles, textoErrorCartel } from './cartelesApi'

const VERSION = '0123456789abcdef'

function json(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function cliente(...respuestas: Response[]) {
  const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => {
    const r = respuestas.shift()
    if (!r) throw new Error('sin respuestas')
    return r
  })
  const ft = f as unknown as typeof fetch
  return { f, c: crearClienteCarteles(crearApi({ fetch: ft }), ft) }
}

describe('cartelesApi: rutas', () => {
  it('partes: GET /api/ofertas/5/cartel', async () => {
    const { f, c } = cliente(json(200, { oferta_id: 5 }))
    expect((await c.partes(5)).oferta_id).toBe(5)
    expect(f.mock.calls[0][0]).toBe('/api/ofertas/5/cartel')
    expect(f.mock.calls[0][1]?.method).toBe('GET')
  })

  it('lote y vigentes', async () => {
    const { f, c } = cliente(json(200, { carteles: [], total: 0, truncada: false, salteadas: 0 }), json(200, { carteles: [], total: 0, truncada: false, salteadas: 0, version: VERSION }))
    await c.lote([1, 2, 3])
    expect((await c.vigentes()).version).toBe(VERSION)
    expect(f.mock.calls[0][0]).toBe('/api/ofertas/carteles?ids=1,2,3')
    expect(f.mock.calls[1][0]).toBe('/api/ofertas/carteles?vigentes=1')
  })

  it('imprimir: PNG crudo con Content-Type image/png y oferta_id', async () => {
    const cartel = { id: 9, oferta_id: 5, estado: 'IMPRESA' }
    const { f, c } = cliente(json(201, cartel))
    const png = new Blob([new Uint8Array([137, 80])], { type: 'image/png' })
    expect(await c.imprimir(png, { copias: 2, ofertaId: 5, version: VERSION })).toEqual(cartel)
    const [url, init] = f.mock.calls[0]
    expect(url).toBe(`/api/carteles/imprimir?copias=2&oferta_id=5&version=${VERSION}`)
    expect(init?.method).toBe('POST')
    expect((init?.headers as Record<string, string>)['Content-Type']).toBe('image/png')
    expect(init?.body).toBe(png)
  })

  it('RF-16 (0134) colgados y sacados: rutas y avisos que quedan', async () => {
    const aviso = { oferta_id: 12, titulo: 'Yerba', impreso_en: '2026-12-15T12:00:00.000Z', termino_en: '2026-12-17T12:00:00.000Z', termino_dia: '2026-12-17' }
    const { f, c } = cliente(json(200, { avisos: [aviso] }), json(200, { avisos: [] }))
    expect(await c.colgados()).toEqual([aviso])
    expect(f.mock.calls[0][0]).toBe('/api/ofertas/carteles/colgados')
    expect(await c.sacados([12])).toEqual([])
    expect(f.mock.calls[1][0]).toBe('/api/ofertas/carteles/sacados')
    expect(f.mock.calls[1][1]?.method).toBe('POST')
    expect(JSON.parse(String(f.mock.calls[1][1]?.body))).toEqual({ oferta_ids: [12] })
  })

  it('imprimir la lista: sin oferta_id', async () => {
    const { f, c } = cliente(json(200, { id: 1 }))
    await c.imprimir(new Blob([]), { copias: 1, version: VERSION })
    expect(f.mock.calls[0][0]).toBe(`/api/carteles/imprimir?copias=1&version=${VERSION}`)
  })

  it('pdf: JSON con PNG en base64 y Blob application/pdf de vuelta', async () => {
    const { f, c } = cliente(new Response('%PDF-1.4', { status: 200, headers: { 'Content-Type': 'application/pdf' } }))
    const b = await c.pdf(2, [{ png: new Blob([new Uint8Array([1, 2, 3])]), ofertaId: 5, version: VERSION }, { png: new Blob([new Uint8Array([4])]), ofertaId: null, version: VERSION }])
    expect(b.type).toBe('application/pdf')
    expect(await b.text()).toBe('%PDF-1.4')
    const [url, init] = f.mock.calls[0]
    expect(url).toBe('/api/carteles/pdf')
    expect((init?.headers as Record<string, string>)['Content-Type']).toBe('application/json')
    expect(JSON.parse(init?.body as string)).toEqual({
      por_hoja: 2,
      imagenes: [
        { png: 'AQID', oferta_id: 5, version: VERSION },
        { png: 'BA==', oferta_id: null, version: VERSION },
      ],
    })
  })

  it('un error del backend sale como ErrorApi con su código', async () => {
    const { c } = cliente(json(409, { error: { codigo: 'cola_llena', mensaje: 'Hay 20 carteles en la cola. Imprimí o descartá alguno.' } }))
    await expect(c.imprimir(new Blob([]), { copias: 1, version: VERSION })).rejects.toMatchObject({ codigo: 'cola_llena', estado: 409 })
  })
})

// RF-16, ADR 0068 (T-PC6-18): la cola de carteles de Alt+E.
describe('cartelesApi: cola', () => {
  const CARTEL = { id: 9, oferta_id: 5, version: VERSION, descripcion: 'Fideos a $1.100', copias: 2, alto_px: 800, estado: 'PENDIENTE', puede_haber_salido: false, impresa_en: null, created_at: '2026-12-17T13:42:00Z' }

  it('cola() pide los pendientes por defecto', async () => {
    const { f, c } = cliente(json(200, [CARTEL]))
    expect(await c.cola()).toEqual([CARTEL])
    expect(f.mock.calls[0][0]).toBe('/api/carteles?estado=PENDIENTE')
    expect(f.mock.calls[0][1]?.method).toBe('GET')
  })

  it('cola(estado): impresos y descartados', async () => {
    const { f, c } = cliente(json(200, []), json(200, []))
    await c.cola('IMPRESA')
    await c.cola('DESCARTADA')
    expect(f.mock.calls[0][0]).toBe('/api/carteles?estado=IMPRESA')
    expect(f.mock.calls[1][0]).toBe('/api/carteles?estado=DESCARTADA')
  })

  it('reintentar: POST /api/carteles/9/imprimir sin cuerpo', async () => {
    const { f, c } = cliente(json(200, { ...CARTEL, estado: 'IMPRESA' }))
    expect((await c.reintentar(9)).estado).toBe('IMPRESA')
    expect(f.mock.calls[0][0]).toBe('/api/carteles/9/imprimir')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
  })

  it('reintentar con la impresora caída vuelve PENDIENTE con su mensaje', async () => {
    const { c } = cliente(json(200, { ...CARTEL, puede_haber_salido: true, mensaje: 'La impresora no responde. El cartel quedó en la cola.' }))
    expect(await c.reintentar(9)).toMatchObject({ estado: 'PENDIENTE', mensaje: 'La impresora no responde. El cartel quedó en la cola.' })
  })

  it('descartar: POST /api/carteles/9/descartar (204)', async () => {
    const { f, c } = cliente(new Response(null, { status: 204 }))
    await c.descartar(9)
    expect(f.mock.calls[0][0]).toBe('/api/carteles/9/descartar')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
  })

  it('409 cartel_desactualizado y cartel_no_pendiente salen como ErrorApi con su código', async () => {
    const { c } = cliente(
      json(409, { error: { codigo: 'cartel_desactualizado', mensaje: 'La oferta cambió. Armá el cartel de nuevo.' } }),
      json(409, { error: { codigo: 'cartel_no_pendiente', mensaje: 'Ese cartel ya no está en la cola.' } }),
    )
    await expect(c.reintentar(9)).rejects.toMatchObject({ codigo: 'cartel_desactualizado', estado: 409 })
    await expect(c.descartar(9)).rejects.toMatchObject({ codigo: 'cartel_no_pendiente', estado: 409 })
  })

  it('403 sin_permiso (Cajero) sale como ErrorApi', async () => {
    const { c } = cliente(json(403, { error: { codigo: 'sin_permiso', mensaje: 'Esto lo puede hacer solo el Dueño.' } }))
    await expect(c.cola()).rejects.toMatchObject({ codigo: 'sin_permiso', estado: 403 })
  })
})

describe('textoErrorCartel', () => {
  it('cartel_desactualizado se reescribe por código', () => {
    expect(textoErrorCartel(new ErrorApi('cartel_desactualizado', 'La oferta cambió. Armá el cartel de nuevo.', 409))).toBe('La oferta cambió. Revisá el cartel.')
  })
  it('los demás van tal cual', () => {
    expect(textoErrorCartel(new ErrorApi('cola_llena', 'Hay 20 carteles en la cola. Imprimí o descartá alguno.', 409))).toBe('Hay 20 carteles en la cola. Imprimí o descartá alguno.')
    expect(textoErrorCartel(new ErrorApi('oferta_no_imprimible', 'Esa oferta no está activa o ya venció.', 409))).toBe('Esa oferta no está activa o ya venció.')
    expect(textoErrorCartel(new ErrorApi('sin_permiso', 'Esto lo puede hacer solo el Dueño.', 403))).toBe('Esto lo puede hacer solo el Dueño.')
  })
  it('algo que no es ErrorApi da el genérico', () => {
    expect(textoErrorCartel(new Error('x'))).toBe('Algo falló. Probá de nuevo.')
  })
})
