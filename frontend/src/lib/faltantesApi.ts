// «Se acabó» (RF-18, RF-30, HU-14, CP-87; ADR 0118): cliente HTTP y textos. La marca la pone o la quita cualquier
// operador, sin PIN; si sigue vigente lo calcula el backend. Se piden aparte de la búsqueda (RNF-01). T-NUE-136.
import { type Api } from './api'
import { hoyLocal } from './fecha'
import { fechaEnAR } from './periodo'
import { validadores } from './respuesta'

const { invalido } = validadores()

/** «Se acabó» o «Queda poco». */
export type NivelFaltante = 'ACABADO' | 'POCO'

/** Quién anotó el producto, cuándo y cuánto falta. */
export interface Anotado {
  nivel: NivelFaltante
  anotadoEn: string
  usuarioNombre: string
}

export interface Faltante extends Anotado {
  productoId: number
}

export interface ClienteFaltantes {
  listar(): Promise<Faltante[]>
  /** Sin nivel, «Se acabó». Con el otro nivel reemplaza la marca que haya. */
  anotar(productoId: number, nivel?: NivelFaltante): Promise<Faltante>
  quitar(productoId: number): Promise<void>
}

export function mapearAnotado(v: unknown): Anotado {
  const o = (v ?? {}) as Record<string, unknown>
  if (typeof o.anotado_en !== 'string' || Number.isNaN(Date.parse(o.anotado_en)) || typeof o.usuario_nombre !== 'string') throw invalido()
  return { anotadoEn: o.anotado_en, usuarioNombre: o.usuario_nombre, nivel: o.nivel === 'POCO' ? 'POCO' : 'ACABADO' }
}

function mapearFaltante(v: unknown): Faltante {
  const id = (v as { producto_id?: unknown } | null)?.producto_id
  if (typeof id !== 'number' || !Number.isSafeInteger(id)) throw invalido()
  return { productoId: id, ...mapearAnotado(v) }
}

export function crearClienteFaltantes(api: Api): ClienteFaltantes {
  return {
    async listar() {
      const r = await api.pedir<unknown>('GET', '/api/faltantes')
      if (!Array.isArray(r)) throw invalido()
      return r.map(mapearFaltante)
    },
    async anotar(id, nivel = 'ACABADO') {
      return mapearFaltante(await api.pedir<unknown>('POST', `/api/productos/${id}/faltante`, nivel === 'ACABADO' ? undefined : { nivel }))
    },
    async quitar(id) {
      await api.pedir<void>('DELETE', `/api/productos/${id}/faltante`)
    },
  }
}

/** «hoy», «ayer» o «28/12», en hora de Buenos Aires. */
export function diaAnotado(anotadoEn: string, ahora: Date = new Date()): string {
  const fecha = fechaEnAR(new Date(anotadoEn))
  if (fecha === hoyLocal(ahora)) return 'hoy'
  if (fecha === fechaEnAR(new Date(ahora.getTime() - 86_400_000))) return 'ayer'
  const [, m, d] = fecha.split('-')
  return `${d}/${m}`
}

/** «Anotado hoy» o «Anotado el 24/12», en hora de Buenos Aires. */
export function textoAnotado(anotadoEn: string, ahora: Date = new Date()): string {
  const fecha = fechaEnAR(new Date(anotadoEn))
  if (fecha === hoyLocal(ahora)) return 'Anotado hoy'
  const [, m, d] = fecha.split('-')
  return `Anotado el ${d}/${m}`
}

/** Aviso al lado de «Editar el pedido»; null si al borrador no le falta ninguno. */
export function textoFueraDelBorrador(n: number): string | null {
  if (n <= 0) return null
  return n === 1 ? '1 anotado no está en el borrador.' : `${n} anotados no están en el borrador.`
}
