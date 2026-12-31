// Publicar ofertas desde el celular (RF-57, HU-11, CP-27; láminas 04b y 04p): los diseños, qué foto falta y el menú
// Compartir del teléfono. Sin pantalla. El sistema no manda nada: lo manda la persona desde WhatsApp.
import type { Api } from '../../lib/api'
import { crearClienteDifundir, type PropuestaIA } from '../../lib/difundirApi'
import { crearClienteFotos } from '../../lib/fotosApi'
import { crearClientePublicacion, type Publicacion } from '../../lib/publicacionApi'
import type { Medir } from '../../lib/publicar/ajuste'
import { armarPiezaFotos } from '../../lib/publicar/piezaFotos'
import { armarPiezaVarias, type Pieza } from '../../lib/publicar/piezaVarias'
import type { ApiCelular } from './apiCelular'
import { ESPERA_RESPUESTA_MS } from './asistenteCelular'

export const MAXIMO_OFERTAS = 6
const ESPERA_FOTO_MS = 15_000

export interface PiezaCelular {
  ofertas: Publicacion[]
  texto: string
  comercio: string
  direccion: string
  /** Productos que en la PC no tienen foto. */
  sinFoto: { id: number; nombre: string }[]
  /** Hay fotos que no se pudieron traer. */
  faltanBajar: boolean
}

export interface Diseno {
  id: 'azul' | 'claro' | 'lista' | 'estado'
  /** Lo que se agrega a «Diseño 4 de 4». */
  para?: string
  conFoto: boolean
  armar: (p: PiezaCelular, omitidas: ReadonlySet<string>, medir: Medir) => Pieza
}

/** Una foto que no se pudo dibujar: la pieza se arma sin ella. */
const sin = (ofertas: Publicacion[], omitidas: ReadonlySet<string>): Publicacion[] =>
  ofertas.map((o) => ({ ...o, items: o.items.map((i) => (i.fotoUrl !== null && omitidas.has(i.fotoUrl) ? { ...i, fotoUrl: null } : i)) }))

export const DISENOS: readonly Diseno[] = [
  { id: 'azul', conFoto: true, armar: (p, o, m) => armarPiezaFotos(sin(p.ofertas, o), p, 'azul', 1350, m) },
  { id: 'claro', conFoto: true, armar: (p, o, m) => armarPiezaFotos(sin(p.ofertas, o), p, 'claro', 1350, m) },
  { id: 'lista', conFoto: false, armar: (p, _o, m) => armarPiezaVarias(p.ofertas, p.comercio, 'posteo', m) },
  { id: 'estado', para: 'para Estados', conFoto: true, armar: (p, o, m) => armarPiezaFotos(sin(p.ofertas, o), p, 'azul', 1920, m) },
]

/** «Diseño 4 de 4 · para Estados». */
export const rotuloDiseno = (i: number): string => `Diseño ${i + 1} de ${DISENOS.length}${DISENOS[i].para ? ` · ${DISENOS[i].para}` : ''}`

export const vecino = (i: number, paso: 1 | -1): number => (i + paso + DISENOS.length) % DISENOS.length

/** Los productos sin foto de las ofertas, sin repetir. */
export function productosSinFoto(ofertas: readonly Publicacion[]): { id: number; nombre: string }[] {
  const vistos = new Map<number, string>()
  for (const o of ofertas) for (const i of o.items) if (i.fotoUrl === null) vistos.set(i.productoId, i.nombre)
  return [...vistos].map(([id, nombre]) => ({ id, nombre }))
}

export function tituloSinFoto(faltan: readonly { nombre: string }[], ofertas: readonly Publicacion[]): string {
  if (faltan.length > 1) return `${faltan.length} productos no tienen foto`
  return ofertas.length === 1 && ofertas[0].items.length === 1 ? 'Este producto no tiene foto' : `${faltan[0].nombre} no tiene foto`
}

/** «1,2» de la dirección; null si no son ofertas. */
export function idsDe(parte: string | undefined): number[] | null {
  const ids = (parte ?? '').split(',').map(Number)
  return ids.length <= MAXIMO_OFERTAS && new Set(ids).size === ids.length && ids.every((n) => Number.isInteger(n) && n > 0) ? ids : null
}

export function textoCupo(cupo: { usados: number; total: number } | null): string {
  if (cupo === null) return ''
  const n = Math.max(cupo.total - cupo.usados, 0)
  return n === 0 ? ' · no quedan hoy' : ` · ${n === 1 ? 'queda 1' : `quedan ${n}`} hoy`
}

export function crearPublicarCelular(api: Pick<ApiCelular, 'pedir' | 'fetch'>, traer?: (url: string) => Promise<string | null>) {
  const difundir = crearClienteDifundir({ pedir: (m, r, c) => api.pedir(m, r, c, r.endsWith('/texto-ia') ? { esperaMs: ESPERA_RESPUESTA_MS } : undefined) })
  const publicacion = crearClientePublicacion(api as Api)
  // Una imagen común no puede llevar la llave del Dueño: la foto se baja aparte y se dibuja como `data:`.
  const fotos = crearClienteFotos(api as Api, (u, i) => api.fetch(u, { ...i, signal: AbortSignal.timeout(ESPERA_FOTO_MS) }))
  const bajar = traer ?? ((u: string) => fotos.copiarComoDataURL(u))
  return {
    async cargar(ids: number[]): Promise<PiezaCelular> {
      const p = await difundir.piezaConVarias(ids)
      const urls = [...new Set(p.ofertas.flatMap((o) => o.items.flatMap((i) => (i.fotoUrl === null ? [] : [i.fotoUrl]))))]
      const datos = new Map(await Promise.all(urls.map(async (u) => [u, await bajar(u)] as const)))
      return {
        ofertas: p.ofertas.map((o) => ({ ...o, items: o.items.map((i) => ({ ...i, fotoUrl: i.fotoUrl === null ? null : (datos.get(i.fotoUrl) ?? null) })) })),
        texto: p.texto,
        comercio: p.comercio,
        direccion: p.direccion,
        sinFoto: productosSinFoto(p.ofertas),
        faltanBajar: urls.some((u) => datos.get(u) === null),
      }
    },
    /** Gasta una consulta del cupo del día. */
    proponer: (ids: number[]): Promise<PropuestaIA> => difundir.proponerConIA(ids),
    async marcar(ids: number[]): Promise<void> {
      await Promise.all(ids.map((id) => publicacion.marcarPublicada(id)))
    },
  }
}
export type PublicarCelular = ReturnType<typeof crearPublicarCelular>

// ── Compartir ──

type Navegador = { share?: (d: ShareData) => Promise<void>; canShare?: (d: ShareData) => boolean }
const navegador = (): Navegador => navigator as Navegador

/** Hay menú Compartir y acepta imágenes. */
export function puedeCompartir(imagen: File, n: Navegador = navegador()): boolean {
  try {
    return typeof n.share === 'function' && n.canShare?.({ files: [imagen] }) === true
  } catch {
    return false
  }
}

/** Se llama en el mismo toque: si no, el navegador no abre el menú. */
export async function compartir(imagen: File, texto: string, n: Navegador = navegador()): Promise<'elegido' | 'cancelado' | 'no_se_pudo'> {
  try {
    await n.share!({ files: [imagen], ...(texto.trim() === '' ? {} : { text: texto }) })
    return 'elegido'
  } catch (e) {
    return (e as { name?: string } | null)?.name === 'AbortError' ? 'cancelado' : 'no_se_pudo'
  }
}

export const nombreDeImagen = (hoy: string): string => `oferta-${hoy}.png`

/** Baja la imagen a las descargas del teléfono. */
export function guardarImagen(imagen: File, documento: Document = document): void {
  const url = URL.createObjectURL(imagen)
  const a = documento.createElement('a')
  a.href = url
  a.download = imagen.name
  a.click()
  // Android tarda en empezar a leerla.
  setTimeout(() => URL.revokeObjectURL(url), 60_000)
}

/** Lo que se estaba armando: ir a sacar la foto que falta no lo pierde. Vive mientras la app está abierta. */
export interface Borrador {
  /** Solo si lo cambió la persona: el que arma la PC se pide de nuevo, por si cambió un precio. */
  texto?: string
  diseno: number
}
export function crearBorradores() {
  const guardados = new Map<string, Borrador>()
  return {
    leer: (ids: readonly number[]): Borrador | undefined => guardados.get(ids.join()),
    guardar: (ids: readonly number[], b: Borrador): void => void guardados.set(ids.join(), b),
    olvidar: (): void => guardados.clear(),
  }
}
export type Borradores = ReturnType<typeof crearBorradores>
