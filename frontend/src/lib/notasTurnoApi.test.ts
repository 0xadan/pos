// RF-91 CP-72 @PC-4 HU-06 (T-PC4-08, tanda 1): cliente de /api/notas-turno (contabilidad/adaptadores/http/notas_turno.go).
//
// Firmas que asumen estas pruebas (frontend/src/lib/notasTurnoApi.ts):
//
//   export interface NotaTurno { id: number; texto: string; creadaPor: string; creadaEn: string; hecha: boolean;
//                                hechaPor: string | null; hechaEn: string | null }
//   export interface ClienteNotasTurno {
//     listarNotas(estado: 'pendientes' | 'hechas'): Promise<NotaTurno[]>   // GET /api/notas-turno?estado=…  → {notas:[…]}
//     crearNota(texto: string): Promise<NotaTurno>                         // POST /api/notas-turno {texto} → 201 nota
//     marcarHecha(id: number): Promise<NotaTurno>                          // POST /api/notas-turno/{id}/hecha → 200 nota
//   }
//   export function crearClienteNotasTurno(api: Api): ClienteNotasTurno
//   // y mapearNota(json) exportada para reutilizarla en turno.ts (notas_pendientes de la apertura)
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteNotasTurno, mapearNota } from './notasTurnoApi'

const PENDIENTE_JSON = {
  id: 7,
  texto: 'Controlar vencimiento de lácteos',
  creada_por: 'Dueño',
  creada_en: '2026-12-17T00:05:00Z',
  hecha: false,
  hecha_por: null,
  hecha_en: null,
}
const PENDIENTE = {
  id: 7,
  texto: 'Controlar vencimiento de lácteos',
  creadaPor: 'Dueño',
  creadaEn: '2026-12-17T00:05:00Z',
  hecha: false,
  hechaPor: null,
  hechaEn: null,
}
const HECHA_JSON = { ...PENDIENTE_JSON, id: 8, hecha: true, hecha_por: 'Ana', hecha_en: '2026-12-17T11:12:00Z' }
const HECHA = { ...PENDIENTE, id: 8, hecha: true, hechaPor: 'Ana', hechaEn: '2026-12-17T11:12:00Z' }

function armar(estado: number, cuerpo?: unknown) {
  const f = vi.fn(
    async (_url: RequestInfo | URL, _init?: RequestInit) =>
      new Response(cuerpo === undefined ? null : JSON.stringify(cuerpo), {
        status: estado,
        headers: { 'Content-Type': 'application/json' },
      }),
  )
  const api = crearApi({ fetch: f as unknown as typeof fetch })
  const llamada = () => {
    const [url, init] = f.mock.calls[0]
    return { url: String(url), metodo: init?.method, cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) }
  }
  return { notas: crearClienteNotasTurno(api), llamada }
}

describe('cliente de notas del turno (RF-91)', () => {
  it('listarNotas(pendientes): GET con estado y mapeo snake → camel con nulls', async () => {
    const { notas, llamada } = armar(200, { notas: [PENDIENTE_JSON] })
    expect(await notas.listarNotas('pendientes')).toEqual([PENDIENTE])
    expect(llamada()).toEqual({ url: '/api/notas-turno?estado=pendientes', metodo: 'GET', cuerpo: undefined })
  })

  it('listarNotas(hechas): GET con estado=hechas y quién/cuándo', async () => {
    const { notas, llamada } = armar(200, { notas: [HECHA_JSON] })
    expect(await notas.listarNotas('hechas')).toEqual([HECHA])
    expect(llamada().url).toBe('/api/notas-turno?estado=hechas')
  })

  it('listarNotas sin notas devuelve []', async () => {
    const { notas } = armar(200, { notas: [] })
    expect(await notas.listarNotas('pendientes')).toEqual([])
  })

  it('crearNota: POST {texto} y devuelve la nota', async () => {
    const { notas, llamada } = armar(201, PENDIENTE_JSON)
    expect(await notas.crearNota('Controlar vencimiento de lácteos')).toEqual(PENDIENTE)
    expect(llamada()).toEqual({ url: '/api/notas-turno', metodo: 'POST', cuerpo: { texto: 'Controlar vencimiento de lácteos' } })
  })

  it('marcarHecha: POST /{id}/hecha sin cuerpo y devuelve la nota hecha', async () => {
    const { notas, llamada } = armar(200, HECHA_JSON)
    expect(await notas.marcarHecha(8)).toEqual(HECHA)
    expect(llamada()).toEqual({ url: '/api/notas-turno/8/hecha', metodo: 'POST', cuerpo: undefined })
  })

  it('409 nota_ya_hecha y 404 no_existe llegan como ErrorApi con el código', async () => {
    for (const [estado, codigo] of [[409, 'nota_ya_hecha'], [404, 'no_existe']] as const) {
      const { notas } = armar(estado, { error: { codigo, mensaje: 'x' } })
      const e = await notas.marcarHecha(8).catch((x) => x)
      expect(e).toBeInstanceOf(ErrorApi)
      expect(e.codigo).toBe(codigo)
      expect(e.estado).toBe(estado)
    }
  })

  it('mapearNota convierte una fila suelta', () => {
    expect(mapearNota(HECHA_JSON)).toEqual(HECHA)
  })
})
