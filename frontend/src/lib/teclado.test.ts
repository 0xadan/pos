// Cliente de GET /api/caja/teclado: RF-27 (la caja lee el mapa de atajos
// vigente del backend; toda función está expuesta por API) y 10.5
// (lector_umbral_ms entre 1 y 500). La forma se valida: una respuesta rara
// no deja a la caja con un mapa a medias. fetch falso, sin red ni DOM.
// Plan T-PC1-11, "API" y "Archivos" (lib/teclado.ts). T-PC1-11.
//
// Contrato que asumen estas pruebas (frontend/src/lib/teclado.ts):
//
//   export type ModoAtajo = 'escaneo' | 'busqueda' | 'cobro' | 'global'
//   export interface Atajo { accion: string; tecla: string; modo: ModoAtajo; descripcion: string; etapa: string }
//   export interface ConfigTeclado {
//     lectorUmbralMs: number          // de lector_umbral_ms
//     atajos: Atajo[]                 // en el orden del backend
//     fijas: string[]; eliminadas: string[]; reservadas: string[]; bloqueadas: string[]
//   }
//   export interface ClienteTeclado { obtener(): Promise<ConfigTeclado> }
//   export function crearClienteTeclado(api: Api): ClienteTeclado   // Api de ./api
//
// Errores: los de la api tal cual (sin_conexion, sin_sesion…); forma
// inválida → ErrorApi 'error_interno' con MENSAJE_GENERICO.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, crearApi } from './api'
import { crearClienteTeclado } from './teclado'

const ATAJOS_JSON = [
  { accion: 'retiro', tecla: 'R', modo: 'escaneo', descripcion: 'Retiro de valores (sangría)', etapa: 'PC-1' },
  { accion: 'stock_articulo', tecla: 'Alt+S', modo: 'busqueda', descripcion: 'Stock del artículo seleccionado', etapa: 'PC-6' },
  { accion: 'volver', tecla: 'Alt+V', modo: 'global', descripcion: 'Volver a ventas / cancelar modal', etapa: 'PC-1' },
  { accion: 'justo', tecla: 'J', modo: 'cobro', descripcion: 'Agregar este pago y seguir con otro medio', etapa: 'PC-1' },
]

const VALIDA = {
  lector_umbral_ms: 50,
  atajos: ATAJOS_JSON,
  fijas: ['0', '1', '*', 'Enter', 'Esc'],
  eliminadas: ['N', 'L', 'F9', 'F4', 'F12', 'I'],
  reservadas: ['K'],
  bloqueadas: ['F12', 'Ctrl+R'],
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

function cliente(f: ReturnType<typeof fetchFalso>) {
  return crearClienteTeclado(crearApi({ fetch: f as unknown as typeof fetch }))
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

describe('teclado (cliente): forma válida', () => {
  it('GET /api/caja/teclado y mapea lector_umbral_ms', async () => {
    const f = fetchFalso(respuesta(200, VALIDA))
    const c = await cliente(f).obtener()
    expect(f).toHaveBeenCalledTimes(1)
    const [url, init] = f.mock.calls[0]
    expect(url).toBe('/api/caja/teclado')
    expect(init?.method).toBe('GET')
    expect(c).toEqual({
      lectorUmbralMs: 50,
      atajos: ATAJOS_JSON,
      fijas: VALIDA.fijas,
      eliminadas: VALIDA.eliminadas,
      reservadas: VALIDA.reservadas,
      bloqueadas: VALIDA.bloqueadas,
    })
  })

  it('los extremos del umbral (1 y 500) valen', async () => {
    for (const u of [1, 500]) {
      const c = await cliente(fetchFalso(respuesta(200, { ...VALIDA, lector_umbral_ms: u }))).obtener()
      expect(c.lectorUmbralMs).toBe(u)
    }
  })
})

describe('teclado (cliente): forma inválida → error_interno', () => {
  const atajo0 = ATAJOS_JSON[0]
  const casos: Array<[string, unknown]> = [
    ['null', null],
    ['arreglo', []],
    ['sin lector_umbral_ms', { ...VALIDA, lector_umbral_ms: undefined }],
    ['umbral 0', { ...VALIDA, lector_umbral_ms: 0 }],
    ['umbral 501', { ...VALIDA, lector_umbral_ms: 501 }],
    ['umbral decimal', { ...VALIDA, lector_umbral_ms: 50.5 }],
    ['umbral texto', { ...VALIDA, lector_umbral_ms: '50' }],
    ['sin atajos', { ...VALIDA, atajos: undefined }],
    ['atajos vacío', { ...VALIDA, atajos: [] }],
    ['atajos no es arreglo', { ...VALIDA, atajos: {} }],
    ['atajo null', { ...VALIDA, atajos: [null] }],
    ['modo desconocido', { ...VALIDA, atajos: [{ ...atajo0, modo: 'modal' }] }],
    ['tecla no es texto', { ...VALIDA, atajos: [{ ...atajo0, tecla: 5 }] }],
    ['tecla vacía', { ...VALIDA, atajos: [{ ...atajo0, tecla: '' }] }],
    ['accion vacía', { ...VALIDA, atajos: [{ ...atajo0, accion: '' }] }],
    ['sin descripcion', { ...VALIDA, atajos: [{ ...atajo0, descripcion: undefined }] }],
    ['sin etapa', { ...VALIDA, atajos: [{ ...atajo0, etapa: undefined }] }],
    ['acción repetida', { ...VALIDA, atajos: [atajo0, { ...atajo0, tecla: 'Alt+R' }] }],
    ['fijas no es arreglo', { ...VALIDA, fijas: 'Enter' }],
    ['eliminadas con un número', { ...VALIDA, eliminadas: ['N', 4] }],
    ['sin reservadas', { ...VALIDA, reservadas: undefined }],
    ['sin bloqueadas', { ...VALIDA, bloqueadas: undefined }],
  ]
  for (const [nombre, cuerpo] of casos) {
    it(nombre, async () => {
      const e = await capturar(cliente(fetchFalso(respuesta(200, cuerpo))).obtener())
      expect(e.codigo).toBe('error_interno')
      expect(e.message).toBe(MENSAJE_GENERICO)
    })
  }
})

describe('teclado (cliente): errores de la api', () => {
  it('sin conexión → sin_conexion', async () => {
    const e = await capturar(cliente(fetchFalso(new TypeError('Failed to fetch'))).obtener())
    expect(e.codigo).toBe('sin_conexion')
  })
  it('401 sin_sesion tal cual', async () => {
    const f = fetchFalso(respuesta(401, { error: { codigo: 'sin_sesion', mensaje: 'Esta pantalla no está emparejada. Pedile al Dueño que la empareje.' } }))
    const e = await capturar(cliente(f).obtener())
    expect(e.codigo).toBe('sin_sesion')
  })
})
