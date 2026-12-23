// Datos de la ficha y de la lista de Productos que se suman al ABM (ADR 0086): «Para revisar», stock inicial del alta,
// «Avisar con» (stock mínimo) y lo vendido en el mes. Cantidades en milésimas enteras; sin reintentos.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export type FiltroRevisar = 'por_vencer' | 'sin_costo' | 'precio_viejo' | 'sin_foto'

export interface ParaRevisar {
  filtro: FiltroRevisar
  cantidad: number
}

export interface ResumenVentas {
  vendidoMesMilesimas: number
  /** AAAA-MM-DD o null si nunca se compró. */
  ultimaCompra: string | null
}

export interface ClienteFichaProducto {
  paraRevisar(): Promise<ParaRevisar[]>
  fijarStockInicial(id: number, cantidadMilesimas: number): Promise<void>
  /** null = sin aviso. */
  fijarStockMinimo(id: number, unidades: number | null): Promise<void>
  resumenVentas(id: number): Promise<ResumenVentas>
}

const FILTROS: readonly string[] = ['por_vencer', 'sin_costo', 'precio_viejo', 'sin_foto']

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) throw invalido()
  return v
}

export function crearClienteFichaProducto(api: Api): ClienteFichaProducto {
  return {
    async paraRevisar() {
      const r = await api.pedir<unknown>('GET', '/api/productos/para-revisar')
      if (!Array.isArray(r)) throw invalido()
      return r.map((v) => {
        const o = v as Record<string, unknown>
        if (typeof o.filtro !== 'string' || !FILTROS.includes(o.filtro)) throw invalido()
        return { filtro: o.filtro as FiltroRevisar, cantidad: entero(o.cantidad) }
      })
    },
    async fijarStockInicial(id, cantidadMilesimas) {
      await api.pedir<void>('POST', `/api/productos/${id}/stock/inicial`, { cantidad_milesimas: cantidadMilesimas })
    },
    async fijarStockMinimo(id, unidades) {
      await api.pedir<void>('PUT', `/api/productos/${id}/stock-minimo`, { unidades })
    },
    async resumenVentas(id) {
      const r = await api.pedir<unknown>('GET', `/api/productos/${id}/resumen-ventas`)
      if (typeof r !== 'object' || r === null) throw invalido()
      const o = r as Record<string, unknown>
      return {
        vendidoMesMilesimas: entero(o.vendido_mes_milesimas),
        ultimaCompra: typeof o.ultima_compra === 'string' ? o.ultima_compra : null,
      }
    },
  }
}
