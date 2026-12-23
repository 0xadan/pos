// Precios desactualizados (RF-45, HU-15 @PC-6): cliente de GET /api/productos/desactualizados (solo Dueño; al Cajero
// el backend le da 403). Importes en centavos enteros; lo que falta llega como [] / null.
import type { Api } from './api'

export type TipoFila = 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'

export interface ProductoDesactualizado {
  productoId: number
  nombre: string
  marca: string | null
  referencia: string | null
  tipo: TipoFila
  categoriaId: number
  categoriaNombre: string
  rubroNombre: string
  precioVentaCentavos: number | null
  precioKgCentavos: number | null
  precioActualizadoEn: string
  diasSinCambio: number
  /** N11: cuánto cambió el costo desde el último cambio de precio, en pb; null = sin compras. */
  costoVariacionPb: number | null
}

export interface PreciosDesactualizados {
  dias: number
  actualizadoAntesDe: string
  total: number
  productos: ProductoDesactualizado[]
}

type J = Record<string, unknown>
const obj = (v: unknown): J => (typeof v === 'object' && v !== null ? (v as J) : {})
const txt = (v: unknown): string => (typeof v === 'string' ? v : '')
const txtONull = (v: unknown): string | null => (typeof v === 'string' ? v : null)
const num = (v: unknown): number => (typeof v === 'number' && Number.isFinite(v) ? v : 0)
const numONull = (v: unknown): number | null => (typeof v === 'number' && Number.isSafeInteger(v) ? v : null)
const TIPOS: readonly TipoFila[] = ['NORMAL', 'PESABLE', 'PRECIO_LIBRE']

export function parsearDesactualizados(json: unknown): PreciosDesactualizados {
  const j = obj(json)
  const filas = Array.isArray(j.productos) ? j.productos.map(obj) : []
  return {
    dias: num(j.dias),
    actualizadoAntesDe: txt(j.actualizado_antes_de),
    total: num(j.total),
    productos: filas.map((p) => ({
      productoId: num(p.producto_id),
      nombre: txt(p.nombre),
      marca: txtONull(p.marca),
      referencia: txtONull(p.referencia),
      tipo: TIPOS.includes(p.tipo as TipoFila) ? (p.tipo as TipoFila) : 'NORMAL',
      categoriaId: num(p.categoria_id),
      categoriaNombre: txt(p.categoria_nombre),
      rubroNombre: txt(p.rubro_nombre),
      precioVentaCentavos: numONull(p.precio_venta_centavos),
      precioKgCentavos: numONull(p.precio_kg_centavos),
      precioActualizadoEn: txt(p.precio_actualizado_en),
      diasSinCambio: num(p.dias_sin_cambio),
      costoVariacionPb: numONull(p.costo_variacion_pb),
    })),
  }
}

export function urlDesactualizados(desde?: number, limite?: number, dias?: number): string {
  const q = new URLSearchParams()
  if (desde !== undefined) q.set('desde', String(desde))
  if (limite !== undefined) q.set('limite', String(limite))
  if (dias !== undefined) q.set('dias', String(dias))
  const s = q.toString()
  return `/api/productos/desactualizados${s ? `?${s}` : ''}`
}

export interface ClientePrecios {
  obtener(desde?: number, limite?: number, signal?: AbortSignal, dias?: number): Promise<PreciosDesactualizados>
}

export function crearClientePrecios(api: Api): ClientePrecios {
  return {
    async obtener(desde, limite, signal, dias) {
      const r = await api.pedir<unknown>('GET', urlDesactualizados(desde, limite, dias), undefined, signal ? { signal } : undefined)
      return parsearDesactualizados(r)
    },
  }
}
