// T-AND1-01 tanda 3. RF-23 RN-21 CP-103 CP-104: cliente de /api/dispositivos (Configuración › Dispositivos) y la cuenta
// del código. El PIN viaja en el cuerpo y no se guarda.
//
// Contrato (frontend/src/lib/dispositivosApi.ts):
//   crearClienteDispositivos(api): { listar(), pedirCodigo(pin), anularCodigo(), baja(id, pin) }, en camelCase.
//   segundosQueFaltan(venceEn: string, ahoraMs: number): number   // segundos hacia arriba, nunca negativo
//   textoCuenta(segundos: number): string                         // «9:42»
//   codigoAgrupado(codigo: string): string                        // «482 913»
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { codigoAgrupado, crearClienteDispositivos, segundosQueFaltan, textoCuenta } from './dispositivosApi'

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
  return { dispositivos: crearClienteDispositivos(api), llamada, f }
}

const LISTA = {
  acceso: { estado: 'listo', direccion: 'https://caja.elmolino.ts.net' },
  codigo_vence_en: null,
  dispositivos: [
    { id: 3, nombre: 'Celular de Carlos', vinculado_en: '2026-12-12T13:00:00Z', ultimo_uso: '2026-12-29T20:32:00Z' },
    { id: 4, nombre: 'Celular de Ana', vinculado_en: '2026-12-20T13:00:00Z', ultimo_uso: null },
  ],
}

describe('cliente de dispositivos (RF-23)', () => {
  it('listar: GET /api/dispositivos y campos en camelCase', async () => {
    const { dispositivos, llamada } = armar(200, LISTA)
    const r = await dispositivos.listar()
    expect(llamada()).toEqual({ url: '/api/dispositivos', metodo: 'GET', cuerpo: undefined })
    expect(r).toEqual({
      acceso: { estado: 'listo', direccion: 'https://caja.elmolino.ts.net' },
      codigoVenceEn: null,
      dispositivos: [
        { id: 3, nombre: 'Celular de Carlos', vinculadoEn: '2026-12-12T13:00:00Z', ultimoUso: '2026-12-29T20:32:00Z' },
        { id: 4, nombre: 'Celular de Ana', vinculadoEn: '2026-12-20T13:00:00Z', ultimoUso: null },
      ],
    })
  })

  it.each(['listo', 'sin_configurar', 'con_problema'])('listar: estado del acceso %s y código vigente', async (estado) => {
    const { dispositivos } = armar(200, { acceso: { estado, direccion: '' }, codigo_vence_en: '2026-12-29T20:10:00Z', dispositivos: [] })
    const r = await dispositivos.listar()
    expect(r.acceso.estado).toBe(estado)
    expect(r.codigoVenceEn).toBe('2026-12-29T20:10:00Z')
    expect(r.dispositivos).toEqual([])
  })

  it('pedirCodigo: POST con el PIN; CP-103 devuelve código, enlace, vencimiento y QR', async () => {
    const { dispositivos, llamada } = armar(201, { codigo: '482913', enlace: 'https://caja.elmolino.ts.net/#vincular=482913', vence_en: '2026-12-29T20:10:00Z', qr: ['101', '010', '101'] })
    const r = await dispositivos.pedirCodigo(PIN)
    expect(llamada()).toEqual({ url: '/api/dispositivos/codigo', metodo: 'POST', cuerpo: { pin: PIN } })
    expect(r).toEqual({ codigo: '482913', enlace: 'https://caja.elmolino.ts.net/#vincular=482913', venceEn: '2026-12-29T20:10:00Z', qr: ['101', '010', '101'] })
  })

  it('pedirCodigo: una respuesta sin QR no se da por buena', async () => {
    const { dispositivos } = armar(201, { codigo: '482913', enlace: 'x', vence_en: '2026-12-29T20:10:00Z' })
    await expect(dispositivos.pedirCodigo(PIN)).rejects.toBeInstanceOf(ErrorApi)
  })

  it('pedirCodigo con el acceso sin preparar: el error llega con su texto y sin reintentar', async () => {
    const mensaje = 'Falta preparar en esta PC el acceso desde el celular.'
    const { dispositivos, f } = armar(409, { error: { codigo: 'acceso_sin_configurar', mensaje } })
    await expect(dispositivos.pedirCodigo(PIN)).rejects.toMatchObject({ codigo: 'acceso_sin_configurar', message: mensaje })
    expect(f).toHaveBeenCalledTimes(1)
  })

  it('anularCodigo: POST /api/dispositivos/codigo/anular, 204', async () => {
    const { dispositivos, llamada } = armar(204)
    await dispositivos.anularCodigo()
    expect(llamada()).toMatchObject({ url: '/api/dispositivos/codigo/anular', metodo: 'POST' })
  })

  it('CP-104 baja: POST /api/dispositivos/{id}/baja con el PIN', async () => {
    const { dispositivos, llamada } = armar(204)
    await dispositivos.baja(4, PIN)
    expect(llamada()).toEqual({ url: '/api/dispositivos/4/baja', metodo: 'POST', cuerpo: { pin: PIN } })
  })
})

describe('cuenta del código (10 minutos, sale de vence_en)', () => {
  const VENCE = '2026-12-29T20:10:00Z'
  const a = (t: string) => Date.parse(t)

  it.each([
    ['2026-12-29T20:00:00Z', 600, '10:00'],
    ['2026-12-29T20:00:18Z', 582, '9:42'],
    ['2026-12-29T20:09:00.500Z', 60, '1:00'],
    ['2026-12-29T20:09:59.001Z', 1, '0:01'],
    ['2026-12-29T20:10:00Z', 0, '0:00'],
    ['2026-12-29T21:00:00Z', 0, '0:00'],
  ])('a las %s faltan %i s («%s»)', (ahora, segundos, texto) => {
    expect(segundosQueFaltan(VENCE, a(ahora))).toBe(segundos)
    expect(textoCuenta(segundos)).toBe(texto)
  })

  it('el código se muestra en dos grupos de tres, sin perder ceros', () => {
    expect(codigoAgrupado('482913')).toBe('482 913')
    expect(codigoAgrupado('004021')).toBe('004 021')
  })
})
