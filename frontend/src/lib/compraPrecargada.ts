// Compras que nacen con los datos ya puestos (propuesta 0067): «Llegó» en un pedido enviado, «Corregir» una compra y
// «Cargar compra» desde la ficha del proveedor. Los costos son finales, en centavos; la persona los revisa antes de guardar.
import { borradorVacio, type Borrador, type LineaBorrador } from './compra'
import type { Compra } from './comprasApi'
import { impuestosDesdePreferencia } from './impuestosBoleta'
import { centavosAEntrada } from './dinero'
import type { ClienteProductos, Producto } from './productosApi'
import type { FichaProveedor } from './proveedores'
import type { Pedido } from './reposicionApi'

export interface CompraPrecargada {
  borrador: Borrador
  /** Qué conviene revisar; null = nada. */
  aviso: string | null
}

interface Renglon {
  productoId: number
  cantidadMilesimas: number
  unidadesPorPack: number
  /** null = el costo que tiene hoy el producto. */
  costoUnitarioCentavos: number | null
}

/** Un renglón como línea del borrador; por pack solo si la cantidad es de packs enteros. */
export function lineaPrecargada(r: Renglon, p: Pick<Producto, 'nombre' | 'tipo' | 'costoCentavos'>): LineaBorrador {
  const costo = r.costoUnitarioCentavos ?? p.costoCentavos
  const base = { productoId: r.productoId, descripcion: p.nombre, cantidadMilesimas: r.cantidadMilesimas, costoUnitarioCentavos: costo }
  if (p.tipo === 'NORMAL' && r.unidadesPorPack > 1 && r.cantidadMilesimas % (r.unidadesPorPack * 1000) === 0) {
    const costoPack = costo * r.unidadesPorPack
    return {
      ...base,
      modo: 'PACK',
      unidadesPorPack: r.unidadesPorPack,
      packs: r.cantidadMilesimas / (r.unidadesPorPack * 1000),
      costoPackCentavos: costoPack,
      precioProveedorCentavos: costoPack,
    }
  }
  return {
    ...base,
    ...(p.tipo === 'PESABLE' ? { pesable: true as const } : {}),
    modo: 'UNIDAD',
    unidadesPorPack: 1,
    packs: null,
    costoPackCentavos: null,
    precioProveedorCentavos: costo,
  }
}

async function lineas(renglones: readonly Renglon[], productosApi: Pick<ClienteProductos, 'ver'>): Promise<{ lineas: LineaBorrador[]; salteados: number }> {
  const productos = await Promise.all(renglones.map((r) => productosApi.ver(r.productoId)))
  const r = renglones.flatMap((x, i) => {
    const p = productos[i]!
    return p.activo && p.tipo !== 'PRECIO_LIBRE' ? [lineaPrecargada(x, p)] : []
  })
  return { lineas: r, salteados: renglones.length - r.length }
}

function conSalteados(texto: string, n: number): string {
  if (n === 0) return texto
  return `${texto} ${n === 1 ? 'Quedó afuera 1 producto dado de baja.' : `Quedaron afuera ${n} productos dados de baja.`}`
}

export async function compraDesdePedido(p: Pedido, productosApi: Pick<ClienteProductos, 'ver'>, hoy: string): Promise<CompraPrecargada> {
  const r = await lineas(p.items.map((i) => ({ ...i, costoUnitarioCentavos: null })), productosApi)
  return {
    borrador: { ...borradorVacio(crypto.randomUUID(), hoy), proveedorId: p.proveedorId, pedidoId: p.id, lineas: r.lineas },
    aviso: conSalteados('Es lo que pediste, con el último costo de cada producto. Comparalo con la boleta y corregí lo que cambió.', r.salteados),
  }
}

export async function compraParaCorregir(c: Compra, productosApi: Pick<ClienteProductos, 'ver'>, hoy: string): Promise<CompraPrecargada> {
  const r = await lineas(c.items, productosApi)
  const vence = c.pago?.estado === 'PENDIENTE' ? c.pago.vence : null
  return {
    borrador: {
      ...borradorVacio(crypto.randomUUID(), hoy),
      proveedorId: c.proveedorId,
      fecha: c.fecha,
      numero: c.numeroComprobante ?? '',
      pedidoId: c.pedidoId,
      lineas: r.lineas,
      descuento: c.descuentoCentavos === undefined ? '' : centavosAEntrada(c.descuentoCentavos),
      ...(vence !== null ? { pago: { estado: 'PENDIENTE' as const, vence } } : {}),
    },
    aviso: conSalteados('La compra anterior quedó anulada. Corregí lo que estaba mal y guardá esta.', r.salteados),
  }
}

export function compraDeProveedor(p: FichaProveedor, sumaImpuestos: boolean, hoy: string): CompraPrecargada {
  const b = borradorVacio(crypto.randomUUID(), hoy)
  return { borrador: { ...b, proveedorId: p.id, ...(sumaImpuestos ? { impuestos: impuestosDesdePreferencia(p) } : {}) }, aviso: null }
}
