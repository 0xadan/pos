// La foto rápida de un producto (RF-56): el recorte, cómo se guarda y cómo se le quita el fondo. Sin pantalla.
import { ErrorApi } from '../../lib/api'
import { crearClienteFotos } from '../../lib/fotosApi'
import { crearClienteProductos } from '../../lib/productosApi'
import type { Anotaciones } from '../stores/anotaciones.svelte'
import type { Anotacion } from './anotaciones'
import type { ApiCelular } from './apiCelular'

/** La PC puede tardar 45 s en quitar el fondo. */
const ESPERA_FONDO_MS = 60_000
/** Lado más largo que se guarda. */
const LADO_MAXIMO = 1600

export interface Recorte {
  x: number
  y: number
  lado: number
}

/** Qué parte del video se ve dentro del recuadro; el video llena la caja y le sobra de un lado (object-fit: cover). */
export function recortar(video: { ancho: number; alto: number }, caja: { ancho: number; alto: number }, guia: Recorte): Recorte {
  const escala = Math.max(caja.ancho / video.ancho, caja.alto / video.alto)
  const lado = Math.min(guia.lado / escala, video.ancho, video.alto)
  const dentro = (v: number, max: number) => Math.min(Math.max(v, 0), max)
  return {
    x: dentro((guia.x + (video.ancho * escala - caja.ancho) / 2) / escala, video.ancho - lado),
    y: dentro((guia.y + (video.alto * escala - caja.alto) / 2) / escala, video.alto - lado),
    lado,
  }
}

export interface Sacada {
  blob: Blob
  /** Como `data:`: la app no puede mostrar una imagen `blob:`. */
  vista: string
}

/** null si la cámara todavía no dio imagen. */
export async function sacar(video: HTMLVideoElement, guia: Element): Promise<Sacada | null> {
  if (video.videoWidth === 0) return null
  const caja = video.getBoundingClientRect()
  const g = guia.getBoundingClientRect()
  const r = recortar({ ancho: video.videoWidth, alto: video.videoHeight }, { ancho: caja.width, alto: caja.height }, { x: g.left - caja.left, y: g.top - caja.top, lado: g.width })
  const lienzo = document.createElement('canvas')
  lienzo.width = lienzo.height = Math.round(Math.min(r.lado, LADO_MAXIMO))
  lienzo.getContext('2d')!.drawImage(video, r.x, r.y, r.lado, r.lado, 0, 0, lienzo.width, lienzo.height)
  const blob = await new Promise<Blob | null>((si) => lienzo.toBlob(si, 'image/jpeg', 0.9))
  return blob === null ? null : { blob, vista: lienzo.toDataURL('image/jpeg', 0.9) }
}

/** Por dónde sube una foto de la cola. */
export function rutaDeFoto(a: Pick<Anotacion, 'tipo' | 'clave' | 'hora' | 'quien' | 'datos'>): string {
  if (a.tipo !== 'FOTO') return `/api/celular/compras/${a.datos.pedido_id}/fotos`
  const q = new URLSearchParams({ clave: a.clave, hora: a.hora, ...(a.quien ? { usuario: String(a.quien.id) } : {}) })
  return `/api/celular/productos/${a.datos.producto_id}/foto?${q}`
}

export interface SinFondo {
  antes: string
  despues: string
  /** Vuelve a la que tenía el fondo. */
  volver: () => Promise<void>
}

export function crearFotosCelular(op: { api: Pick<ApiCelular, 'pedir' | 'fetch'>; cola: Pick<Anotaciones, 'anotar' | 'subir' | 'buscar' | 'descartar' | 'tiene'> }) {
  const fotos = crearClienteFotos({ pedir: (m, r, c) => op.api.pedir(m, r, c, { esperaMs: ESPERA_FONDO_MS }) }, op.api.fetch)
  const productos = crearClienteProductos({ pedir: op.api.pedir })

  return {
    /** Hay una sacada que todavía no subió. */
    porSubir: (id: number): boolean => op.cola.tiene('FOTO', id),

    /**
     * Siempre por la cola: dos del mismo producto suben en orden y una respuesta perdida no la repite.
     * «anotada»: quedó en el celular y sube sola.
     */
    async guardar(p: { id: number; nombre: string }, foto: Blob): Promise<'guardada' | 'anotada'> {
      const clave = await op.cola.anotar({ tipo: 'FOTO', nombre: p.nombre, datos: { producto_id: p.id }, foto })
      await op.cola.subir()
      const a = op.cola.buscar(clave)
      if (a === undefined) return 'guardada'
      if (a.motivo === undefined) return 'anotada'
      // Se dice acá mismo: no hace falta que además quede para resolver.
      await op.cola.descartar(clave)
      throw new ErrorApi('foto_rechazada', a.motivo, 400)
    },

    /** La foto como `data:`; null si no se pudo traer. */
    ver: (url: string): Promise<string | null> => fotos.copiarComoDataURL(url),

    /** De la foto que tiene el producto en la PC. Manda la foto a Google. */
    async quitarFondo(id: number): Promise<SinFondo> {
      const conFondo = (await productos.ver(id)).fotoUrl
      const antes = conFondo === null ? null : await fotos.copiarComoDataURL(conFondo)
      if (conFondo === null || antes === null) throw new ErrorApi('sin_foto', 'No se pudo traer la foto.', 0)
      const { fotoUrl } = await fotos.quitarFondo(id)
      const despues = await fotos.copiarComoDataURL(fotoUrl)
      // Ya se quitó: solo falta poder mostrarla.
      if (despues === null) throw new ErrorApi('sin_conexion', '', 0)
      return { antes, despues, volver: async () => void (await fotos.volver(id, fotoUrl, conFondo)) }
    },
  }
}
export type FotosCelular = ReturnType<typeof crearFotosCelular>

export const SE_CORTO_FONDO = 'Se cortó la conexión. Mirá en la ficha cómo quedó.'

/** Qué decir si no se pudo quitar el fondo: la original ya está guardada. */
export function falloDeFondo(e: unknown): string {
  if (!(e instanceof ErrorApi)) return 'No se pudo quitar el fondo. Queda la original.'
  if (e.codigo === 'sin_conexion') return SE_CORTO_FONDO
  if (e.codigo === 'ya_sin_fondo') return e.message
  if (e.estado >= 500 || e.message === '') return 'No se pudo quitar el fondo. Queda la original.'
  return `${e.message} Queda la original.`
}
