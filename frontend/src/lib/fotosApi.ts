// Cliente de las fotos del producto (RF-56, T-PC5-04): subir (cuerpo crudo), quitar fondo con la IA, quitar la foto y
// copiar la actual como data: (el «Antes» del modal: la CSP solo deja 'self' y data: en <img>, y GET …/foto ignora
// ?v=, así que se copia antes de pedir el cambio). Sin reintentos: el backend decide y sus errores llegan como ErrorApi.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export interface FotoGuardada {
  fotoUrl: string
  formato: string
  ancho: number
  alto: number
}

export interface ClienteFotos {
  subir(id: number, foto: Blob): Promise<FotoGuardada>
  quitarFondo(id: number): Promise<FotoGuardada>
  quitar(id: number): Promise<void>
  /** La foto como `data:` (null si no se pudo leer o la ruta no es propia). */
  copiarComoDataURL(fotoUrl: string): Promise<string | null>
}

/** Solo rutas propias de la foto: `/api/productos/<id>/foto` con o sin `?v=…`. Cualquier otra cosa es null. */
export function fotoUrlPropia(v: unknown): string | null {
  return typeof v === 'string' && /^\/api\/productos\/[1-9][0-9]*\/foto(\?v=[A-Za-z0-9]+)?$/.test(v) ? v : null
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

    async quitarFondo(id) {
      exigirId(id)
      return mapear(await api.pedir<unknown>('POST', `/api/productos/${id}/foto/quitar-fondo`))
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
