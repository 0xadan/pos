// T-AND1-01 tanda 4. RF-23 RF-26 CP-103 CP-104: cliente HTTP de la app del celular. La PC apagada se ve como «Sin
// conexión con el local.» y nunca borra lo del celular; la llave del Dueño vive solo en memoria.
//
// Contrato (frontend/src/celular/lib/apiCelular.ts):
//   ESPERA_MS = 8000 (con setTimeout + AbortController: AbortSignal.timeout no se puede probar con relojes falsos)
//   crearApiCelular({ fetch, alNoVinculado }): { sesion(), personas(), vincular(codigo, nombre),
//     entrar(usuarioId, pin) /* devuelve el operador, nunca la llave */, salir(), olvidarLlave() }
//   Los errores son ErrorApi (lib/api); sin conexión: codigo 'sin_conexion'.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { ESPERA_MS, crearApiCelular } from './apiCelular'

const SIN_CONEXION = 'Sin conexión con el local.'
const LLAVE = 'llave-secreta-del-duenio'

function respuesta(estado: number, cuerpo?: unknown): Response {
  const texto = cuerpo === undefined ? null : typeof cuerpo === 'string' ? cuerpo : JSON.stringify(cuerpo)
  return new Response(texto, { status: estado })
}
const error = (estado: number, codigo: string, mensaje = 'x') => respuesta(estado, { error: { codigo, mensaje } })

function armar(...respuestas: Array<Response | Error>) {
  const f = vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) => {
    const r = respuestas.shift() ?? respuesta(204)
    if (r instanceof Error) throw r
    return r
  })
  const alNoVinculado = vi.fn()
  const api = crearApiCelular({ fetch: f as unknown as typeof fetch, alNoVinculado })
  const pedido = (n: number) => {
    const [url, init] = f.mock.calls[n]
    return {
      url: String(url),
      metodo: init?.method ?? 'GET',
      llave: new Headers(init?.headers).get('X-Pos-Llave'),
      cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)),
    }
  }
  return { api, f, alNoVinculado, pedido }
}

const fallo = async (p: Promise<unknown>): Promise<ErrorApi> => {
  const e = await p.then(
    () => null,
    (x: unknown) => x,
  )
  expect(e).toBeInstanceOf(ErrorApi)
  return e as ErrorApi
}

describe('pedidos del contrato', () => {
  it('sesion, personas, vincular y salir', async () => {
    const { api, pedido } = armar(
      respuesta(200, { nombre: 'Celular de Marta', operador: { usuario_id: 2, nombre: 'Marta', rol: 'ENCARGADO', vista_simple: true } }),
      respuesta(200, { personas: [{ id: 1, nombre: 'Adán', rol: 'DUENO' }] }),
      respuesta(201, { nombre: 'Celular de Marta' }),
      respuesta(204),
    )
    expect(await api.sesion()).toEqual({ nombre: 'Celular de Marta', operador: { usuarioId: 2, nombre: 'Marta', rol: 'ENCARGADO', vistaSimple: true } })
    expect(await api.personas()).toEqual([{ id: 1, nombre: 'Adán', rol: 'DUENO' }])
    expect(await api.vincular('482913', 'Celular de Marta')).toEqual({ nombre: 'Celular de Marta' })
    await api.salir()
    expect(pedido(0)).toMatchObject({ url: '/api/celular/sesion', metodo: 'GET' })
    expect(pedido(1)).toMatchObject({ url: '/api/celular/personas', metodo: 'GET' })
    expect(pedido(2)).toMatchObject({ url: '/api/celular/vincular', metodo: 'POST', cuerpo: { codigo: '482913', nombre: 'Celular de Marta' } })
    expect(pedido(3)).toMatchObject({ url: '/api/celular/operador/salir', metodo: 'POST' })
  })

  it('sesion sin operador: operador null', async () => {
    const { api } = armar(respuesta(200, { nombre: 'Celular de Marta', operador: null }))
    expect((await api.sesion()).operador).toBeNull()
  })

  it.each([
    [403, 'codigo_invalido', 'Ese código no sirve o ya venció. Pedí otro en la PC.'],
    [409, 'nombre_repetido', 'Ya hay un celular con ese nombre. Poné otro.'],
    [400, 'nombre_invalido', 'Escribí un nombre de hasta 40 letras.'],
    [403, 'no_desde_celular', 'Eso se hace en la PC del local.'],
  ])('%i %s: llega el texto del servidor y no borra nada', async (estado, codigo, mensaje) => {
    const { api, alNoVinculado } = armar(error(estado, codigo, mensaje))
    const e = await fallo(api.vincular('482913', 'Celular de Marta'))
    expect([e.codigo, e.message]).toEqual([codigo, mensaje])
    expect(alNoVinculado).not.toHaveBeenCalled()
  })
})

describe('sin conexión con el local', () => {
  beforeEach(() => void vi.useFakeTimers())
  afterEach(() => void vi.useRealTimers())

  // «tailscale serve» contesta 502 con el servicio detenido: el fetch no falla solo.
  it.each([502, 503, 504])('un %i es «Sin conexión con el local.» y no borra lo del celular', async (estado) => {
    const { api, alNoVinculado } = armar(respuesta(estado, '<html>Bad Gateway</html>'))
    const e = await fallo(api.sesion())
    expect([e.codigo, e.message]).toEqual(['sin_conexion', SIN_CONEXION])
    expect(alNoVinculado).not.toHaveBeenCalled()
  })

  it('la red caída es lo mismo, y no se reintenta solo', async () => {
    const { api, f, alNoVinculado } = armar(new TypeError('Failed to fetch'))
    const e = await fallo(api.vincular('482913', 'Celular de Marta'))
    expect([e.codigo, e.message]).toEqual(['sin_conexion', SIN_CONEXION])
    expect(f).toHaveBeenCalledTimes(1)
    expect(alNoVinculado).not.toHaveBeenCalled()
  })

  it('sin respuesta corta a los 8 s, no a los 7,999', async () => {
    const f = vi.fn(
      (_url: RequestInfo | URL, init?: RequestInit) =>
        new Promise<Response>((_, rechazar) => init?.signal?.addEventListener('abort', () => rechazar(new DOMException('cortado', 'AbortError')))),
    )
    const alNoVinculado = vi.fn()
    const api = crearApiCelular({ fetch: f as unknown as typeof fetch, alNoVinculado })
    let e: unknown = null
    void api.sesion().catch((x: unknown) => (e = x))
    await vi.advanceTimersByTimeAsync(7_999)
    expect(e).toBeNull()
    await vi.advanceTimersByTimeAsync(1)
    expect(e).toMatchObject({ codigo: 'sin_conexion', message: SIN_CONEXION })
    expect(ESPERA_MS).toBe(8_000)
    expect(alNoVinculado).not.toHaveBeenCalled()
  })

  it('con respuesta a tiempo no queda ningún temporizador suelto', async () => {
    const { api } = armar(respuesta(200, { nombre: 'x', operador: null }))
    await api.sesion()
    expect(vi.getTimerCount()).toBe(0)
  })
})

describe('celular dado de baja', () => {
  it('CP-104: solo un 401 «celular_no_vinculado» avisa que hay que borrar', async () => {
    const { api, alNoVinculado } = armar(error(401, 'celular_no_vinculado'))
    expect((await fallo(api.sesion())).codigo).toBe('celular_no_vinculado')
    expect(alNoVinculado).toHaveBeenCalledTimes(1)
  })

  it.each([
    ['401 con otro código', error(401, 'sin_sesion')],
    ['401 sin JSON', respuesta(401, 'Unauthorized')],
    ['403 con ese código', error(403, 'celular_no_vinculado')],
    ['403 sin_operador', error(403, 'sin_operador')],
    ['500', error(500, 'interno')],
    ['502 que dice celular_no_vinculado', error(502, 'celular_no_vinculado')],
  ])('%s no borra nada', async (_, r) => {
    const { api, alNoVinculado } = armar(r)
    await fallo(api.sesion())
    expect(alNoVinculado).not.toHaveBeenCalled()
  })
})

describe('llave del Dueño (solo en memoria)', () => {
  const entrada = () => respuesta(200, { operador: { usuario_id: 1, nombre: 'Adán', rol: 'DUENO' }, llave: LLAVE })
  const sesion = () => respuesta(200, { nombre: 'x', operador: null })
  const escrituras: string[] = []

  beforeEach(() => {
    escrituras.length = 0
    const almacen = { getItem: () => null, setItem: (k: string, v: string) => void escrituras.push(k + v), removeItem: () => undefined }
    vi.stubGlobal('localStorage', almacen)
    vi.stubGlobal('sessionStorage', almacen)
    vi.stubGlobal('indexedDB', { open: () => void escrituras.push('indexedDB') })
  })
  afterEach(() => void vi.unstubAllGlobals())

  it('viaja en X-Pos-Llave desde el PIN; no se guarda, no va en la URL y no se devuelve', async () => {
    const { api, pedido } = armar(entrada(), sesion(), sesion())
    const op = await api.entrar(1, '7391')
    expect(op).toEqual({ usuarioId: 1, nombre: 'Adán', rol: 'DUENO' })
    expect(JSON.stringify(op)).not.toContain(LLAVE)
    await api.sesion()
    await api.sesion()
    expect(pedido(0)).toMatchObject({ url: '/api/celular/operador', metodo: 'POST', llave: null, cuerpo: { usuario_id: 1, pin: '7391' } })
    expect([pedido(1).llave, pedido(2).llave]).toEqual([LLAVE, LLAVE])
    for (const n of [0, 1, 2]) expect(pedido(n).url).not.toContain(LLAVE)
    expect(escrituras).toEqual([])
  })

  it('otro cliente (la app se cerró y volvió a abrir) no la tiene', async () => {
    const primero = armar(entrada())
    await primero.api.entrar(1, '7391')
    const segundo = armar(sesion())
    await segundo.api.sesion()
    expect(segundo.pedido(0).llave).toBeNull()
  })

  it.each(['salir', 'olvidarLlave'] as const)('%s la olvida', async (como) => {
    const { api, f, pedido } = armar(entrada())
    await api.entrar(1, '7391')
    await api[como]()
    await api.salir()
    expect(pedido(f.mock.calls.length - 1).llave).toBeNull()
  })

  it('entrar un Cajero (sin llave) olvida la del Dueño', async () => {
    const { api, pedido } = armar(entrada(), respuesta(200, { operador: { usuario_id: 2, nombre: 'Marta', rol: 'CAJERO' } }), sesion())
    await api.entrar(1, '7391')
    await api.entrar(2, '4321')
    await api.sesion()
    expect(pedido(2).llave).toBeNull()
  })
})
