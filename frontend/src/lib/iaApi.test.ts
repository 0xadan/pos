// T-DIS-16 (ADR 0079). RF-82, RN-21, RNF-04: cliente de la clave de la IA (rutas de T-PC1-07). La clave y el PIN van
// solo en el cuerpo (nunca en la URL), el estado nunca trae la clave y la tarjeta muestra solo si está cargada.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteIA, tarjetaClaveIA, type EstadoIAJSON } from './iaApi'

const CLAVE = 'CLAVE-CENTINELA-DIS16'
const PIN = '7391'

function armar(estado: number, cuerpo?: unknown) {
  const f = vi.fn(
    async (_url: RequestInfo | URL, _init?: RequestInit) =>
      new Response(cuerpo === undefined ? null : JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } }),
  )
  const api = crearApi({ fetch: f as unknown as typeof fetch })
  const llamada = () => {
    const [url, init] = f.mock.calls[0]
    return { url: String(url), metodo: init?.method, cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) }
  }
  return { ia: crearClienteIA(api), llamada }
}

describe('cliente de la clave de la IA (RF-82, RN-21, RNF-04)', () => {
  it('estado: GET /api/ia/estado y devuelve solo si hay clave', async () => {
    const json: EstadoIAJSON = { habilitada: true, clave: 'configurada', modelo: 'm', lote: 20 }
    const { ia, llamada } = armar(200, json)
    await expect(ia.estado()).resolves.toBe('configurada')
    expect(llamada()).toMatchObject({ metodo: 'GET' })
    expect(llamada().url).toMatch(/\/api\/ia\/estado$/)
  })

  it('ficha: el estado y cuándo se cargó la clave', async () => {
    const { ia } = armar(200, { habilitada: true, clave: 'rechazada', clave_cargada_en: '2026-12-23T11:02:00.000Z', modelo: 'm', lote: 20 })
    await expect(ia.ficha()).resolves.toEqual({ clave: 'rechazada', cargadaEn: '2026-12-23T11:02:00.000Z' })
  })

  it('guardar: PUT /api/ia/clave con clave y PIN en el cuerpo, nunca en la URL', async () => {
    const { ia, llamada } = armar(204)
    await expect(ia.guardarClave(CLAVE, PIN)).resolves.toBeUndefined()
    const l = llamada()
    expect(l.metodo).toBe('PUT')
    expect(l.url).toMatch(/\/api\/ia\/clave$/)
    expect(l.url).not.toContain(CLAVE)
    expect(l.url).not.toContain(PIN)
    expect(l.cuerpo).toEqual({ clave: CLAVE, pin: PIN })
  })

  it('borrar: POST /api/ia/clave/borrar con solo el PIN', async () => {
    const { ia, llamada } = armar(204)
    await ia.borrarClave(PIN)
    expect(llamada()).toMatchObject({ metodo: 'POST', cuerpo: { pin: PIN } })
    expect(llamada().url).toMatch(/\/api\/ia\/clave\/borrar$/)
  })

  it('PIN incorrecto: ErrorApi con el código del backend', async () => {
    const { ia } = armar(403, { error: { codigo: 'pin_incorrecto', mensaje: 'PIN incorrecto.' } })
    const e = await ia.guardarClave(CLAVE, '0000').catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('pin_incorrecto')
    expect((e as ErrorApi).message).not.toContain(CLAVE)
  })
})

describe('tarjeta «Clave de la IA» (RNF-04: nunca el valor)', () => {
  it.each([
    ['configurada', '✓ Clave cargada', 'exito', 'Cambiar clave', true],
    ['falta', '✕ Sin clave', 'neutra', 'Cargar clave', false],
    ['danada', '! No se puede leer', 'error', 'Cambiar clave', true],
  ] as const)('%s → %s', (estado, texto, tono, boton, borrar) => {
    const t = tarjetaClaveIA(estado)
    expect(t.insignia).toEqual({ tono, texto })
    expect(t.boton).toBe(boton)
    expect(t.puedeBorrar).toBe(borrar)
  })
})
