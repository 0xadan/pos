// Ventana de devolución como el lienzo (T-DIS-04 carril D; RF-33, RF-38, RN-08, HU-17). Puro, sin DOM.
// Cantidades en milésimas e importes en centavos enteros (BigInt para el producto, como shared/dinero).
// − / + por línea con tope «disponible» (comprado − ya devuelto); los pesables van todo o nada (decisión 9).
// La vista previa usa la misma cuenta que el dominio (pos/dominio/devolucion.go): por ítem,
// MultiplicarDividir(valor, devuelto+cant, comprado) − MultiplicarDividir(valor, devuelto, comprado),
// redondeando mitad lejos de cero. El backend recalcula y manda igual.
import { formatearCantidadEntera, formatearKg, formatearPantalla } from './dinero'

export interface ItemDevolucion {
  itemId: number
  tipo: string
  descripcion: string
  cantidadMilesimas: number
  devueltoMilesimas: number
  disponibleMilesimas: number
  valorTotalCentavos: number
}

/** Cantidad a devolver por itemId, en milésimas. */
export type Cantidades = Record<number, number>

const UNA = 1000

export function esPesable(it: Pick<ItemDevolucion, 'tipo'>): boolean {
  return it.tipo === 'PESABLE'
}

function multiplicarDividir(valor: number, num: number, den: number): number {
  if (den <= 0) return 0
  const n = BigInt(valor) * BigInt(num)
  const d = BigInt(den)
  let q = n / d
  let r = n % d
  if (r < 0n) r = -r
  if (2n * r >= d) q += n < 0n ? -1n : 1n
  return Number(q)
}

/** + : una unidad más (sin pasar lo disponible); en un pesable, todo lo disponible. */
export function sumarUno(it: ItemDevolucion, actual: number): number {
  if (it.disponibleMilesimas <= 0) return 0
  if (esPesable(it)) return it.disponibleMilesimas
  return Math.min(actual + UNA, it.disponibleMilesimas)
}

/** − : una unidad menos (sin bajar de 0); en un pesable, nada. */
export function restarUno(it: ItemDevolucion, actual: number): number {
  if (esPesable(it)) return 0
  return Math.max(actual - UNA, 0)
}

/** Importe que vuelve por `cant` milésimas del ítem (0 si no vuelve nada). */
export function montoItem(it: ItemDevolucion, cant: number): number {
  if (cant <= 0 || it.cantidadMilesimas <= 0) return 0
  const nuevo = multiplicarDividir(it.valorTotalCentavos, it.devueltoMilesimas + cant, it.cantidadMilesimas)
  const previo = multiplicarDividir(it.valorTotalCentavos, it.devueltoMilesimas, it.cantidadMilesimas)
  return nuevo - previo
}

/** Vista previa del total a devolver. */
export function montoDevolucion(items: readonly ItemDevolucion[], cant: Cantidades): number {
  return items.reduce((s, it) => s + montoItem(it, cant[it.itemId] ?? 0), 0)
}

/** Todo lo disponible de cada línea («Anular venta»). */
export function todoAlMaximo(items: readonly ItemDevolucion[]): Cantidades {
  const r: Cantidades = {}
  for (const it of items) r[it.itemId] = Math.max(0, it.disponibleMilesimas)
  return r
}

/** Nada elegido. */
export function nada(items: readonly ItemDevolucion[]): Cantidades {
  const r: Cantidades = {}
  for (const it of items) r[it.itemId] = 0
  return r
}

/** Vuelve todo lo que queda: el pedido va como devolución total (el backend lo exige así). */
export function esDevolucionTotal(items: readonly ItemDevolucion[], cant: Cantidades): boolean {
  const conDisponible = items.filter((it) => it.disponibleMilesimas > 0)
  return conDisponible.length > 0 && conDisponible.every((it) => (cant[it.itemId] ?? 0) >= it.disponibleMilesimas)
}

/** Ítems con cantidad > 0, para el pedido parcial. */
export function itemsPedido(items: readonly ItemDevolucion[], cant: Cantidades): Array<{ itemId: number; cantidadMilesimas: number }> {
  return items
    .filter((it) => (cant[it.itemId] ?? 0) > 0)
    .map((it) => ({ itemId: it.itemId, cantidadMilesimas: cant[it.itemId] }))
}

/** Cantidad en pantalla: «2» o «1,250 kg». */
export function textoCantidad(it: Pick<ItemDevolucion, 'tipo'>, milesimas: number): string {
  return esPesable(it) ? formatearKg(milesimas) : formatearCantidadEntera(milesimas)
}

/** Renglón chico: «Compró 1 · $4.500»; con devoluciones previas, «Compró 2 · quedan 1 · $9.000». */
export function textoCompro(it: ItemDevolucion): string {
  const compro = `Compró ${textoCantidad(it, it.cantidadMilesimas)}`
  const quedan = it.devueltoMilesimas > 0 ? ` · quedan ${textoCantidad(it, it.disponibleMilesimas)}` : ''
  return `${compro}${quedan} · ${formatearPantalla(it.valorTotalCentavos)}`
}
