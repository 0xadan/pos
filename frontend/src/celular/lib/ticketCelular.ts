// Lo que las pantallas de Vender necesitan del ticket: lo cumplen la venta con conexión (venta.svelte) y la que se hace sin
// sistema (sinSistema.svelte).
import { formatearKg } from '../../lib/dinero'
import { renglonMonto, sinAjustesDeMonto } from '../../lib/lineaTicket'
import type { DescuentoMonto, ItemTicket, OrigenCodigo } from '../../lib/ticket'
import type { Lectura } from '../stores/venta.svelte'
import { plata } from './fichaCelular'
import type { FilaSumar } from './ventaSinSistema'

export interface TicketCelular {
  readonly ticket: { items: ItemTicket[]; totalFinalCentavos: number; descuentoMonto?: DescuentoMonto | null } | null
  readonly ocupado: boolean
  readonly error: string | null
  leer(codigos: string[], origen: OrigenCodigo): Promise<Lectura>
  buscar(texto: string): Promise<{ resultados: FilaSumar[] }>
  /** false: no se pudo; el motivo está en `error`. */
  agregar(productoId: number): Promise<boolean>
  pesar(productoId: number, gramos: number): Promise<boolean>
  /** «$4.000 de jamón». Sin esto, un pesable se carga solo por peso. */
  pesarPorImporte?(productoId: number, importeCentavos: number): Promise<boolean>
  /** Los gramos y el importe del renglón que saldría. Sin esto, la cuenta es con el precio por kilo. */
  vistaPesable?(productoId: number, cuanto: { gramos: number } | { importeCentavos: number }): { gramos: number; importeCentavos: number } | null
  libre(codigo: string, importeCentavos: number): Promise<boolean>
  sumar(id: number): Promise<boolean>
  restar(id: number): Promise<boolean>
  quitar(id: number): Promise<boolean>
}

/** T-NUE-160: el descuento por monto, en un renglón y último. Sin él, los renglones quedan como llegan. */
export function renglonesCelular(t: { items: ItemTicket[]; descuentoMonto?: DescuentoMonto | null }): ItemTicket[] {
  return t.descuentoMonto ? [...sinAjustesDeMonto(t.items), renglonMonto(t.items, t.descuentoMonto, plata)] : t.items
}

export function detalleDe(i: ItemTicket): string {
  if (i.detalle !== undefined) return i.detalle
  if (i.tipo === 'PESABLE') return `${formatearKg(i.cantidadMilesimas)} · ${plata(i.precioUnitarioCentavos)} el kilo`
  const u = i.cantidadMilesimas / 1000
  return u > 1 ? `${u} u · ${plata(i.precioUnitarioCentavos)} c/u` : `${u} u`
}

export const cuantosProductos = (n: number): string => (n === 1 ? '1 producto' : `${n} productos`)
