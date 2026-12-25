// RF-56 (T-PC5-04, tanda 1): cliente de las fotos del producto. Cuerpo binario, errores del contrato como ErrorApi,
// y la copia del «Antes» como data: (la CSP no deja blob: en <img>, plan de pantalla restricción b y c).
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteFotos } from './fotosApi'

function resp(estado: number, cuerpo?: unknown): Response {
  if (cuerpo === undefined) return new Response(null, { status: estado })
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}
function fetchFalso(...rs: Array<Response | Error>) {
  return vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => {
    const r = rs.shift()
    if (r === undefined) throw new Error('fetch falso sin respuestas')
    if (r instanceof Error) throw r
    return r
  })
}
function cliente(f: ReturnType<typeof fetchFalso>, fetchPropio: typeof fetch = f as unknown as typeof fetch) {
  return crearClienteFotos(crearApi({ fetch: f as unknown as typeof fetch }), fetchPropio)
}
const OK = { foto_url: '/api/productos/12/foto?v=ab12cd34ef567890', formato: 'jpeg', ancho: 1280, alto: 720 }
const FOTO = { fotoUrl: '/api/productos/12/foto?v=ab12cd34ef567890', formato: 'jpeg', ancho: 1280, alto: 720 }

describe('fotosApi: subir, quitar fondo y quitar (RF-56)', () => {
  it('subir manda el Blob crudo por POST /api/productos/{id}/foto y mapea la respuesta', async () => {
    const f = fetchFalso(resp(200, OK))
    const blob = new Blob([new Uint8Array([0xff, 0xd8, 0xff])], { type: 'image/jpeg' })
    expect(await cliente(f).subir(12, blob)).toEqual(FOTO)
    const [url, init] = f.mock.calls[0]
    expect(String(url)).toBe('/api/productos/12/foto')
    expect(init?.method).toBe('POST')
    expect(init?.body).toBe(blob)
    expect((init?.headers as Record<string, string>)['Content-Type']).toBe('image/jpeg')
  })

  it('volver manda el ?v= de las dos fotos y no sale con una ruta ajena', async () => {
    const f = fetchFalso(resp(200, OK))
    expect(await cliente(f).volver(12, '/api/productos/12/foto?v=1111222233334444', '/api/productos/12/foto?v=ab12cd34ef567890')).toEqual(FOTO)
    const [url, init] = f.mock.calls[0]
    expect(String(url)).toBe('/api/productos/12/foto/volver')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({ actual: '1111222233334444', anterior: 'ab12cd34ef567890' })
    await expect(cliente(f).volver(12, '/api/productos/12/foto', 'https://x.example/foto?v=ab')).rejects.toBeInstanceOf(ErrorApi)
    expect(f).toHaveBeenCalledTimes(1)
  })

  it('quitarFondo es POST sin cuerpo a /foto/quitar-fondo', async () => {
    const f = fetchFalso(resp(200, { ...OK, formato: 'png' }))
    expect((await cliente(f).quitarFondo(12)).formato).toBe('png')
    const [url, init] = f.mock.calls[0]
    expect(String(url)).toBe('/api/productos/12/foto/quitar-fondo')
    expect(init?.method).toBe('POST')
    expect(init?.body).toBeUndefined()
  })

  it('quitar es DELETE y devuelve sin cuerpo (204)', async () => {
    const f = fetchFalso(resp(204))
    await expect(cliente(f).quitar(12)).resolves.toBeUndefined()
    const [url, init] = f.mock.calls[0]
    expect(String(url)).toBe('/api/productos/12/foto')
    expect(init?.method).toBe('DELETE')
  })

  it('id inválido no sale a la red', async () => {
    const f = fetchFalso()
    await expect(cliente(f).quitar(0)).rejects.toBeInstanceOf(ErrorApi)
    await expect(cliente(f).subir(-1, new Blob([]))).rejects.toBeInstanceOf(ErrorApi)
    expect(f).not.toHaveBeenCalled()
  })

  it('un foto_url que no es una ruta propia se rechaza', async () => {
    const f = fetchFalso(resp(200, { ...OK, foto_url: 'https://malo.example/x.png' }))
    await expect(cliente(f).subir(12, new Blob([]))).rejects.toBeInstanceOf(ErrorApi)
  })

  it('una respuesta sin ancho entero se rechaza', async () => {
    const f = fetchFalso(resp(200, { ...OK, ancho: 'x' }))
    await expect(cliente(f).subir(12, new Blob([]))).rejects.toBeInstanceOf(ErrorApi)
  })
})

describe('fotosApi: cada error del contrato llega como ErrorApi con su código y mensaje', () => {
  const CASOS: Array<[string, number, string, string, 'subir' | 'quitarFondo' | 'quitar']> = [
    ['413', 413, 'foto_muy_grande', 'La foto pesa más de 5 MB. Elegí una más liviana.', 'subir'],
    ['400 foto_invalida', 400, 'foto_invalida', 'La imagen no se pudo leer. Usá una foto JPG o PNG.', 'subir'],
    ['400 foto_dimensiones', 400, 'foto_dimensiones', 'La foto es muy grande: hasta 4096 píxeles por lado.', 'subir'],
    ['500 foto_no_guardada', 500, 'foto_no_guardada', 'No se pudo guardar la foto. Probá de nuevo.', 'subir'],
    ['404', 404, 'no_existe', 'Eso no existe.', 'quitar'],
    ['409 sin_foto', 409, 'sin_foto', 'Primero cargá una foto.', 'quitarFondo'],
    ['409 ia_desactivada', 409, 'ia_desactivada', 'La IA está desactivada.', 'quitarFondo'],
    ['409 ia_sin_clave', 409, 'ia_sin_clave', 'Falta cargar la clave de la IA.', 'quitarFondo'],
    ['409 foto_cambio', 409, 'foto_cambio', 'La foto cambió mientras se quitaba el fondo. Probá de nuevo.', 'quitarFondo'],
    ['409 quitando_fondo', 409, 'quitando_fondo', 'Ya se está quitando el fondo de esta foto.', 'quitarFondo'],
    ['409 ya_sin_fondo', 409, 'ya_sin_fondo', 'Esta foto ya no tiene fondo.', 'quitarFondo'],
    ['502 ia_clave_rechazada', 502, 'ia_clave_rechazada', 'La IA rechazó la clave. Revisala en Configuración.', 'quitarFondo'],
    ['502 ia_respuesta_invalida', 502, 'ia_respuesta_invalida', 'La IA contestó algo que no se entendió. Probá de nuevo.', 'quitarFondo'],
    ['503', 503, 'ia_no_disponible', 'No se pudo conectar con la IA. Probá más tarde.', 'quitarFondo'],
    ['403', 403, 'sin_permiso', 'Esto lo puede hacer solo el Dueño.', 'quitarFondo'],
    ['429', 429, 'tope_quitar_fondo', 'Llegaste al tope de fondos quitados de hoy. Probá mañana.', 'quitarFondo'],
  ]
  it.each(CASOS)('%s', async (_n, estado, codigo, mensaje, accion) => {
    const f = fetchFalso(resp(estado, { error: { codigo, mensaje } }))
    const c = cliente(f)
    const p = accion === 'subir' ? c.subir(12, new Blob([])) : accion === 'quitar' ? c.quitar(12) : c.quitarFondo(12)
    const e = await p.then(
      () => null,
      (x: unknown) => x,
    )
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe(codigo)
    expect((e as ErrorApi).estado).toBe(estado)
    expect((e as ErrorApi).message).toBe(mensaje)
    expect(f).toHaveBeenCalledTimes(1)
  })

  it('sin red: sin_conexion y sin reintentar', async () => {
    const f = fetchFalso(new TypeError('caída'))
    const e = await cliente(f).subir(12, new Blob([])).catch((x: unknown) => x)
    expect((e as ErrorApi).codigo).toBe('sin_conexion')
    expect(f).toHaveBeenCalledTimes(1)
  })
})

describe('fotosApi: copiarComoDataURL (el «Antes» del modal)', () => {
  it('pide la foto al mismo origen y la devuelve como data:', async () => {
    const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => new Response(new Uint8Array([137, 80, 78, 71]), { status: 200, headers: { 'Content-Type': 'image/png' } }))
    const c = crearClienteFotos(crearApi({ fetch: f as unknown as typeof fetch }), f as unknown as typeof fetch)
    const d = await c.copiarComoDataURL('/api/productos/12/foto?v=ab12')
    expect(d).toBe('data:image/png;base64,iVBORw==')
    const [url, init] = f.mock.calls[0]
    expect(String(url)).toBe('/api/productos/12/foto?v=ab12')
    expect(init?.credentials).toBe('same-origin')
  })

  it('error HTTP, sin red o ruta ajena → null', async () => {
    const f404 = vi.fn(async () => resp(404, { error: { codigo: 'sin_foto', mensaje: 'x' } }))
    expect(await crearClienteFotos(crearApi({ fetch: f404 as unknown as typeof fetch }), f404 as unknown as typeof fetch).copiarComoDataURL('/api/productos/12/foto')).toBeNull()
    const fRed = vi.fn(async () => {
      throw new TypeError('caída')
    })
    expect(await crearClienteFotos(crearApi({ fetch: fRed as unknown as typeof fetch }), fRed as unknown as typeof fetch).copiarComoDataURL('/api/productos/12/foto')).toBeNull()
    const fOk = vi.fn()
    const c = crearClienteFotos(crearApi({ fetch: fOk as unknown as typeof fetch }), fOk as unknown as typeof fetch)
    expect(await c.copiarComoDataURL('https://malo.example/x.png')).toBeNull()
    expect(fOk).not.toHaveBeenCalled()
  })
})

// T-DIS-22 (RF-12, propuesta 0062, ADR 0080): «Usar esta foto» manda solo el código; la foto la baja el backend.
describe('fotosApi: usar la foto sugerida (RF-12)', () => {
  const ATRIBUCION = { fuente: 'openfoodfacts', licencia: 'CC BY-SA 3.0', enlace: 'https://ficha.example/product/7790000000010' }

  it('POST /api/productos/{id}/foto/sugerida con el código y mapea la foto y su atribución', async () => {
    const f = fetchFalso(resp(200, { ...OK, atribucion: ATRIBUCION }))
    expect(await cliente(f).usarSugerida(12, '7790000000010')).toEqual({ ...FOTO, atribucion: ATRIBUCION })
    const [url, init] = f.mock.calls[0]
    expect(String(url)).toBe('/api/productos/12/foto/sugerida')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({ codigo: '7790000000010' })
  })

  it('nunca manda una dirección: lo que no es un código de barras no sale', async () => {
    const f = fetchFalso()
    for (const codigo of ['https://imagenes.example/a.jpg', '', '123', '779000000001a', '7790000000010/../x']) {
      await expect(cliente(f).usarSugerida(12, codigo)).rejects.toMatchObject({ codigo: 'datos_invalidos' })
    }
    await expect(cliente(f).usarSugerida(0, '7790000000010')).rejects.toBeInstanceOf(ErrorApi)
    expect(f).not.toHaveBeenCalled()
  })

  it('una atribución con otra forma queda en null y un enlace que no es https se descarta', async () => {
    const f = fetchFalso(resp(200, OK), resp(200, { ...OK, atribucion: { ...ATRIBUCION, enlace: 'javascript:alert(1)' } }))
    expect((await cliente(f).usarSugerida(12, '7790000000010')).atribucion).toBeNull()
    expect((await cliente(f).usarSugerida(12, '7790000000010')).atribucion).toEqual({ ...ATRIBUCION, enlace: '' })
  })

  it('los errores del contrato llegan como ErrorApi (502 de la fuente, 403 del Cajero)', async () => {
    const f = fetchFalso(
      resp(502, { error: { codigo: 'foto_sugerida_no_disponible', mensaje: 'No se pudo traer la foto sugerida. Probá de nuevo o subí una foto.' } }),
      resp(403, { error: { codigo: 'sin_permiso', mensaje: 'Esto lo puede hacer solo el Dueño.' } }),
    )
    await expect(cliente(f).usarSugerida(12, '7790000000010')).rejects.toMatchObject({ codigo: 'foto_sugerida_no_disponible', estado: 502 })
    await expect(cliente(f).usarSugerida(12, '7790000000010')).rejects.toMatchObject({ codigo: 'sin_permiso', estado: 403 })
  })
})
