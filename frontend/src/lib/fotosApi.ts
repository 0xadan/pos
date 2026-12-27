// Cliente de las fotos del producto (RF-56, T-PC5-04): subir (cuerpo crudo), usar la foto que sugiere una fuente de
// códigos (RF-12, T-DIS-22: la baja el backend a partir del código, nunca se le pasa una dirección), quitar fondo con la IA, quitar la foto y
// copiar la actual como data: (el «Antes» del modal: la CSP solo deja 'self' y data: en <img>, y GET …/foto ignora
// ?v=, así que se copia antes de pedir el cambio). Sin reintentos: el backend decide y sus errores llegan como ErrorApi.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { fotoUrlPropia } from './fotoUrl'
import { mapearAtribucion, type AtribucionFoto } from './ean'

/** Una foto de internet para el código de un producto; `url` es una ruta de este sistema. */
export interface OpcionFoto {
  codigo: string
  url: string
  fuente: string
}

export interface FotoGuardada {
  fotoUrl: string
  formato: string
  ancho: number
  alto: number
}

export interface FotoSugeridaGuardada extends FotoGuardada {
  atribucion: AtribucionFoto | null
}

export interface ClienteFotos {
  subir(id: number, foto: Blob): Promise<FotoGuardada>
  /** «Usar esta foto» (solo el Dueño): el backend baja la foto sugerida del código y la deja como foto del producto. */
  usarSugerida(id: number, codigo: string, fuente?: string): Promise<FotoSugeridaGuardada>
  /** «Usar la foto sugerida» de un producto guardado (ADR 0095): sale a internet; solo cuando el Dueño lo toca. */
  buscarSugerida(id: number): Promise<OpcionFoto[]>
  quitarFondo(id: number): Promise<FotoGuardada>
  /** Vuelve a la foto anterior (solo el Dueño): el archivo sigue en el servidor, con su atribución. */
  volver(id: number, actualUrl: string, anteriorUrl: string): Promise<FotoGuardada>
  quitar(id: number): Promise<void>
  /** La foto como `data:` (null si no se pudo leer o la ruta no es propia). */
  copiarComoDataURL(fotoUrl: string): Promise<string | null>
}

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function exigirId(id: number): void {
  if (!Number.isSafeInteger(id) || id <= 0) throw new ErrorApi('datos_invalidos', 'Ese número no es válido.', 0)
}

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) throw invalido()
  return v
}

function mapear(v: unknown): FotoGuardada {
  if (typeof v !== 'object' || v === null) throw invalido()
  const o = v as Record<string, unknown>
  const fotoUrl = fotoUrlPropia(o.foto_url)
  if (fotoUrl === null || typeof o.formato !== 'string') throw invalido()
  return { fotoUrl, formato: o.formato, ancho: entero(o.ancho), alto: entero(o.alto) }
}

/** La miniatura sugerida tiene que ser una ruta de este sistema. */
const fotoUrlPropiaEan = (v: unknown): string | null => (typeof v === 'string' && /^\/api\/catalogo\/ean\/[0-9]{8,14}\/foto-sugerida(\?fuente=[a-z]+)?$/.test(v) ? v : null)

export function mapearOpcionFoto(v: unknown): OpcionFoto {
  if (typeof v !== 'object' || v === null) throw invalido()
  const o = v as Record<string, unknown>
  const url = fotoUrlPropiaEan(o.url)
  if (typeof o.codigo !== 'string' || typeof o.fuente !== 'string' || url === null) throw invalido()
  return { codigo: o.codigo, url, fuente: o.fuente }
}

/** El `?v=` de una foto propia: identifica el archivo. */
const versionFoto = (url: string): string | null => (fotoUrlPropia(url) === null ? null : (/\?v=(.+)$/.exec(url)?.[1] ?? null))

function base64(bytes: Uint8Array): string {
  let s = ''
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  return btoa(s)
}

export function crearClienteFotos(api: Api, buscar: typeof fetch = (...a) => globalThis.fetch(...a)): ClienteFotos {
  return {
    async subir(id, foto) {
      exigirId(id)
      return mapear(await api.pedir<unknown>('POST', `/api/productos/${id}/foto`, foto))
    },

    async usarSugerida(id, codigo, fuente) {
      exigirId(id)
      if (!/^[0-9]{8,14}$/.test(codigo)) throw new ErrorApi('datos_invalidos', 'Ese código no es válido.', 0)
      const r = await api.pedir<unknown>('POST', `/api/productos/${id}/foto/sugerida`, fuente === undefined ? { codigo } : { codigo, fuente })
      return { ...mapear(r), atribucion: mapearAtribucion((r as Record<string, unknown>).atribucion) }
    },

    async buscarSugerida(id) {
      exigirId(id)
      const o = (await api.pedir<unknown>('POST', `/api/productos/${id}/foto/sugerida/buscar`)) as Record<string, unknown> | null
      if (o === null || !Array.isArray(o.opciones) || o.opciones.length === 0) throw invalido()
      return o.opciones.map(mapearOpcionFoto)
    },

    async quitarFondo(id) {
      exigirId(id)
      return mapear(await api.pedir<unknown>('POST', `/api/productos/${id}/foto/quitar-fondo`))
    },

    async volver(id, actualUrl, anteriorUrl) {
      exigirId(id)
      const [actual, anterior] = [versionFoto(actualUrl), versionFoto(anteriorUrl)]
      if (actual === null || anterior === null) throw new ErrorApi('datos_invalidos', 'No encontramos la foto anterior.', 0)
      return mapear(await api.pedir<unknown>('POST', `/api/productos/${id}/foto/volver`, { actual, anterior }))
    },

    async quitar(id) {
      exigirId(id)
      await api.pedir<void>('DELETE', `/api/productos/${id}/foto`)
    },

    async copiarComoDataURL(fotoUrl) {
      if (fotoUrlPropia(fotoUrl) === null) return null
      try {
        const res = await buscar(fotoUrl, { credentials: 'same-origin' })
        if (!res.ok) return null
        const tipo = res.headers.get('Content-Type')?.split(';')[0].trim() ?? ''
        if (tipo !== 'image/png' && tipo !== 'image/jpeg') return null
        return `data:${tipo};base64,${base64(new Uint8Array(await res.arrayBuffer()))}`
      } catch {
        return null
      }
    },
  }
}
