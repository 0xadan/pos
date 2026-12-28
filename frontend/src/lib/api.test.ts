// RNF-04 (cookie de sesión HttpOnly, mismo origen) y ADR 0003 (errores
// {"error":{"codigo","mensaje"}}): cliente HTTP de la interfaz. Plan T-PC1-08
// (a), "Frontend" (lib/api.ts): fetch al mismo origen con credentials
// 'same-origin'; 401 sin_sesion → estado "no emparejado"; sin red → "sin
// conexión"; respuesta no JSON → error genérico en castellano. fetch falso,
// sin red ni DOM. T-PC1-08 (a).
//
// Contrato que asumen estas pruebas (frontend/src/lib/api.ts):
//
//   export class ErrorApi extends Error { readonly codigo: string; readonly estado: number } // message = mensaje
//   export const MENSAJE_SIN_CONEXION = 'Sin conexión con el sistema.'
//   export const MENSAJE_GENERICO = 'Algo falló. Probá de nuevo.'
//   export interface Api { pedir<T>(metodo: string, ruta: string, cuerpo?: unknown): Promise<T> }
//   // ruta tiene que ser relativa ("/api/…"); 204 → undefined.
//   // Errores: ErrorApi(codigo, mensaje, estado). Sin red: codigo 'sin_conexion', estado 0.
//   // 401 con codigo sin_sesion: llama a alSinSesion() y tira ErrorApi('sin_sesion').
//   export function crearApi(op: { fetch: typeof fetch; alSinSesion?: () => void }): Api
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION, crearApi, pedirCrudo, sinAvisoDeConexion } from './api'

const SIN_SESION = {
  error: {
    codigo: 'sin_sesion',
    mensaje: 'Esta pantalla no está emparejada. Pedile al Dueño que la empareje.',
  },
}

function respuesta(estado: number, cuerpo?: unknown, tipo = 'application/json'): Response {
  if (cuerpo === undefined) return new Response(null, { status: estado })
  const texto = typeof cuerpo === 'string' ? cuerpo : JSON.stringify(cuerpo)
  return new Response(texto, { status: estado, headers: { 'Content-Type': tipo } })
}

function fetchFalso(...respuestas: Array<Response | Error>) {
  const f = vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) => {
    const r = respuestas.shift()
    if (r === undefined) throw new Error('fetch falso sin respuestas')
    if (r instanceof Error) throw r
    return r
  })
  return f
}

async function capturar(p: Promise<unknown>): Promise<ErrorApi> {
  try {
    await p
  } catch (e) {
    expect(e).toBeInstanceOf(ErrorApi)
    return e as ErrorApi
  }
  throw new Error('quería un ErrorApi y no falló')
}

describe('api: mismo origen y credenciales', () => {
  it('GET con URL relativa y credentials same-origin, devuelve el JSON', async () => {
    const f = fetchFalso(respuesta(200, { emparejado: false }))
    const api = crearApi({ fetch: f as unknown as typeof fetch })
    await expect(api.pedir('GET', '/api/sesion')).resolves.toEqual({ emparejado: false })
    expect(f).toHaveBeenCalledTimes(1)
    const [url, init] = f.mock.calls[0]
    expect(String(url)).toBe('/api/sesion')
    expect(init?.method).toBe('GET')
    expect(init?.credentials).toBe('same-origin')
    expect(init?.body ?? undefined).toBeUndefined()
  })

  it('POST manda JSON con Content-Type y el cuerpo serializado', async () => {
    const f = fetchFalso(respuesta(200, { emparejado: true }))
    const api = crearApi({ fetch: f as unknown as typeof fetch })
    await api.pedir('POST', '/api/sesion/emparejar', { pin: '7391' })
    const [, init] = f.mock.calls[0]
    expect(init?.method).toBe('POST')
    expect(init?.credentials).toBe('same-origin')
    expect(new Headers(init?.headers).get('Content-Type')).toBe('application/json')
    expect(JSON.parse(String(init?.body))).toEqual({ pin: '7391' })
  })

  it('204 sin cuerpo → undefined', async () => {
    const api = crearApi({ fetch: fetchFalso(respuesta(204)) as unknown as typeof fetch })
    await expect(api.pedir('PUT', '/api/ia/clave', { clave: 'x', pin: '7391' })).resolves.toBeUndefined()
  })

  it.each(['http://127.0.0.1:7070/api/sesion', 'https://evil.example/api', '//evil.example/api', 'api/sesion'])(
    'rechaza la ruta no relativa al origen %s sin llamar a fetch',
    async (ruta) => {
      const f = fetchFalso(respuesta(200, {}))
      const api = crearApi({ fetch: f as unknown as typeof fetch })
      await expect(api.pedir('GET', ruta)).rejects.toThrow()
      expect(f).not.toHaveBeenCalled()
    },
  )
})

describe('api: errores', () => {
  it('{error:{codigo,mensaje}} → ErrorApi con el mensaje del backend', async () => {
    const api = crearApi({
      fetch: fetchFalso(respuesta(403, { error: { codigo: 'pin_incorrecto', mensaje: 'PIN incorrecto.' } })) as unknown as typeof fetch,
    })
    const e = await capturar(api.pedir('POST', '/api/sesion/emparejar', { pin: '0000' }))
    expect(e.codigo).toBe('pin_incorrecto')
    expect(e.message).toBe('PIN incorrecto.')
    expect(e.estado).toBe(403)
  })

  it('401 sin_sesion → avisa "no emparejado" y tira sin_sesion', async () => {
    const alSinSesion = vi.fn()
    const api = crearApi({ fetch: fetchFalso(respuesta(401, SIN_SESION)) as unknown as typeof fetch, alSinSesion })
    const e = await capturar(api.pedir('GET', '/api/rubros'))
    expect(e.codigo).toBe('sin_sesion')
    expect(e.message).toBe(SIN_SESION.error.mensaje)
    expect(alSinSesion).toHaveBeenCalledTimes(1)
  })

  it('otro error no llama a alSinSesion', async () => {
    const alSinSesion = vi.fn()
    const api = crearApi({
      fetch: fetchFalso(respuesta(409, { error: { codigo: 'falta_dueno', mensaje: 'Primero configurá el PIN del Dueño.' } })) as unknown as typeof fetch,
      alSinSesion,
    })
    const e = await capturar(api.pedir('POST', '/api/sesion/emparejar', { pin: '7391' }))
    expect(e.codigo).toBe('falta_dueno')
    expect(alSinSesion).not.toHaveBeenCalled()
  })

  it('fallo de red → sin_conexion con mensaje en castellano', async () => {
    const api = crearApi({ fetch: fetchFalso(new TypeError('Failed to fetch')) as unknown as typeof fetch })
    const e = await capturar(api.pedir('GET', '/api/sesion'))
    expect(e.codigo).toBe('sin_conexion')
    expect(e.estado).toBe(0)
    expect(e.message).toBe(MENSAJE_SIN_CONEXION)
    expect(e.message).not.toMatch(/fetch/i)
  })

  it.each([
    ['HTML de un proxy', respuesta(502, '<html>Bad Gateway</html>', 'text/html')],
    ['JSON sin error', respuesta(500, { otra: 'cosa' })],
    ['JSON roto', respuesta(500, '{"error":', 'application/json')],
    ['vacío', respuesta(500)],
  ])('respuesta de error no reconocible (%s) → error genérico', async (_n, r) => {
    const api = crearApi({ fetch: fetchFalso(r) as unknown as typeof fetch })
    const e = await capturar(api.pedir('GET', '/api/sesion'))
    expect(e.codigo).toBe('error_interno')
    expect(e.message).toBe(MENSAJE_GENERICO)
    expect(e.message).not.toMatch(/Bad Gateway|JSON|Unexpected/)
  })

  it('200 con cuerpo no JSON → error genérico (no revienta con SyntaxError)', async () => {
    const api = crearApi({ fetch: fetchFalso(respuesta(200, '<html></html>', 'text/html')) as unknown as typeof fetch })
    const e = await capturar(api.pedir('GET', '/api/sesion'))
    expect(e.codigo).toBe('error_interno')
    expect(e.message).toBe(MENSAJE_GENERICO)
  })
})

// T-PC4-02 tanda 1, RN-21 (bloqueo de PIN, supuesto 3), HU-03: el 429 pin_bloqueado trae Retry-After (segundos).
// ErrorApi.reintentarEnSeg lo expone y `alBloqueoPin(seg)` avisa a la sesión para armar «Bloqueado hasta HH:MM».
describe('crearApi: 429 con Retry-After (T-PC4-02)', () => {
  const BLOQUEADO = { error: { codigo: 'pin_bloqueado', mensaje: 'Demasiados intentos. Probá de nuevo en 5 min.' } }
  const conEncabezado = (valor?: string) =>
    new Response(JSON.stringify(BLOQUEADO), {
      status: 429,
      headers: { 'Content-Type': 'application/json', ...(valor === undefined ? {} : { 'Retry-After': valor }) },
    })

  it('reintentarEnSeg trae los segundos del encabezado y avisa a alBloqueoPin', async () => {
    const alBloqueoPin = vi.fn()
    const api = crearApi({ fetch: fetchFalso(conEncabezado('300')) as unknown as typeof fetch, alBloqueoPin } as Parameters<typeof crearApi>[0])
    const e = await capturar(api.pedir('POST', '/api/operador', { usuario_id: 2, pin: '1234' }))
    expect(e).toMatchObject({ codigo: 'pin_bloqueado', estado: 429, reintentarEnSeg: 300 })
    expect(alBloqueoPin).toHaveBeenCalledTimes(1)
    expect(alBloqueoPin).toHaveBeenCalledWith(300)
  })
  it('sin encabezado Retry-After no inventa segundos ni avisa', async () => {
    const alBloqueoPin = vi.fn()
    const api = crearApi({ fetch: fetchFalso(conEncabezado()) as unknown as typeof fetch, alBloqueoPin } as Parameters<typeof crearApi>[0])
    const e = await capturar(api.pedir('POST', '/api/operador', { usuario_id: 2, pin: '1234' }))
    expect(e.codigo).toBe('pin_bloqueado')
    expect((e as unknown as { reintentarEnSeg?: number }).reintentarEnSeg).toBeUndefined()
    expect(alBloqueoPin).not.toHaveBeenCalled()
  })
  it('un 403 pin_incorrecto no trae reintentarEnSeg y no avisa', async () => {
    const alBloqueoPin = vi.fn()
    const api = crearApi({
      fetch: fetchFalso(respuesta(403, { error: { codigo: 'pin_incorrecto', mensaje: 'PIN incorrecto.' } })) as unknown as typeof fetch,
      alBloqueoPin,
    } as Parameters<typeof crearApi>[0])
    const e = await capturar(api.pedir('POST', '/api/operador', { usuario_id: 2, pin: '0000' }))
    expect((e as unknown as { reintentarEnSeg?: number }).reintentarEnSeg).toBeUndefined()
    expect(alBloqueoPin).not.toHaveBeenCalled()
  })
})

describe('pedirCrudo (T-PC5-03)', () => {
  it('200 devuelve el Blob y manda el cuerpo y el tipo tal cual', async () => {
    const f = fetchFalso(respuesta(200, '%PDF-', 'application/pdf'))
    const cuerpo = new Blob([new Uint8Array([1, 2, 3])], { type: 'image/png' })
    const b = await pedirCrudo(f as unknown as typeof fetch, 'POST', '/api/carteles/imprimir?copias=1', cuerpo, 'image/png')
    expect(await b.text()).toBe('%PDF-')
    const [url, init] = f.mock.calls[0]
    expect(url).toBe('/api/carteles/imprimir?copias=1')
    expect(init?.method).toBe('POST')
    expect(init?.credentials).toBe('same-origin')
    expect((init?.headers as Record<string, string>)['Content-Type']).toBe('image/png')
    expect(init?.body).toBe(cuerpo)
  })

  it('409 con JSON tira ErrorApi con codigo, mensaje y estado', async () => {
    const f = fetchFalso(respuesta(409, { error: { codigo: 'cola_llena', mensaje: 'Hay 20 carteles en la cola.' } }))
    const e = await capturar(pedirCrudo(f as unknown as typeof fetch, 'POST', '/api/carteles/pdf', '{}', 'application/json'))
    expect(e.codigo).toBe('cola_llena')
    expect(e.message).toBe('Hay 20 carteles en la cola.')
    expect(e.estado).toBe(409)
  })

  it('error sin JSON válido es genérico y sin red es sin_conexion', async () => {
    const f = fetchFalso(respuesta(500, 'boom', 'text/plain'), new TypeError('failed'))
    const e1 = await capturar(pedirCrudo(f as unknown as typeof fetch, 'GET', '/api/x'))
    expect(e1.codigo).toBe('error_interno')
    expect(e1.message).toBe(MENSAJE_GENERICO)
    const e2 = await capturar(pedirCrudo(f as unknown as typeof fetch, 'GET', '/api/x'))
    expect(e2.codigo).toBe('sin_conexion')
    expect(e2.estado).toBe(0)
  })

  it('rechaza rutas fuera del origen', async () => {
    const f = fetchFalso()
    await expect(pedirCrudo(f as unknown as typeof fetch, 'GET', '//otro.com/x')).rejects.toThrow()
  })
})

// RF-56 (T-PC5-04, tanda 1): el cuerpo puede ser un Blob (la foto va cruda, no en JSON).
describe('api: cuerpo binario (RF-56)', () => {
  it('un Blob va crudo con su propio Content-Type', async () => {
    const f = fetchFalso(respuesta(200, { ok: true }))
    const api = crearApi({ fetch: f as unknown as typeof fetch })
    const blob = new Blob([new Uint8Array([1, 2, 3])], { type: 'image/png' })
    await api.pedir('POST', '/api/productos/12/foto', blob)
    const [, init] = f.mock.calls[0]
    expect(init?.body).toBe(blob)
    const h = init?.headers as Record<string, string>
    expect(h['Content-Type']).toBe('image/png')
    expect(h.Accept).toBe('application/json')
  })

  it('un Blob sin tipo va como application/octet-stream', async () => {
    const f = fetchFalso(respuesta(200, { ok: true }))
    const api = crearApi({ fetch: f as unknown as typeof fetch })
    await api.pedir('POST', '/api/productos/12/foto', new Blob([new Uint8Array([1])]))
    const h = f.mock.calls[0][1]?.headers as Record<string, string>
    expect(h['Content-Type']).toBe('application/octet-stream')
  })

  it('un objeto sigue yendo como JSON', async () => {
    const f = fetchFalso(respuesta(200, { ok: true }))
    const api = crearApi({ fetch: f as unknown as typeof fetch })
    await api.pedir('POST', '/api/x', { a: 1 })
    const [, init] = f.mock.calls[0]
    expect(init?.body).toBe('{"a":1}')
    expect((init?.headers as Record<string, string>)['Content-Type']).toBe('application/json')
  })
})

// RF-83 (T-PC6-09): un FormData va tal cual, sin Content-Type (el navegador pone el boundary).
describe('api: multipart', () => {
  it('un FormData no lleva Content-Type propio', async () => {
    const f = fetchFalso(respuesta(200, { ok: true }))
    const api = crearApi({ fetch: f as unknown as typeof fetch })
    const fd = new FormData()
    fd.append('texto', 'hola')
    await api.pedir('POST', '/api/asistente/mensajes', fd)
    const [, init] = f.mock.calls[0]
    expect(init?.body).toBe(fd)
    const h = init?.headers as Record<string, string>
    expect(h.Accept).toBe('application/json')
    expect(h).not.toHaveProperty('Content-Type')
  })
})

// ADR 0133, auditoría 2026-12-26 (N-20, N-25): la API avisa cuándo el backend aceptó un pedido con PIN y cuándo el
// pedido falló por otra cosa (el PIN pudo ser bueno y el Dueño haber quedado verificado igual).
describe('api: avisos de PIN (ADR 0133)', () => {
  const armar = (r: Response) => {
    const alPinAceptado = vi.fn()
    const alErrorConPin = vi.fn()
    const api = crearApi({ fetch: fetchFalso(r) as unknown as typeof fetch, alPinAceptado, alErrorConPin })
    return { api, alPinAceptado, alErrorConPin }
  }
  const error = (codigo: string) => ({ error: { codigo, mensaje: 'x' } })

  it('2xx con PIN: avisa que se aceptó', async () => {
    const t = armar(respuesta(200, { ok: true }))
    await t.api.pedir('POST', '/api/x', { pin: '1234' })
    expect(t.alPinAceptado).toHaveBeenCalledTimes(1)
    expect(t.alErrorConPin).not.toHaveBeenCalled()
  })
  it('2xx sin PIN o con el PIN vacío: no avisa nada', async () => {
    for (const cuerpo of [{ a: 1 }, { pin: '' }, undefined]) {
      const t = armar(respuesta(200, { ok: true }))
      await t.api.pedir('POST', '/api/x', cuerpo)
      expect(t.alPinAceptado).not.toHaveBeenCalled()
      expect(t.alErrorConPin).not.toHaveBeenCalled()
    }
  })
  it('error que no es de PIN, con PIN (409 pago_anotado, 502 de Mercado Pago): avisa para releer el operador', async () => {
    for (const [estado, codigo] of [[409, 'pago_anotado'], [502, 'mp_rechazo'], [400, 'dato_invalido']] as const) {
      const t = armar(respuesta(estado, error(codigo)))
      await expect(t.api.pedir('POST', '/api/x', { pin: '1234' })).rejects.toMatchObject({ codigo })
      expect(t.alErrorConPin).toHaveBeenCalledTimes(1)
      expect(t.alPinAceptado).not.toHaveBeenCalled()
    }
  })
  it('error de PIN (incorrecto, requerido, formato, bloqueado): no avisa', async () => {
    for (const [estado, codigo] of [[403, 'pin_incorrecto'], [409, 'pin_requerido'], [400, 'pin_formato'], [429, 'pin_bloqueado']] as const) {
      const t = armar(respuesta(estado, error(codigo)))
      await expect(t.api.pedir('POST', '/api/x', { pin: '1234' })).rejects.toMatchObject({ codigo })
      expect(t.alErrorConPin).not.toHaveBeenCalled()
    }
  })
  it('error sin PIN en el pedido: no avisa', async () => {
    const t = armar(respuesta(409, error('pago_anotado')))
    await expect(t.api.pedir('POST', '/api/x', { a: 1 })).rejects.toMatchObject({ codigo: 'pago_anotado' })
    expect(t.alErrorConPin).not.toHaveBeenCalled()
  })
})

// Auditoría 2026-12-26, F-021 / U-005: al volver la conexión, solo se saca el aviso que decía que no la había.
describe('sinAvisoDeConexion (F-021)', () => {
  it('saca «Sin conexión con el sistema.» y deja cualquier otro texto', () => {
    expect(sinAvisoDeConexion(MENSAJE_SIN_CONEXION)).toBeNull()
    expect(sinAvisoDeConexion('El monto no alcanza.')).toBe('El monto no alcanza.')
    expect(sinAvisoDeConexion(null)).toBeNull()
  })
})

// B-059, F-047 (auditoría 2026-12-26): otro 429 con espera (un límite de pedidos) no bloquea el teclado del PIN.
describe('api: 429 que no es del PIN', () => {
  it('no avisa a alBloqueoPin', async () => {
    const alBloqueoPin = vi.fn()
    const otro = new Response(JSON.stringify({ error: { codigo: 'limite_pedidos', mensaje: 'Esperá un momento.' } }), {
      status: 429,
      headers: { 'Content-Type': 'application/json', 'Retry-After': '30' },
    })
    const api = crearApi({ fetch: fetchFalso(otro) as unknown as typeof fetch, alBloqueoPin })
    const e = await capturar(api.pedir('POST', '/api/caja/ticket/escanear', {}))
    expect(e.codigo).toBe('limite_pedidos')
    expect(alBloqueoPin).not.toHaveBeenCalled()
  })
})
