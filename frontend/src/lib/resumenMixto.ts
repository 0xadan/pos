// T-DIS-05 tanda 6, parte mixto (relevamiento 16.1–16.4). RF-06 RN-04 RN-15 ADR 0028.
// Derivados puros del cobro mixto, sin tocar tramosCobro: el resumen «Ya pagado / Falta» de la columna
// izquierda y qué tramo se ve en el panel (un medio por vez). Todo en centavos enteros.
import type { MedioPago, PagoParcialCobro } from './cobro'

const ETIQUETAS: Record<MedioPago, string> = {
  EFECTIVO: 'Efectivo', TRANSFERENCIA: 'Transferencia', QR: 'QR', TARJETA: 'Tarjeta', FIADO: 'Fiado',
}
export const etiquetaMedio = (m: MedioPago): string => ETIQUETAS[m]

/** Tramo como lo ve el resumen: su monto ya leído (null si está vacío o no se entiende). */
export interface TramoResumen {
  id: number
  medio: MedioPago
  montoCentavos: number | null
}

export interface FilaPagada {
  etiqueta: string
  montoCentavos: number
}
export interface FilaOtroMedio {
  tramoId: number
  etiqueta: string
  montoCentavos: number | null
}
export interface ResumenMixto {
  /** Pagos ya aprobados (parciales): «✓ QR $15.000». */
  pagados: FilaPagada[]
  yaPagadoCentavos: number
  /** Los otros tramos de este cobro (todavía sin cobrar), sin el que se ve en el panel. */
  otros: FilaOtroMedio[]
  /** Lo que cubre el medio que se ve: lo que falta cobrar menos los otros tramos (nunca negativo). */
  faltaCentavos: number
}

/**
 * Resumen de la columna izquierda. null con un solo medio y sin pagos aprobados (no hay nada que resumir).
 * `aCobrarCentavos` ya descuenta los parciales (restanteCobro).
 */
export function resumenMixto(e: {
  parciales: readonly PagoParcialCobro[]
  tramos: readonly TramoResumen[]
  visibleId: number | null
  aCobrarCentavos: number
}): ResumenMixto | null {
  const aprobados = e.parciales.filter((p) => p.pasadoManual !== true)
  if (aprobados.length === 0 && e.tramos.length < 2) return null
  const pagados = aprobados.map((p) => ({ etiqueta: etiquetaMedio(p.medio), montoCentavos: p.montoCentavos }))
  const otros = e.tramos
    .filter((t) => t.id !== e.visibleId)
    .map((t) => ({ tramoId: t.id, etiqueta: etiquetaMedio(t.medio), montoCentavos: t.montoCentavos }))
  let falta = e.aCobrarCentavos
  for (const o of otros) if (o.montoCentavos !== null && o.montoCentavos > 0) falta -= o.montoCentavos
  return {
    pagados,
    yaPagadoCentavos: pagados.reduce((s, p) => s + p.montoCentavos, 0),
    otros,
    faltaCentavos: falta > 0 ? falta : 0,
  }
}

/** Una fila de la tarjeta del total: ✓ ya cobrado, ● el medio que se ve, … el que espera a Mercado Pago. */
export interface ParteTotal {
  etiqueta: string
  montoCentavos: number
  estado: 'ok' | 'ahora' | 'espera'
}
export interface TotalCobro {
  /** Vacío con un solo medio que cubre todo: la tarjeta muestra solo el total del ticket. */
  partes: ParteTotal[]
  /** Pie de la tarjeta (solo con partes): lo que falta, lo que espera a Mercado Pago o «Completo». */
  estado: { tipo: 'falta' | 'espera' | 'completo'; montoCentavos: number } | null
}

/**
 * Tarjeta «Total del ticket» de la franja verde del cobro (lienzo, CobroTotal). Los pagos aprobados van con ✓,
 * el tramo que se ve con ●, un tramo de Mercado Pago que no se ve con … y los demás tramos con ✓ (ya cargados).
 * Un solo tramo de efectivo con menos recibido que el monto también se parte («Efectivo $20.000 · Falta $50»).
 * Todo en centavos enteros; `aCobrarCentavos` ya descuenta los parciales.
 */
export function totalCobro(e: {
  parciales: readonly PagoParcialCobro[]
  tramos: readonly (TramoResumen & { integrado: boolean })[]
  visibleId: number | null
  aCobrarCentavos: number
  /** Efectivo recibido del único tramo de efectivo (null si no hay o está vacío). */
  recibidoEfectivoCentavos: number | null
}): TotalCobro {
  const aprobados = e.parciales.filter((p) => p.pasadoManual !== true)
  const partes: ParteTotal[] = aprobados.map((p) => ({ etiqueta: etiquetaMedio(p.medio), montoCentavos: p.montoCentavos, estado: 'ok' }))
  let cubierto = 0
  let enEspera = 0
  if (e.tramos.length >= 2) {
    for (const t of e.tramos) {
      const monto = t.montoCentavos !== null && t.montoCentavos > 0 ? t.montoCentavos : 0
      const estado = t.id === e.visibleId ? 'ahora' : t.integrado ? 'espera' : 'ok'
      partes.push({ etiqueta: etiquetaMedio(t.medio), montoCentavos: monto, estado })
      cubierto += monto
      if (estado === 'espera') enEspera += monto
    }
  } else if (e.tramos.length === 1) {
    const t = e.tramos[0]
    const rec = e.recibidoEfectivoCentavos
    const parcialEfectivo = t.medio === 'EFECTIVO' && rec !== null && rec > 0 && rec < e.aCobrarCentavos
    if (parcialEfectivo || partes.length > 0) {
      const monto = parcialEfectivo ? rec : e.aCobrarCentavos
      partes.push({ etiqueta: etiquetaMedio(t.medio), montoCentavos: monto, estado: 'ahora' })
      cubierto += monto
    }
  }
  if (partes.length === 0) return { partes, estado: null }
  const falta = e.aCobrarCentavos - cubierto
  if (falta > 0) return { partes, estado: { tipo: 'falta', montoCentavos: falta } }
  if (enEspera > 0) return { partes, estado: { tipo: 'espera', montoCentavos: enEspera } }
  return { partes, estado: { tipo: 'completo', montoCentavos: 0 } }
}

/**
 * Tocar un medio de la lista en mixto: muestra su tramo. Si ya se ve uno de ese medio, pasa al siguiente del
 * mismo medio (dos QR de distintas cuentas). null si el medio no tiene tramo (la lista lo tiene bloqueado).
 */
export function tramoAlTocarMedio(tramos: readonly { id: number; medio: MedioPago }[], visibleId: number | null, medio: MedioPago): number | null {
  const delMedio = tramos.filter((t) => t.medio === medio)
  if (delMedio.length === 0) return null
  const i = delMedio.findIndex((t) => t.id === visibleId)
  return delMedio[i === -1 ? 0 : (i + 1) % delMedio.length].id
}

/** ↑/↓ en mixto: el tramo vecino en el orden de la lista de tramos, sin dar la vuelta. */
export function tramoVecino(tramos: readonly { id: number }[], visibleId: number | null, delta: -1 | 1): number | null {
  const i = tramos.findIndex((t) => t.id === visibleId)
  if (i === -1) return null
  return tramos[i + delta]?.id ?? null
}

/** El id de tramo de un selector de error de tramosCobro (`[data-tramo="7"] …`), o null. */
export function tramoDeSelector(selector: string | null): number | null {
  const m = selector === null ? null : /\[data-tramo="(\d+)"\]/.exec(selector)
  return m ? Number(m[1]) : null
}
