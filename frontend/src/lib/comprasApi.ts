// Cliente HTTP de compras (RF-65). Importes enteros en centavos (RNF-12). Sin
// reintentos en el POST: lo repite la persona con la misma clave_solicitud.
// Plan T-PC1-21, tanda C.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export interface ItemCompra {
  productoId: number
  descripcion: string
  cantidadMilesimas: number
  unidadesPorPack: number
  costoUnitarioCentavos: number
}

export interface Compra {
  id: number
  proveedorId: number
  fecha: string
  numeroComprobante: string | null
  totalCentavos: number
  items: ItemCompra[]
}

export interface FiltroCompras {
  desde?: string
  hasta?: string
  proveedorId?: number | null
}

export interface ClienteCompras {
  listar(f?: FiltroCompras): Promise<Compra[]>
  ver(id: number): Promise<Compra>
  registrar(pedido: Record<string, unknown>): Promise<Compra>
}

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function obj(v: unknown): Record<string, unknown> {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) throw invalido()
  return v as Record<string, unknown>
}

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) throw invalido()
  return v
}

function texto(v: unknown): string {
  if (typeof v !== 'string') throw invalido()
  return v
}

function mapearItem(v: unknown): ItemCompra {
  const o = obj(v)
  return {
    productoId: entero(o.producto_id),
    descripcion: texto(o.descripcion),
    cantidadMilesimas: entero(o.cantidad_milesimas),
    unidadesPorPack: entero(o.unidades_por_pack),
    costoUnitarioCentavos: entero(o.costo_unitario_centavos),
  }
}

function mapear(v: unknown): Compra {
  const o = obj(v)
  const items = o.items ?? []
  if (!Array.isArray(items)) throw invalido()
  return {
    id: entero(o.id),
    proveedorId: entero(o.proveedor_id),
    fecha: texto(o.fecha),
    numeroComprobante: o.numero_comprobante === null ? null : texto(o.numero_comprobante),
    totalCentavos: entero(o.total_centavos),
    items: items.map(mapearItem),
  }
}

export function crearClienteCompras(api: Api): ClienteCompras {
  return {
    async listar(f) {
      const p = new URLSearchParams()
      if (f?.desde) p.set('desde', f.desde)
      if (f?.hasta) p.set('hasta', f.hasta)
      if (f?.proveedorId != null) p.set('proveedor_id', String(f.proveedorId))
      const qs = p.toString()
      const r = await api.pedir<unknown>('GET', qs === '' ? '/api/compras' : `/api/compras?${qs}`)
      if (!Array.isArray(r)) throw invalido()
      return r.map(mapear)
    },
    async ver(id) {
      return mapear(await api.pedir<unknown>('GET', `/api/compras/${id}`))
    },
    async registrar(pedido) {
      return mapear(await api.pedir<unknown>('POST', '/api/compras', pedido))
    },
  }
}
