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
//   (T-DIS-22, ADR 0080) fuentes: { nombre, marca, cantidad } y fotoSugerida: { url, codigo, fuente, licencia, enlace } | null
//   export const AVISO_EAN_SIN_CONEXION: string   // aviso suave, no bloquea el alta
//   export interface CamposAltaEAN { nombre: string; marca: string }
//   export interface RellenoEAN {
//     campos: CamposAltaEAN                 // copia; nunca muta la entrada
//     rellenados: Array<'nombre' | 'marca'>
//     origen: OrigenEAN                     // fuente y valor de cada campo rellenado (T-DIS-22)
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
  AVISO_EAN_SIN_CONEXION,
  FUENTE_OFF,
  FUENTE_PRECIOS_CLAROS,
  TIEMPO_MAX_EAN_MS,
  crearClienteEAN,
  enlaceSeguro,
  indicadoresFuente,
  nombreFuente,
  puedeMoverFocoACosto,
  rellenarDesdeEAN,
  textoAtribucion,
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
  fuentes: { nombre: FUENTE_OFF, marca: FUENTE_OFF, cantidad: FUENTE_OFF },
  fotoSugerida: null,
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
    // Respuesta sin `fuentes` ni `foto_sugerida`: todo es de la fuente general y no hay sugerencia.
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

  // CP-13 no cambia con T-DIS-22: el corte de la pantalla sigue en 4 s (la cadena del backend sigue sola y guarda).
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
    expect(r.origen).toEqual({
      nombre: { valor: 'Galletitas de agua 300 g', fuente: FUENTE_OFF },
      marca: { valor: 'Marca Ejemplo', fuente: FUENTE_OFF },
    })
    expect(r.aviso).toBeNull()
    expect(r.foco).toBe('costo')
    expect(r.productoExistenteId).toBeNull()
    expect(entrada).toEqual({ nombre: '', marca: '' }) // no muta la entrada
  })

  it('no pisa lo que el usuario ya escribió', () => {
    const r = rellenarDesdeEAN({ nombre: 'Galletitas Criollitas', marca: '' }, ENCONTRADO_OFF)
    expect(r.campos).toEqual({ nombre: 'Galletitas Criollitas', marca: 'Marca Ejemplo' })
    expect(r.rellenados).toEqual(['marca'])
    expect(r.origen).toEqual({ marca: { valor: 'Marca Ejemplo', fuente: FUENTE_OFF } })
    expect(r.foco).toBe('costo')
  })

  it('un campo con solo espacios cuenta como vacío', () => {
    const r = rellenarDesdeEAN({ nombre: '   ', marca: 'Propia' }, ENCONTRADO_OFF)
    expect(r.campos).toEqual({ nombre: 'Galletitas de agua 300 g', marca: 'Propia' })
    expect(r.rellenados).toEqual(['nombre'])
  })

  it('si no rellenó nada, no hay fuente que mostrar', () => {
    const r = rellenarDesdeEAN({ nombre: 'Mío', marca: 'Mía' }, ENCONTRADO_OFF)
    expect(r.rellenados).toEqual([])
    expect(r.origen).toEqual({})
  })

  it('un valor vacío de la API no cuenta como rellenado', () => {
    const r = rellenarDesdeEAN({ nombre: '', marca: '' }, resultado({ marca: '' }))
    expect(r.campos).toEqual({ nombre: 'Galletitas de agua 300 g', marca: '' })
    expect(r.rellenados).toEqual(['nombre'])
  })

  it('cada campo lleva su fuente: nombre de Precios Claros y marca de Open Food Facts', () => {
    const r = rellenarDesdeEAN(
      { nombre: '', marca: '' },
      resultado({ fuente: FUENTE_PRECIOS_CLAROS, fuentes: { nombre: FUENTE_PRECIOS_CLAROS, marca: FUENTE_OFF, cantidad: '' } }),
    )
    expect(r.origen.nombre?.fuente).toBe(FUENTE_PRECIOS_CLAROS)
    expect(r.origen.marca?.fuente).toBe(FUENTE_OFF)
  })

  it('sin el detalle por campo, vale la fuente general (también desde la caché)', () => {
    const r = rellenarDesdeEAN(
      { nombre: '', marca: '' },
      resultado({ fuente: 'falso', fuentes: { nombre: '', marca: '', cantidad: '' }, desdeCache: true }),
    )
    expect(r.origen.nombre?.fuente).toBe('falso')
    expect(r.origen.marca?.fuente).toBe('falso')
  })

  it('CP-13 sin conexión: aviso suave, campos intactos, foco en nombre (se carga a mano)', () => {
    const r = rellenarDesdeEAN(
      { nombre: '', marca: '' },
      resultado({ estado: 'sin_conexion', nombre: '', marca: '', cantidad: '', fuente: '' }),
    )
    expect(r.campos).toEqual({ nombre: '', marca: '' })
    expect(r.rellenados).toEqual([])
    expect(r.origen).toEqual({})
    expect(r.aviso).toBe(AVISO_EAN_SIN_CONEXION)
    expect(AVISO_EAN_SIN_CONEXION.length).toBeGreaterThan(0)
    expect(r.foco).toBe('nombre')
  })

  it('no_encontrado y no_consultable no rellenan ni atribuyen', () => {
    for (const estado of ['no_encontrado', 'no_consultable'] as const) {
      const r = rellenarDesdeEAN({ nombre: '', marca: '' }, resultado({ estado, nombre: 'X', marca: 'Y' }))
      expect(r.campos).toEqual({ nombre: '', marca: '' })
      expect(r.rellenados).toEqual([])
      expect(r.origen).toEqual({})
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
    expect(r.origen).toEqual({})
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

// T-DIS-22 (RF-12, propuesta 0062, ADR 0080): de dónde vino cada dato y la foto sugerida.
describe('fuentes de códigos y foto sugerida (RF-12, CP-13)', () => {
  const base = {
    estado: 'encontrado',
    nombre: 'Leche Entera Clásica Sachet 1.0 lt',
    marca: 'Marca Ejemplo',
    cantidad: '1.0 lt',
    fuente: 'preciosclaros',
    desde_cache: false,
    producto_id: null,
  }
  const foto = {
    url: `/api/catalogo/ean/${EAN_GALLETITAS}/foto-sugerida`,
    fuente: 'openfoodfacts',
    licencia: 'CC BY-SA 3.0',
    enlace: `https://ficha.example/product/${EAN_GALLETITAS}`,
  }

  it('mapea fuentes por campo y la foto sugerida con su atribución', async () => {
    const f = fetchFalso(
      respuesta(200, { ...base, fuentes: { nombre: 'preciosclaros', marca: 'preciosclaros', cantidad: 'openfoodfacts' }, foto_sugerida: foto }),
    )
    const r = await clienteEAN(f).consultar(EAN_GALLETITAS)
    expect(r.fuentes).toEqual({ nombre: 'preciosclaros', marca: 'preciosclaros', cantidad: 'openfoodfacts' })
    expect(r.fotoSugerida).toEqual({ ...foto, codigo: EAN_GALLETITAS })
  })

  it('una foto sugerida que no es una ruta propia se descarta (nunca una dirección de afuera)', async () => {
    for (const url of [
      'https://imagenes.example/a.jpg',
      '//imagenes.example/a.jpg',
      `/api/catalogo/ean/${EAN_GALLETITAS}/foto-sugerida?x=1`,
      `/api/catalogo/ean/${EAN_GALLETITAS}/../../otra`,
      '/api/catalogo/ean/abc/foto-sugerida',
      'javascript:alert(1)',
      '',
      42,
    ]) {
      const f = fetchFalso(respuesta(200, { ...base, foto_sugerida: { ...foto, url } }))
      expect((await clienteEAN(f).consultar(EAN_GALLETITAS)).fotoSugerida, String(url)).toBeNull()
    }
    for (const mala of [null, 'x', [], { ...foto, fuente: '' }, { url: foto.url }]) {
      const f = fetchFalso(respuesta(200, { ...base, foto_sugerida: mala }))
      const r = await clienteEAN(f).consultar(EAN_GALLETITAS)
      expect(r.estado).toBe('encontrado') // el alta sigue igual
      expect(r.fotoSugerida).toBeNull()
    }
  })

  it('el enlace de la ficha solo se conserva si es https', async () => {
    for (const enlace of ['http://ficha.example/x', 'javascript:alert(1)', '/relativo', 'https://', 7]) {
      const f = fetchFalso(respuesta(200, { ...base, foto_sugerida: { ...foto, enlace } }))
      expect((await clienteEAN(f).consultar(EAN_GALLETITAS)).fotoSugerida?.enlace, String(enlace)).toBe('')
    }
    expect(enlaceSeguro('https://ficha.example/product/1')).toBe('https://ficha.example/product/1')
  })

  it('sin encontrar no hay foto sugerida aunque venga', async () => {
    const f = fetchFalso(respuesta(200, { ...base, estado: 'no_encontrado', nombre: '', marca: '', cantidad: '', foto_sugerida: foto }))
    expect((await clienteEAN(f).consultar(EAN_GALLETITAS)).fotoSugerida).toBeNull()
  })

  it('nombres para mostrar de cada fuente y texto de la atribución', () => {
    expect(nombreFuente('openfoodfacts')).toBe('Open Food Facts')
    expect(nombreFuente('preciosclaros')).toBe('Precios Claros')
    expect(nombreFuente('falso')).toBe('Datos de prueba')
    expect(nombreFuente('otra')).toBe('otra')
    expect(textoAtribucion({ fuente: 'openfoodfacts', licencia: 'CC BY-SA 3.0', enlace: '' })).toBe('Open Food Facts · CC BY-SA 3.0')
    expect(textoAtribucion({ fuente: 'falso', licencia: '', enlace: '' })).toBe('Datos de prueba')
  })

  it('indicadores: uno por campo autocompletado, y se va cuando el usuario cambia el dato', () => {
    const origen = {
      nombre: { valor: 'Leche Entera', fuente: 'preciosclaros' },
      marca: { valor: 'Marca Ejemplo', fuente: 'openfoodfacts' },
    }
    expect(indicadoresFuente(origen, { nombre: 'Leche Entera', marca: 'Marca Ejemplo' })).toEqual([
      { campo: 'nombre', etiqueta: 'Nombre', fuente: 'Precios Claros' },
      { campo: 'marca', etiqueta: 'Marca', fuente: 'Open Food Facts' },
    ])
    expect(indicadoresFuente(origen, { nombre: 'Leche Entera 1 L', marca: 'Marca Ejemplo' })).toEqual([
      { campo: 'marca', etiqueta: 'Marca', fuente: 'Open Food Facts' },
    ])
    expect(indicadoresFuente({}, { nombre: 'a', marca: 'b' })).toEqual([])
    expect(indicadoresFuente({ nombre: { valor: 'a', fuente: '' } }, { nombre: 'a', marca: '' })).toEqual([])
  })
})
