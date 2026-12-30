// Los pedidos del celular (RF-78, RF-90, RF-99; láminas 04b, 04f §7 y 04n). Mandarlos es del Dueño.
import { ErrorApi } from '../../lib/api'
import { formatearKg, parsearPuntosBasicos } from '../../lib/dinero'
import type { MotivoPedido } from '../../lib/reposicionApi'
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
  /** De la lista sugerida (RF-78). Sin motivo queda el que tenía. */
  motivo?: MotivoPedido | null
  sugerida?: number | null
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

export interface Comprador {
  id: number
  nombre: string
  dueno: boolean
}

export interface DatosEncargo {
  compradorId: number
  tope: number
  efectivo: number
  /** Puntos básicos. */
  consultarDesde: number
  conCostos: boolean
}
/** Lo que aparece puesto al abrir «Mandar la compra»; null: sin elegir o vacío. */
export type EncargoInicial = Omit<DatosEncargo, 'compradorId' | 'tope' | 'efectivo'> & Record<'compradorId' | 'tope' | 'efectivo', number | null>

interface OpcionesCrudas {
  compradores: Array<{ id: number; nombre: string; rol: string }>
  ultimo: { comprador_id: number; tope_centavos: number; efectivo_centavos: number; consultar_desde_pb: number; incluye_costos: boolean } | null
  consultar_desde_pb: number
}

/** El «consultar desde» en puntos básicos, de 1 % a 100 %, como lo pide la PC; null si no. */
export function consultarDesdePb(texto: string): number | null {
  const pb = parsearPuntosBasicos(texto)
  return pb !== null && pb >= 100 && pb <= 10_000 ? pb : null
}

/** Con «Voy yo» se habla de uno mismo, con las palabras de la PC. */
export const rotulosMandar = (voyYo: boolean) =>
  voyYo
    ? { tope: 'No gastar más de', efectivo: 'Efectivo que llevás', aclaraEfectivo: 'El retiro de la caja se anota en la PC.', consultar: 'Avisarte si algo sube', costos: 'Ver el último costo', notaCostos: 'En el celular, al lado de cada producto.' }
    : { tope: 'Que no gaste más de', efectivo: 'Efectivo que le das', aclaraEfectivo: 'Para decirle cuánto vuelto devolver. El retiro de la caja se anota en la PC.', consultar: 'Que te consulte si algo sube', costos: 'Que vea el último costo', notaCostos: 'Nunca ve precios de venta ni ganancias.' }

export function crearClientePedidos(api: Pick<ApiCelular, 'pedir'>, nuevaClave: () => string) {
  const delAlta = crearSolicitud(nuevaClave)
  const delEncargo = crearSolicitud(nuevaClave)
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
    /** Devuelve el id. Sin `id`, crea: la clave es la misma mientras no se sepa si entró. */
    async guardar(proveedorId: number, renglones: readonly Renglon[], id: number | null): Promise<number> {
      const datos = {
        proveedor_id: proveedorId,
        items: renglones.map((r) => ({
          producto_id: r.productoId,
          cantidad_milesimas: r.cantidad,
          unidades_por_pack: r.pack,
          ...(r.piezas === null ? {} : { piezas: r.piezas }),
          ...(r.motivo ? { motivo: r.motivo } : {}),
          ...(r.sugerida == null ? {} : { cantidad_sugerida_milesimas: r.sugerida }),
        })),
      }
      if (id !== null) {
        await api.pedir('PUT', `/api/celular/pedidos/${id}`, datos)
        return id
      }
      const { pedido } = await api.pedir<{ pedido: Crudo }>('POST', '/api/celular/pedidos', { ...datos, clave_solicitud: delAlta.clave(datos) })
      delAlta.cerrar()
      return pedido.id
    },
    /** Quiénes pueden comprar y lo elegido la última vez (RF-78). */
    async opciones(): Promise<{ compradores: Comprador[]; elegido: EncargoInicial }> {
      const r = await api.pedir<OpcionesCrudas>('GET', '/api/pedidos/encargo/opciones')
      const compradores = r.compradores.map((c) => ({ id: c.id, nombre: c.nombre, dueno: c.rol === 'DUENO' }))
      const u = r.ultimo
      const sigue = u !== null && compradores.some((c) => c.id === u.comprador_id)
      return {
        compradores,
        elegido: {
          compradorId: sigue ? u.comprador_id : compradores.length === 1 ? compradores[0].id : null,
          tope: u?.tope_centavos ?? null,
          efectivo: u?.efectivo_centavos ?? null,
          consultarDesde: u?.consultar_desde_pb ?? r.consultar_desde_pb,
          conCostos: u?.incluye_costos ?? true,
        },
      }
    },
    /** Al celular de quien compra. Con los mismos datos repite la clave: no se manda dos veces. */
    async encargar(id: number, d: DatosEncargo): Promise<void> {
      const datos = { comprador_id: d.compradorId, tope_centavos: d.tope, efectivo_centavos: d.efectivo, consultar_desde_pb: d.consultarDesde, incluye_costos: d.conCostos }
      await api.pedir('POST', `/api/pedidos/${id}/encargar`, { ...datos, clave_solicitud: delEncargo.clave({ id, ...datos }) })
      delEncargo.cerrar()
    },
    async tieneTelefono(id: number): Promise<boolean> {
      return (await api.pedir<{ telefono_valido: boolean }>('GET', `/api/pedidos/${id}`)).telefono_valido
    },
    /** Al proveedor (RF-90): queda como enviado, sin costos, y devuelve el enlace de WhatsApp. */
    async enviar(id: number): Promise<string | null> {
      return (await api.pedir<{ url_whatsapp: string | null }>('POST', `/api/pedidos/${id}/enviar`, { incluye_costos: false, medio: 'WHATSAPP' })).url_whatsapp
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
