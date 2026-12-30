// Los pedidos en borrador del celular (RF-90, RF-99; lámina 04f §7). Mandarlos al proveedor es del Dueño, en la PC.
import { ErrorApi } from '../../lib/api'
import { formatearKg } from '../../lib/dinero'
import type { ApiCelular } from './apiCelular'
import { crearSolicitud } from './solicitud'

export interface Proveedor {
  id: number
  nombre: string
}

export interface Resumen {
  id: number
  proveedorId: number
  proveedor: string
  armadoPor: string
  cantidad: number
  total: number | null
}

export interface Renglon {
  productoId: number
  nombre: string
  pesable: boolean
  /** Milésimas: unidades, o kilos si es por peso. */
  cantidad: number
  pack: number
  piezas: number | null
  /** El último costo; null si no tiene o todavía no se guardó. */
  costo: number | null
}

export interface Pedido {
  id: number
  proveedorId: number
  proveedor: string
  armadoPor: string
  total: number | null
  renglones: Renglon[]
}

interface Crudo {
  id: number
  proveedor_id: number
  proveedor_nombre: string
  armado_por: string
  total_costo_estimado_centavos: number | null
  items: Array<{
    producto_id: number
    descripcion: string
    tipo: string
    cantidad_milesimas: number
    unidades_por_pack: number
    piezas: number | null
    ultimo_costo_centavos: number | null
  }>
}

const leer = (p: Crudo): Pedido => ({
  id: p.id,
  proveedorId: p.proveedor_id,
  proveedor: p.proveedor_nombre,
  armadoPor: p.armado_por,
  total: p.total_costo_estimado_centavos,
  renglones: p.items.map((i) => ({
    productoId: i.producto_id,
    nombre: i.descripcion,
    pesable: i.tipo === 'PESABLE',
    cantidad: i.cantidad_milesimas,
    pack: i.unidades_por_pack,
    piezas: i.piezas,
    costo: i.ultimo_costo_centavos,
  })),
})

export const nuevoRenglon = (productoId: number, nombre: string, pesable: boolean): Renglon => ({
  productoId,
  nombre,
  pesable,
  cantidad: 1000,
  pack: 1,
  piezas: null,
  costo: null,
})

/** «−» y «+»: de a un pack, o de a un kilo. En cero el renglón se va. Las piezas ya no valen si cambian los kilos. */
export function cambiarCantidad(renglones: readonly Renglon[], productoId: number, sentido: 1 | -1): Renglon[] {
  return renglones
    .map((r) => (r.productoId === productoId ? { ...r, cantidad: r.cantidad + sentido * 1000 * (r.pesable ? 1 : r.pack), piezas: null } : r))
    .filter((r) => r.cantidad > 0)
}

export function textoCantidad(r: Renglon): string {
  if (!r.pesable) return String(r.cantidad / 1000)
  if (r.piezas !== null) return r.piezas === 1 ? '1 pieza' : `${r.piezas} piezas`
  // «10 kg», no «10,000 kg».
  return formatearKg(r.cantidad).replace(/,?0+(?= kg)/, '')
}

export const textoProductos = (n: number): string => (n === 1 ? '1 producto' : `${n} productos`)

export function sinCosto(renglones: readonly Renglon[]): string | null {
  const n = renglones.filter((r) => r.costo === null || r.costo <= 0).length
  return n === 0 ? null : `${textoProductos(n)} sin costo: no entra en la cuenta`
}

export function crearClientePedidos(api: Pick<ApiCelular, 'pedir'>, nuevaClave: () => string) {
  const delAlta = crearSolicitud(nuevaClave)
  return {
    async proveedores(): Promise<Proveedor[]> {
      return (await api.pedir<{ proveedores: Proveedor[] }>('GET', '/api/celular/proveedores')).proveedores
    },
    async listar(): Promise<Resumen[]> {
      const r = await api.pedir<{ pedidos: Array<Omit<Crudo, 'items'> & { cantidad_items: number }> }>('GET', '/api/celular/pedidos')
      return r.pedidos.map((p) => ({
        id: p.id,
        proveedorId: p.proveedor_id,
        proveedor: p.proveedor_nombre,
        armadoPor: p.armado_por,
        cantidad: p.cantidad_items,
        total: p.total_costo_estimado_centavos,
      }))
    },
    async ver(id: number): Promise<Pedido> {
      return leer((await api.pedir<{ pedido: Crudo }>('GET', `/api/celular/pedidos/${id}`)).pedido)
    },
    /** Sin `id`, crea: la clave es la misma mientras no se sepa si entró. */
    async guardar(proveedorId: number, renglones: readonly Renglon[], id: number | null): Promise<void> {
      const datos = {
        proveedor_id: proveedorId,
        items: renglones.map((r) => ({
          producto_id: r.productoId,
          cantidad_milesimas: r.cantidad,
          unidades_por_pack: r.pack,
          ...(r.piezas === null ? {} : { piezas: r.piezas }),
        })),
      }
      if (id !== null) {
        await api.pedir('PUT', `/api/celular/pedidos/${id}`, datos)
        return
      }
      await api.pedir('POST', '/api/celular/pedidos', { ...datos, clave_solicitud: delAlta.clave(datos) })
      delAlta.cerrar()
    },
    async descartar(id: number): Promise<void> {
      try {
        await api.pedir('POST', `/api/celular/pedidos/${id}/descartar`)
      } catch (e) {
        if (!(e instanceof ErrorApi) || e.estado !== 404) throw e
      }
    },
  }
}

export type ClientePedidos = ReturnType<typeof crearClientePedidos>
