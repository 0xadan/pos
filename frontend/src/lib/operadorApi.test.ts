// RF-32, RN-21, HU-03 (@PC-4): cliente HTTP del operador y de los usuarios (T-PC4-02, tanda 1). Sobre crearApi con
// fetch falso: rutas, cuerpos, mapeo a camelCase y errores del contrato (403 pin_incorrecto, 429 pin_bloqueado
// con Retry-After, 400 pin_formato).
//
// Contrato que asumen estas pruebas (frontend/src/lib/operadorApi.ts; «Contrato de la API» de 02-plan.md):
//   export interface UsuarioLista { id: number; nombre: string; rol: 'DUENO' | 'CAJERO'; bloqueadoHasta: string | null }
//   export interface ClienteOperador {
//     obtener(): Promise<Operador>                                    // GET /api/operador → {operador:{usuario_id,nombre,rol,dueno_verificado}}
//     cambiar(usuarioId: number, pin: string): Promise<Operador>      // POST /api/operador {usuario_id, pin}
//     salir(): Promise<Operador>                                      // POST /api/operador/salir (sin cuerpo)
//     listarUsuarios(): Promise<UsuarioLista[]>                       // GET /api/usuarios → {usuarios:[…bloqueado_hasta]}
//     crear(nombre: string, pinCajero: string, pin: string): Promise<UsuarioLista>   // POST /api/usuarios → 201 {usuario}
//     baja(id: number, pin: string): Promise<void>                    // POST /api/usuarios/{id}/baja {pin} → 204
//     cambiarPin(id: number, pinNuevo: string, pin: string): Promise<void>  // POST /api/usuarios/{id}/pin {pin_nuevo, pin} → 204
//   }
//   export function crearClienteOperador(api: Api): ClienteOperador
//   ErrorApi.reintentarEnSeg: number | undefined (del encabezado Retry-After del 429; ver api.test.ts)
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteOperador } from './operadorApi'

function json(estado: number, cuerpo?: unknown, cabeceras: Record<string, string> = {}): Response {
  if (cuerpo === undefined) return new Response(null, { status: estado, headers: cabeceras })
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json', ...cabeceras } })
}
function cliente(...respuestas: Response[]) {
  const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => {
    const r = respuestas.shift()
    if (!r) throw new Error('fetch falso sin respuestas')
    return r
  })
  return { c: crearClienteOperador(crearApi({ fetch: f as unknown as typeof fetch })), f }
}
const cuerpoDe = (f: ReturnType<typeof cliente>['f'], n = 0) => JSON.parse(String(f.mock.calls[n]![1]!.body))
const OP_ANA = { operador: { usuario_id: 2, nombre: 'Ana', rol: 'CAJERO', dueno_verificado: false } }
const OP_DUENO = { operador: { usuario_id: 1, nombre: 'Dueño', rol: 'DUENO', dueno_verificado: true } }

describe('operadorApi: operador (RF-32, HU-03)', () => {
  it('obtener: GET /api/operador y mapeo a camelCase', async () => {
    const { c, f } = cliente(json(200, OP_DUENO))
    expect(await c.obtener()).toEqual({ usuarioId: 1, nombre: 'Dueño', rol: 'DUENO', duenoVerificado: true })
    expect(f.mock.calls[0]![0]).toBe('/api/operador')
    expect(f.mock.calls[0]![1]!.method).toBe('GET')
  })
  it('cambiar: POST /api/operador con el PIN del elegido', async () => {
    const { c, f } = cliente(json(200, OP_ANA))
    expect(await c.cambiar(2, '4321')).toEqual({ usuarioId: 2, nombre: 'Ana', rol: 'CAJERO', duenoVerificado: false })
    expect(f.mock.calls[0]![0]).toBe('/api/operador')
    expect(f.mock.calls[0]![1]!.method).toBe('POST')
    expect(cuerpoDe(f)).toEqual({ usuario_id: 2, pin: '4321' })
  })
  it('cambiar: 403 pin_incorrecto llega como ErrorApi con el mensaje del backend', async () => {
    const { c } = cliente(json(403, { error: { codigo: 'pin_incorrecto', mensaje: 'PIN incorrecto.' } }))
    const e = await c.cambiar(2, '0000').catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect(e).toMatchObject({ codigo: 'pin_incorrecto', estado: 403, message: 'PIN incorrecto.' })
  })
  it('cambiar: 429 pin_bloqueado trae Retry-After en reintentarEnSeg', async () => {
    const { c } = cliente(json(429, { error: { codigo: 'pin_bloqueado', mensaje: 'Demasiados intentos. Probá de nuevo en 5 min.' } }, { 'Retry-After': '300' }))
    const e = (await c.cambiar(2, '4321').catch((x: unknown) => x)) as ErrorApi
    expect(e).toMatchObject({ codigo: 'pin_bloqueado', estado: 429, reintentarEnSeg: 300 })
  })
  it('cambiar: 400 pin_formato', async () => {
    const { c } = cliente(json(400, { error: { codigo: 'pin_formato', mensaje: 'El PIN tiene que tener de 4 a 8 números.' } }))
    await expect(c.cambiar(2, '12')).rejects.toMatchObject({ codigo: 'pin_formato', message: 'El PIN tiene que tener de 4 a 8 números.' })
  })
  it('salir: POST /api/operador/salir sin cuerpo y devuelve el operador', async () => {
    const { c, f } = cliente(json(200, { operador: { ...OP_DUENO.operador, dueno_verificado: false } }))
    expect(await c.salir()).toMatchObject({ usuarioId: 1, duenoVerificado: false })
    expect(f.mock.calls[0]![0]).toBe('/api/operador/salir')
    expect(f.mock.calls[0]![1]!.method).toBe('POST')
    expect(f.mock.calls[0]![1]!.body).toBeUndefined()
  })
  it('sin conexión: ErrorApi sin_conexion', async () => {
    const f = vi.fn(async () => {
      throw new TypeError('red')
    })
    const c = crearClienteOperador(crearApi({ fetch: f as unknown as typeof fetch }))
    await expect(c.obtener()).rejects.toMatchObject({ codigo: 'sin_conexion', estado: 0 })
  })
})

describe('operadorApi: usuarios (RN-21)', () => {
  it('listarUsuarios: GET /api/usuarios, bloqueado_hasta a bloqueadoHasta', async () => {
    const { c, f } = cliente(
      json(200, {
        usuarios: [
          { id: 1, nombre: 'Dueño', rol: 'DUENO', bloqueado_hasta: null },
          { id: 2, nombre: 'Ana', rol: 'CAJERO', bloqueado_hasta: null },
          { id: 3, nombre: 'Marta', rol: 'CAJERO', bloqueado_hasta: '2026-12-14T15:05:00.000Z' },
        ],
      }),
    )
    expect(await c.listarUsuarios()).toEqual([
      { id: 1, nombre: 'Dueño', rol: 'DUENO', bloqueadoHasta: null },
      { id: 2, nombre: 'Ana', rol: 'CAJERO', bloqueadoHasta: null },
      { id: 3, nombre: 'Marta', rol: 'CAJERO', bloqueadoHasta: '2026-12-14T15:05:00.000Z' },
    ])
    expect(f.mock.calls[0]![0]).toBe('/api/usuarios')
  })
  it('crear: POST /api/usuarios con nombre, pin_cajero y pin del Dueño (vacío con verificado)', async () => {
    const { c, f } = cliente(json(201, { usuario: { id: 4, nombre: 'Lucas', rol: 'CAJERO', bloqueado_hasta: null } }))
    expect(await c.crear('Lucas', '4321', '')).toEqual({ id: 4, nombre: 'Lucas', rol: 'CAJERO', bloqueadoHasta: null })
    expect(cuerpoDe(f)).toEqual({ nombre: 'Lucas', rol: 'CAJERO', pin_cajero: '4321', pin: '' })
  })
  // RF-26 (T-AND1-04): el rol elegido viaja y el encargado llega con la vista simple prendida.
  it('crear: un encargado manda rol ENCARGADO y mapea vista_simple', async () => {
    const { c, f } = cliente(json(201, { usuario: { id: 5, nombre: 'Elsa', rol: 'ENCARGADO', bloqueado_hasta: null, vista_simple: true } }))
    expect(await c.crear('Elsa', '4321', '7391', 'ENCARGADO')).toEqual({ id: 5, nombre: 'Elsa', rol: 'ENCARGADO', bloqueadoHasta: null, vistaSimple: true })
    expect(cuerpoDe(f)).toEqual({ nombre: 'Elsa', rol: 'ENCARGADO', pin_cajero: '4321', pin: '7391' })
  })
  // RF-99, RN-21 (T-AND1-04): prender o apagar la vista simple.
  it('fijarVistaSimple: PUT /api/usuarios/{id}/vista-simple con vista_simple y pin', async () => {
    const { c, f } = cliente(json(204), json(204))
    await expect(c.fijarVistaSimple(3, false, '7391')).resolves.toBeUndefined()
    await c.fijarVistaSimple(3, true, '')
    expect(f.mock.calls[0]![0]).toBe('/api/usuarios/3/vista-simple')
    expect(f.mock.calls[0]![1]!.method).toBe('PUT')
    expect(cuerpoDe(f)).toEqual({ vista_simple: false, pin: '7391' })
    expect(cuerpoDe(f, 1)).toEqual({ vista_simple: true, pin: '' })
  })
  it('crear: 409 nombre_repetido', async () => {
    const { c } = cliente(json(409, { error: { codigo: 'nombre_repetido', mensaje: 'Ya hay un usuario activo con ese nombre.' } }))
    await expect(c.crear('Ana', '4321', '')).rejects.toMatchObject({ codigo: 'nombre_repetido', estado: 409 })
  })
  it('baja: POST /api/usuarios/{id}/baja con el pin y 204 sin cuerpo', async () => {
    const { c, f } = cliente(json(204))
    await expect(c.baja(3, '7391')).resolves.toBeUndefined()
    expect(f.mock.calls[0]![0]).toBe('/api/usuarios/3/baja')
    expect(cuerpoDe(f)).toEqual({ pin: '7391' })
  })
  it('cambiarPin: POST /api/usuarios/{id}/pin con pin_nuevo y pin', async () => {
    const { c, f } = cliente(json(204))
    await expect(c.cambiarPin(2, '5678', '')).resolves.toBeUndefined()
    expect(f.mock.calls[0]![0]).toBe('/api/usuarios/2/pin')
    expect(cuerpoDe(f)).toEqual({ pin_nuevo: '5678', pin: '' })
  })
})
