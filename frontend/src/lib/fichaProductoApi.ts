// Datos de la ficha y de la lista de Productos que se suman al ABM (ADR 0086): «Para revisar», stock inicial del alta,
// «Avisar con» (stock mínimo) y lo vendido en el mes. Cantidades en milésimas enteras; sin reintentos.
import { type Api } from './api'
import { mapearEscalon, type Escalon } from './ofertasApi'
import { validadores } from './respuesta'

const { invalido, entero } = validadores()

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

/** Un cambio de precio de venta, sin costos (lo que ve el Cajero, RN-24). */
export interface PrecioCambiado {
  fecha: string
  precioCentavos: number
  precioAnteriorCentavos: number | null
  usuario: string | null
}

/** Lo vendido, la última compra y la oferta vigente, sin costos. */
export interface VentasYOferta extends ResumenVentas {
  oferta: { id: number; titulo: string; precioCentavos: number | null; hasta: string; escalones?: Escalon[] } | null
}

export interface ClienteFichaProducto {
  paraRevisar(): Promise<ParaRevisar[]>
  fijarStockInicial(id: number, cantidadMilesimas: number): Promise<void>
  /** null = sin aviso. */
  fijarStockMinimo(id: number, unidades: number | null): Promise<void>
  /** Para cualquier rol; del más nuevo al más viejo. */
  historialPrecios(id: number): Promise<PrecioCambiado[]>
  ventasYOferta(id: number): Promise<VentasYOferta>
  /** Marcas de los productos activos, en orden alfabético. */
  marcas(): Promise<string[]>
}

const FILTROS: readonly string[] = ['por_vencer', 'sin_costo', 'precio_viejo', 'sin_foto']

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
    async historialPrecios(id) {
      const r = await api.pedir<unknown>('GET', `/api/productos/${id}/historial-precios`)
      if (!Array.isArray(r)) throw invalido()
      return r.map((v) => {
        const o = v as Record<string, unknown>
        if (typeof o.fecha !== 'string') throw invalido()
        return {
          fecha: o.fecha,
          precioCentavos: entero(o.precio_centavos),
          precioAnteriorCentavos: o.precio_anterior_centavos == null ? null : entero(o.precio_anterior_centavos),
          usuario: typeof o.usuario === 'string' && o.usuario !== '' ? o.usuario : null,
        }
      })
    },
    async ventasYOferta(id) {
      const r = await api.pedir<unknown>('GET', `/api/productos/${id}/ventas-resumen`)
      if (typeof r !== 'object' || r === null) throw invalido()
      const o = r as Record<string, unknown>
      const f = o.oferta_vigente as Record<string, unknown> | null | undefined
      return {
        vendidoMesMilesimas: entero(o.vendido_mes_milesimas),
        ultimaCompra: typeof o.ultima_compra === 'string' ? o.ultima_compra : null,
        oferta:
          f == null
            ? null
            : {
                id: entero(f.id),
                titulo: String(f.titulo),
                precioCentavos: f.precio_centavos == null ? null : entero(f.precio_centavos),
                hasta: String(f.hasta),
                ...(Array.isArray(f.escalones) && f.escalones.length > 0 ? { escalones: f.escalones.map(mapearEscalon) } : {}),
              },
      }
    },
    async marcas() {
      const r = await api.pedir<unknown>('GET', '/api/productos/marcas')
      const m = typeof r === 'object' && r !== null ? (r as Record<string, unknown>).marcas : null
      if (!Array.isArray(m) || m.some((x) => typeof x !== 'string')) throw invalido()
      return m as string[]
    },
  }
}
