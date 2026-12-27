// Ventana de devolución como el lienzo (T-DIS-04 carril D; RF-33, RF-38, RN-08, HU-17). Puro, sin DOM.
// Cantidades en milésimas e importes en centavos enteros (BigInt para el producto, como shared/dinero).
// − / + por línea con tope «disponible» (comprado − ya devuelto); los pesables, parciales con un campo de kilos
// (decisión 10, RF-33) que viaja en gramos (milésimas enteras) con el mismo tope.
// La vista previa usa la misma cuenta que el dominio (pos/dominio/devolucion.go): por ítem,
// MultiplicarDividir(valor, devuelto+cant, comprado) − MultiplicarDividir(valor, devuelto, comprado),
// redondeando mitad lejos de cero. El backend recalcula y manda igual.
import { formatearCantidadEntera, formatearKg, formatearPantalla, parsearCantidadMilesimas } from './dinero'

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

/** + : una unidad más (sin pasar lo disponible). Los pesables usan el campo de kilos. */
export function sumarUno(it: ItemDevolucion, actual: number): number {
  if (it.disponibleMilesimas <= 0) return 0
  return Math.min(actual + UNA, it.disponibleMilesimas)
}

/** − : una unidad menos (sin bajar de 0). */
export function restarUno(_it: ItemDevolucion, actual: number): number {
  return Math.max(actual - UNA, 0)
}

/**
 * + / - y ↑/↓ en la ventana de devolución (propuesta 0161-35): solo sobre los renglones con botones «Menos» y «Más»
 * (los que se pasan acá). Devuelve el renglón elegido y, con + o -, su cantidad nueva; null si no hay ninguno.
 */
export function pasoPorTecla(
  items: readonly ItemDevolucion[],
  cant: Cantidades,
  elegido: number | null,
  paso: 'sumar' | 'restar' | 'subir' | 'bajar',
): { elegido: number; cantidad?: number } | null {
  const con = items.filter((it) => !esPesable(it) && it.disponibleMilesimas > 0)
  if (con.length === 0) return null
  const i = Math.max(0, con.findIndex((it) => it.itemId === elegido))
  if (paso === 'subir' || paso === 'bajar') {
    const j = elegido === null ? i : Math.min(con.length - 1, Math.max(0, i + (paso === 'bajar' ? 1 : -1)))
    return { elegido: con[j].itemId }
  }
  const it = con[i]
  const actual = cant[it.itemId] ?? 0
  return { elegido: it.itemId, cantidad: paso === 'sumar' ? sumarUno(it, actual) : restarUno(it, actual) }
}

export const TXT_KILOS_INVALIDOS = 'Escribí los kilos así: 0,250.'

/** Campo de kilos de un pesable: «1,5» → 1500 g; vacío o 0 → nada; más que lo disponible, error. */
export function leerKilos(texto: string, disponibleMilesimas: number): { milesimas: number } | { mensaje: string } {
  const mil = parsearCantidadMilesimas(texto, true)
  if (mil === null) return { mensaje: TXT_KILOS_INVALIDOS }
  if (mil > disponibleMilesimas) return { mensaje: `Podés devolver hasta ${formatearKg(Math.max(0, disponibleMilesimas))}.` }
  return { milesimas: mil }
}

/** Texto del campo de kilos: 250 → «0,250»; 0 → vacío. */
export function kilosAEntrada(milesimas: number): string {
  return milesimas > 0 ? formatearKg(milesimas).replace(' kg', '') : ''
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
