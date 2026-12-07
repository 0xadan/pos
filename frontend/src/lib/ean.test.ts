// RF-12 CP-13 @PC-1 HU-06 "Alta de producto con consulta del EAN": consulta del
// EAN para el alta y relleno sin pisar lo que el usuario ya escribió. Plan
// T-PC1-20, tanda C.
//
// Contrato que asumen estas pruebas (frontend/src/lib/ean.ts):
//
//   export type EstadoEAN = 'encontrado' | 'no_encontrado' | 'sin_conexion' | 'no_consultable' | 'existe_producto'
//   export interface ResultadoEAN {
//     estado: EstadoEAN; nombre: string; marca: string; cantidad: string
//     fuente: string; desdeCache: boolean; productoId: number | null
//   }
//   export const FUENTE_OFF = 'openfoodfacts'
//   export const ATRIBUCION_OFF = 'Datos de Open Food Facts'
//   export const AVISO_EAN_SIN_CONEXION: string   // aviso suave, no bloquea el alta
//   export interface CamposAltaEAN { nombre: string; marca: string }
//   export interface RellenoEAN {
//     campos: CamposAltaEAN                 // copia; nunca muta la entrada
//     rellenados: Array<'nombre' | 'marca'>
//     atribucionOFF: boolean                // solo si algo vino de Open Food Facts
//     aviso: string | null
//     foco: 'nombre' | 'costo'              // 'costo' si el nombre quedó cargado (CP-13)
//     productoExistenteId: number | null
//   }
//   export function rellenarDesdeEAN(campos: CamposAltaEAN, r: ResultadoEAN): RellenoEAN
//   export interface ClienteEAN { consultar(codigo: string): Promise<ResultadoEAN> }
//   export function crearClienteEAN(api: Api): ClienteEAN
//     GET /api/catalogo/ean/{codigo} (encodeURIComponent). Sin conexión con el
//     sistema (ErrorApi estado 0) → { estado: 'sin_conexion', ... } sin tirar:
//     el alta sigue a mano. Otros errores se propagan.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import {
  ATRIBUCION_OFF,
  AVISO_EAN_SIN_CONEXION,
  FUENTE_OFF,
  TIEMPO_MAX_EAN_MS,
  crearClienteEAN,
  puedeMoverFocoACosto,
  rellenarDesdeEAN,
  type ResultadoEAN,
} from './ean'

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

function clienteEAN(f: ReturnType<typeof fetchFalso>) {
  return crearClienteEAN(crearApi({ fetch: f as unknown as typeof fetch }))
}

// EAN del falso del backend (03-implementacion.md, desvío del fixture de 01b).
const EAN_GALLETITAS = '7790000000010'

const ENCONTRADO_OFF: ResultadoEAN = {
  estado: 'encontrado',
  nombre: 'Galletitas de agua 300 g',
  marca: 'Marca Ejemplo',
  cantidad: '300 g',
  fuente: FUENTE_OFF,
  desdeCache: false,
  productoId: null,
}

function resultado(p: Partial<ResultadoEAN>): ResultadoEAN {
  return { ...ENCONTRADO_OFF, ...p }
}

describe('crearClienteEAN: GET /api/catalogo/ean/{codigo} (RF-12, CP-13)', () => {
  it('mapea la respuesta encontrada a camelCase', async () => {
    const f = fetchFalso(
      respuesta(200, {
        estado: 'encontrado',
        nombre: 'Galletitas de agua 300 g',
        marca: 'Marca Ejemplo',
        cantidad: '300 g',
        fuente: 'openfoodfacts',
        desde_cache: true,
        producto_id: null,
      }),
    )
    const r = await clienteEAN(f).consultar(EAN_GALLETITAS)
    expect(f).toHaveBeenCalledTimes(1)
    expect(f.mock.calls[0][0]).toBe(`/api/catalogo/ean/${EAN_GALLETITAS}`)
    expect(f.mock.calls[0][1]?.method).toBe('GET')
    expect(r).toEqual({ ...ENCONTRADO_OFF, desdeCache: true })
  })

  it('existe_producto trae el id del producto', async () => {
    const f = fetchFalso(
      respuesta(200, {
        estado: 'existe_producto',
        nombre: '',
        marca: '',
        cantidad: '',
        fuente: '',
        desde_cache: false,
        producto_id: 42,
      }),
    )
    const r = await clienteEAN(f).consultar(EAN_GALLETITAS)
    expect(r.estado).toBe('existe_producto')
    expect(r.productoId).toBe(42)
  })

  it('codifica el código en la ruta (no sale del origen)', async () => {
    const f = fetchFalso(
      respuesta(200, { estado: 'no_consultable', nombre: '', marca: '', cantidad: '', fuente: '', desde_cache: false, producto_id: null }),
    )
    await clienteEAN(f).consultar('A/B 1')
    expect(f.mock.calls[0][0]).toBe('/api/catalogo/ean/A%2FB%201')
  })

  it('sin conexión con el sistema no bloquea: devuelve sin_conexion sin tirar', async () => {
    const f = fetchFalso(new TypeError('Failed to fetch'))
    const r = await clienteEAN(f).consultar(EAN_GALLETITAS)
    expect(r.estado).toBe('sin_conexion')
    expect(r.nombre).toBe('')
    expect(r.marca).toBe('')
    expect(r.productoId).toBeNull()
  })

  // 04-revision #1: corte propio de ~4 s para que una respuesta tardía no
  // mueva el foco cuando el cajero ya está cargando a mano.
  it('respuesta que no llega en 4 s → sin_conexion y se aborta el fetch', async () => {
    vi.useFakeTimers()
    try {
      let senal: AbortSignal | null | undefined
      const f = vi.fn((_url: RequestInfo | URL, init?: RequestInit) => {
        senal = init?.signal
        return new Promise<Response>((_res, rej) => {
          init?.signal?.addEventListener('abort', () => rej(new DOMException('abortado', 'AbortError')))
        })
      })
      const p = clienteEAN(f as unknown as ReturnType<typeof fetchFalso>).consultar(EAN_GALLETITAS)
      await vi.advanceTimersByTimeAsync(TIEMPO_MAX_EAN_MS - 1)
      expect(senal?.aborted).toBe(false)
      await vi.advanceTimersByTimeAsync(1)
      const r = await p
      expect(r.estado).toBe('sin_conexion')
      expect(senal?.aborted).toBe(true)
    } finally {
      vi.useRealTimers()
    }
  })

  it('el corte vale aunque la Api ignore la señal', async () => {
    vi.useFakeTimers()
    try {
      const api = { pedir: () => new Promise<never>(() => {}) }
      const p = crearClienteEAN(api).consultar(EAN_GALLETITAS)
      await vi.advanceTimersByTimeAsync(TIEMPO_MAX_EAN_MS)
      expect((await p).estado).toBe('sin_conexion')
    } finally {
      vi.useRealTimers()
    }
  })

  it('TIEMPO_MAX_EAN_MS ronda los 4 s', () => {
    expect(TIEMPO_MAX_EAN_MS).toBe(4000)
  })

  it('otros errores del backend se propagan con su código', async () => {
    const f = fetchFalso(respuesta(400, { error: { codigo: 'datos_invalidos', mensaje: 'Ese código no es válido.' } }))
    await expect(clienteEAN(f).consultar('x')).rejects.toBeInstanceOf(ErrorApi)
  })

  it('respuesta con forma inválida → ErrorApi genérico', async () => {
    const f = fetchFalso(respuesta(200, { estado: 'cualquiera' }))
    await expect(clienteEAN(f).consultar(EAN_GALLETITAS)).rejects.toBeInstanceOf(ErrorApi)
  })
})

describe('rellenarDesdeEAN: rellena solo campos vacíos (RF-12, CP-13)', () => {
  it('CP-13: con los campos vacíos rellena nombre y marca, atribuye a OFF y pasa el foco a costo', () => {
    const entrada = { nombre: '', marca: '' }
    const r = rellenarDesdeEAN(entrada, ENCONTRADO_OFF)
    expect(r.campos).toEqual({ nombre: 'Galletitas de agua 300 g', marca: 'Marca Ejemplo' })
    expect(r.rellenados).toEqual(['nombre', 'marca'])
    expect(r.atribucionOFF).toBe(true)
    expect(r.aviso).toBeNull()
    expect(r.foco).toBe('costo')
    expect(r.productoExistenteId).toBeNull()
    expect(entrada).toEqual({ nombre: '', marca: '' }) // no muta la entrada
    expect(ATRIBUCION_OFF).toBe('Datos de Open Food Facts')
  })

  it('no pisa lo que el usuario ya escribió', () => {
    const r = rellenarDesdeEAN({ nombre: 'Galletitas Criollitas', marca: '' }, ENCONTRADO_OFF)
    expect(r.campos).toEqual({ nombre: 'Galletitas Criollitas', marca: 'Marca Ejemplo' })
    expect(r.rellenados).toEqual(['marca'])
    expect(r.atribucionOFF).toBe(true)
    expect(r.foco).toBe('costo')
  })

  it('un campo con solo espacios cuenta como vacío', () => {
    const r = rellenarDesdeEAN({ nombre: '   ', marca: 'Propia' }, ENCONTRADO_OFF)
    expect(r.campos).toEqual({ nombre: 'Galletitas de agua 300 g', marca: 'Propia' })
    expect(r.rellenados).toEqual(['nombre'])
  })

  it('si no rellenó nada, no muestra la atribución', () => {
    const r = rellenarDesdeEAN({ nombre: 'Mío', marca: 'Mía' }, ENCONTRADO_OFF)
    expect(r.rellenados).toEqual([])
    expect(r.atribucionOFF).toBe(false)
  })

  it('un valor vacío de la API no cuenta como rellenado', () => {
    const r = rellenarDesdeEAN({ nombre: '', marca: '' }, resultado({ marca: '' }))
    expect(r.campos).toEqual({ nombre: 'Galletitas de agua 300 g', marca: '' })
    expect(r.rellenados).toEqual(['nombre'])
  })

  it('atribución OFF solo si el dato vino de Open Food Facts (el falso no atribuye)', () => {
    const r = rellenarDesdeEAN({ nombre: '', marca: '' }, resultado({ fuente: 'falso' }))
    expect(r.rellenados).toEqual(['nombre', 'marca'])
    expect(r.atribucionOFF).toBe(false)
  })

  it('desde la caché también atribuye si la fuente es OFF', () => {
    const r = rellenarDesdeEAN({ nombre: '', marca: '' }, resultado({ desdeCache: true }))
    expect(r.atribucionOFF).toBe(true)
  })

  it('CP-13 sin conexión: aviso suave, campos intactos, foco en nombre (se carga a mano)', () => {
    const r = rellenarDesdeEAN(
      { nombre: '', marca: '' },
      resultado({ estado: 'sin_conexion', nombre: '', marca: '', cantidad: '', fuente: '' }),
    )
    expect(r.campos).toEqual({ nombre: '', marca: '' })
    expect(r.rellenados).toEqual([])
    expect(r.atribucionOFF).toBe(false)
    expect(r.aviso).toBe(AVISO_EAN_SIN_CONEXION)
    expect(AVISO_EAN_SIN_CONEXION.length).toBeGreaterThan(0)
    expect(r.foco).toBe('nombre')
  })

  it('no_encontrado y no_consultable no rellenan ni atribuyen', () => {
    for (const estado of ['no_encontrado', 'no_consultable'] as const) {
      const r = rellenarDesdeEAN({ nombre: '', marca: '' }, resultado({ estado, nombre: 'X', marca: 'Y' }))
      expect(r.campos).toEqual({ nombre: '', marca: '' })
      expect(r.rellenados).toEqual([])
      expect(r.atribucionOFF).toBe(false)
      expect(r.foco).toBe('nombre')
    }
  })

  it('con nombre ya escrito y sin datos de la API, el foco va a costo', () => {
    const r = rellenarDesdeEAN({ nombre: 'Yerba', marca: '' }, resultado({ estado: 'no_encontrado', nombre: '', marca: '' }))
    expect(r.foco).toBe('costo')
  })

  it('existe_producto: no rellena y devuelve el id para abrirlo', () => {
    const r = rellenarDesdeEAN({ nombre: '', marca: '' }, resultado({ estado: 'existe_producto', nombre: '', marca: '', productoId: 42 }))
    expect(r.campos).toEqual({ nombre: '', marca: '' })
    expect(r.productoExistenteId).toBe(42)
    expect(r.atribucionOFF).toBe(false)
  })
})

// 04-revision #1: la respuesta solo mueve el foco a Costo si el cajero sigue
// en Nombre o Marca (o el foco quedó en ningún campo).
describe('puedeMoverFocoACosto', () => {
  it('solo desde Nombre, Marca o sin foco', () => {
    const el = (tagName: string) => ({ tagName }) as unknown as Element
    const nombre = el('INPUT')
    const marca = el('INPUT')
    const precio = el('INPUT')
    expect(puedeMoverFocoACosto(nombre, nombre, marca)).toBe(true)
    expect(puedeMoverFocoACosto(marca, nombre, marca)).toBe(true)
    expect(puedeMoverFocoACosto(el('BODY'), nombre, marca)).toBe(true)
    expect(puedeMoverFocoACosto(null, nombre, marca)).toBe(true)
    expect(puedeMoverFocoACosto(precio, nombre, marca)).toBe(false)
  })
})
