// «Deshacer» del último renglón quitado (N5, C-Quitar-renglon): se ofrece hasta que se agregue el próximo producto.
// Puro, sin DOM: recuerda cómo quedó el ticket al quitar y dice si la oferta sigue en pie.
import { formatearCantidadEntera, formatearPantalla } from './dinero'
import type { ItemTicket, VentaTicket } from './ticket'

export interface RenglonQuitado {
  ventaId: number
  itemId: number
  texto: string
  /** Cantidades por renglón al quitar: si aparece uno nuevo o crece alguno, se agregó un producto. */
  cantidades: ReadonlyMap<number, number>
}

export function recordarQuitado(ventaId: number, item: ItemTicket, despues: VentaTicket | null): RenglonQuitado {
  const cantidad = item.tipo === 'PESABLE' ? '' : formatearCantidadEntera(item.cantidadMilesimas)
  const nombre = cantidad === '' || cantidad === '1' ? item.descripcion : `${cantidad} × ${item.descripcion}`
  return {
    ventaId,
    itemId: item.id,
    texto: `Quitaste ${nombre} (${formatearPantalla(item.importeCentavos)}).`,
    cantidades: new Map((despues?.items ?? []).map((i) => [i.id, i.cantidadMilesimas])),
  }
}

/** La venta se fue (cobrada, en espera o cancelada) o se le agregó algo: ya no se ofrece. */
export function sigueEnPie(q: RenglonQuitado, venta: VentaTicket | null): boolean {
  if (venta === null) return q.cantidades.size === 0
  if (venta.id !== q.ventaId) return false
  return venta.items.every((i) => i.tipo === 'AJUSTE' || i.cantidadMilesimas <= (q.cantidades.get(i.id) ?? 0))
}
