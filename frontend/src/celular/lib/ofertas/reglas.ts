// La oferta como la ve el ticket, y lo que se pregunta sobre ella. Espejo de backend/internal/pos/dominio/ofertas*.go.
import { multiplicarDividirHaciaCero } from '../../../lib/dinero'
import { rigeEn, type OfertaCopia } from '../copia'
import type { Linea } from './tipos'

export interface OfertaTicket extends OfertaCopia {
  /** Dentro de su vigencia y en uno de sus días. Una que solo está porque ya hay renglones suyos va en falso. */
  vigente: boolean
  desde: number
}

export interface Ajuste {
  linea: number
  /** Negativo. */
  monto: number
}

/** Dentro de su vigencia y en uno de sus días de Buenos Aires (la copia solo trae ofertas activas). */
export const aTicket = (o: OfertaCopia, ahora: Date): OfertaTicket => ({ ...o, vigente: rigeEn(o, ahora), desde: Date.parse(o.vigencia_desde) })

/**
 * Las ofertas que cuentan para el ticket, como Aplicables en la PC: las vigentes, de la última cargada a la primera, y
 * las que ya están puestas en algún renglón aunque hayan terminado.
 */
export function ofertasDelTicket(lineas: readonly Linea[], ofertas: readonly OfertaCopia[], ahora: Date): OfertaTicket[] {
  const todas = ofertas.map((o) => aTicket(o, ahora)).sort((a, b) => b.id - a.id)
  const out = todas.filter((o) => o.vigente)
  for (const l of lineas) {
    if (l.oferta_id === null || l.cantidad_milesimas <= 0 || out.some((o) => o.id === l.oferta_id)) continue
    const puesta = todas.find((o) => o.id === l.oferta_id)
    if (puesta) out.push(puesta)
  }
  return out
}

/** Orden «la más reciente primero»: por desde y, si empezaron juntas, por id. */
export const porRecientes = (a: OfertaTicket, b: OfertaTicket): number => b.desde - a.desde || b.id - a.id

export const masReciente = (a: OfertaTicket, b: OfertaTicket): boolean => porRecientes(a, b) < 0

export const nombra = (o: OfertaTicket, productoId: number): boolean => o.items.some((i) => i.producto_id === productoId)

export const ofertasCon = (ofertas: readonly OfertaTicket[], productoId: number): number => ofertas.filter((o) => nombra(o, productoId)).length

export const comparten = (a: OfertaTicket, b: OfertaTicket): boolean => a.items.some((i) => nombra(b, i.producto_id))

export const incluye = (o: OfertaTicket, productoId: number): boolean => o.tipo !== 'CRUZADA' && nombra(o, productoId)

/** Por cantidad de un grupo de precio: sus productos se suman entre sí. */
export const mezcla = (o: OfertaTicket): boolean => o.mezcla === true && o.tipo === 'CANTIDAD'

/** Los renglones que hacen un juego: todos o, en una de grupo, uno que vale por cualquiera. */
export const delJuego = (o: OfertaTicket): OfertaTicket['items'] => (mezcla(o) && o.items.length > 1 ? o.items.slice(0, 1) : o.items)

export const sirve = (o: OfertaTicket, pedido: number, productoId: number): boolean => pedido === productoId || (mezcla(o) && nombra(o, productoId))

/** Cuánto pide un juego de ese renglón de la oferta. */
export const porJuego = (o: OfertaTicket, it: OfertaTicket['items'][number]): number =>
  o.tipo === 'CANTIDAD' ? o.cantidad_minima * 1000 : it.cantidad_milesimas

/** Un renglón de producto vigente en el ticket. */
export const deProducto = (l: Linea): boolean =>
  (l.tipo === 'PRODUCTO' || l.tipo === 'PESABLE') && l.cantidad_milesimas > 0 && l.producto_id !== null

/** División entera hacia cero, exacta entre enteros seguros no negativos. */
export const cociente = (a: number, b: number): number => (a - (a % b)) / b

/** Como la multiplicación de la PC: si no entra exacto, se corta en vez de redondear. */
export function por(a: number, b: number): number {
  const r = a * b
  if (!Number.isSafeInteger(r)) throw new RangeError(`el producto no entra en un entero seguro: ${a} × ${b}`)
  return r
}

/** Lo acumulado de una venta cruzada: porcentaje sobre el importe, o el monto en proporción a la cantidad; truncado. */
export const descuentoCruzada = (o: OfertaTicket, importe: number, cantidad: number, porVez: number): number =>
  o.descuento_pb > 0
    ? multiplicarDividirHaciaCero(importe, o.descuento_pb, 10_000)
    : multiplicarDividirHaciaCero(o.descuento_centavos, cantidad, porVez)
