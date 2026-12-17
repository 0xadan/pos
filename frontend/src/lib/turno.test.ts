// RF-20 (apertura del turno con fondo fijo) y RNF-12 (el importe viaja como
// entero en centavos). Cliente de la API del turno (plan T-PC1-09, "API"):
// GET /api/caja/turno → {"turno": null | {...}}; POST
// /api/caja/turno/apertura {"fondo_fijo_centavos": n} → 201 {"turno": {...}};
// errores {"error":{"codigo","mensaje"}} con el mensaje del backend. Un error
// de red no reintenta el POST (nunca reintentar a ciegas). fetch falso, sin
// red ni DOM. T-PC1-09.
//
// Contrato que asumen estas pruebas (frontend/src/lib/turno.ts):
//
//   export interface Turno {
//     id: number
//     estado: 'ABIERTO' | 'CERRADO'
//     fondoFijoCentavos: number
//     apertura: string                       // tal cual del backend (UTC, …000Z)
//     usuario: { id: number; nombre: string }
//     dispositivo: { id: number; nombre: string }
//   }
//   export interface ClienteTurno {
//     obtener(): Promise<Turno | null>
//     abrir(fondoFijoCentavos: number): Promise<AperturaTurno>  // entero 0..MAX o rechaza sin pedir
//   // T-PC4-08 (RF-91): AperturaTurno = { turno: Turno; notasPendientes: NotaTurno[] }, de `notas_pendientes` (ausente → []).
//   }
//   export function crearClienteTurno(api: Api): ClienteTurno   // Api de ./api
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteTurno } from './turno'

const TURNO_JSON = {
  id: 1,
  estado: 'ABIERTO',
  fondo_fijo_centavos: 2_000_000,
  apertura: '2026-12-02T00:30:00.000Z',
  usuario: { id: 1, nombre: 'Dueño' },
  dispositivo: { id: 1, nombre: 'Caja PC' },
}

const TURNO = {
  id: 1,
  estado: 'ABIERTO',
  fondoFijoCentavos: 2_000_000,
  apertura: '2026-12-02T00:30:00.000Z',
  usuario: { id: 1, nombre: 'Dueño' },
  dispositivo: { id: 1, nombre: 'Caja PC' },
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

function cliente(f: ReturnType<typeof fetchFalso>, alSinSesion?: () => void) {
  return crearClienteTurno(crearApi({ fetch: f as unknown as typeof fetch, alSinSesion }))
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

describe('turno: GET nulo y abierto', () => {
  it('sin turno devuelve null', async () => {
    const f = fetchFalso(respuesta(200, { turno: null }))
    expect(await cliente(f).obtener()).toBeNull()
    expect(f).toHaveBeenCalledTimes(1)
    const [url, init] = f.mock.calls[0]
    expect(url).toBe('/api/caja/turno')
    expect(init?.method).toBe('GET')
  })

  it('con turno devuelve el turno mapeado', async () => {
    const f = fetchFalso(respuesta(200, { turno: TURNO_JSON }))
    expect(await cliente(f).obtener()).toEqual(TURNO)
  })
})

describe('turno: POST manda {"fondo_fijo_centavos":2000000} entero', () => {
  it('cuerpo literal y turno mapeado', async () => {
    const f = fetchFalso(respuesta(201, { turno: TURNO_JSON }))
    expect(await cliente(f).abrir(2_000_000)).toEqual({ turno: TURNO, notasPendientes: [] })
    expect(f).toHaveBeenCalledTimes(1)
    const [url, init] = f.mock.calls[0]
    expect(url).toBe('/api/caja/turno/apertura')
    expect(init?.method).toBe('POST')
    expect(init?.body).toBe('{"fondo_fijo_centavos":2000000}')
  })

  it('$0 y el tope viajan tal cual', async () => {
    for (const fondo of [0, 10_000_000_000]) {
      const f = fetchFalso(respuesta(201, { turno: { ...TURNO_JSON, fondo_fijo_centavos: fondo } }))
      await cliente(f).abrir(fondo)
      expect(f.mock.calls[0][1]?.body).toBe(`{"fondo_fijo_centavos":${fondo}}`)
    }
  })

  it('no manda decimales, negativos, NaN ni más que el tope', async () => {
    for (const malo of [2_000_000.5, -1, Number.NaN, Number.POSITIVE_INFINITY, 10_000_000_001]) {
      const f = fetchFalso(respuesta(201, { turno: TURNO_JSON }))
      await expect(cliente(f).abrir(malo)).rejects.toThrow()
      expect(f, `abrir(${malo})`).not.toHaveBeenCalled()
    }
  })
})

describe('turno: errores con código y mensaje del backend', () => {
  const casos: Array<[number, string, string]> = [
    [409, 'turno_abierto', 'La caja ya está abierta.'],
    [400, 'datos_invalidos', 'El fondo fijo tiene que ser un importe entre $0 y $100.000.000.'],
    [409, 'falta_dueno', 'Primero configurá el PIN del Dueño.'],
    [401, 'sin_sesion', 'Esta pantalla no está emparejada. Pedile al Dueño que la empareje.'],
  ]
  for (const [estado, codigo, mensaje] of casos) {
    it(`${estado} ${codigo}`, async () => {
      const f = fetchFalso(respuesta(estado, { error: { codigo, mensaje } }))
      const sinSesion = vi.fn()
      const e = await capturar(cliente(f, sinSesion).abrir(2_000_000))
      expect(e.codigo).toBe(codigo)
      expect(e.message).toBe(mensaje)
      expect(e.estado).toBe(estado)
      expect(f).toHaveBeenCalledTimes(1)
      expect(sinSesion).toHaveBeenCalledTimes(codigo === 'sin_sesion' ? 1 : 0)
    })
  }

  it('un error de red no reintenta el POST', async () => {
    const f = fetchFalso(new TypeError('Failed to fetch'), respuesta(201, { turno: TURNO_JSON }))
    const e = await capturar(cliente(f).abrir(2_000_000))
    expect(e.codigo).toBe('sin_conexion')
    expect(f).toHaveBeenCalledTimes(1)
  })
})

describe('turno: la apertura trae las notas pendientes (RF-91 CP-72, T-PC4-08)', () => {
  it('notas_pendientes se mapea a notasPendientes en camelCase y en el orden recibido', async () => {
    const nota = {
      id: 7,
      texto: 'Controlar vencimiento de lácteos',
      creada_por: 'Dueño',
      creada_en: '2026-12-17T00:05:00Z',
      hecha: false,
      hecha_por: null,
      hecha_en: null,
    }
    const f = fetchFalso(respuesta(201, { turno: TURNO_JSON, notas_pendientes: [nota, { ...nota, id: 9, texto: 'Otra' }] }))
    const r = await cliente(f).abrir(2_000_000)
    expect(r.turno).toEqual(TURNO)
    expect(r.notasPendientes.map((n) => [n.id, n.creadaPor, n.hechaPor, n.hechaEn])).toEqual([
      [7, 'Dueño', null, null],
      [9, 'Dueño', null, null],
    ])
  })
  it('notas_pendientes null o ausente → []', async () => {
    const f = fetchFalso(respuesta(201, { turno: TURNO_JSON, notas_pendientes: null }))
    expect((await cliente(f).abrir(0)).notasPendientes).toEqual([])
  })
})
