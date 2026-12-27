// Lo que el cajero anotó en un cobro con varios pagos, mientras la ventana está cerrada: se está esperando un pago de
// Mercado Pago o se fue a elegir el cliente del fiado. Al volver se retoma una sola vez (propuesta 0142). Solo en
// memoria: si se recarga la página, el cobro vuelve a pedir lo que falta. Sin DOM ni red.
import { formatearPantalla } from './dinero'
import { etiquetaMedio } from './resumenMixto'
import type { TramoEd } from './tramosCobro'

/** Datos de la factura y de la impresión que ya se eligieron. */
export interface DatosPlan {
  docTipo: 80 | 86 | 96
  docNro: string
  condicionIva: string
  cuitFactura: string
  cuentasConfirmadas: number[]
  cuitsCConfirmados: string[]
  imprimir: boolean | null
  /** Se estaba corrigiendo el documento ya guardado en la venta. */
  corrigiendo?: boolean
}

export interface PagoPlan {
  tramo: TramoEd
  montoCentavos: number
}

export interface PlanCobro {
  ventaId: number
  /** Lo que faltaba cobrar al anotar todos los pagos. */
  aCobrarCentavos: number
  pagos: PagoPlan[]
  /** El pago que se está cobrando por Mercado Pago; null si solo se fue a elegir el cliente. */
  pedidoId: number | null
  visibleId: number | null
  datos: DatosPlan
}

export interface PlanRetomado {
  pagos: PagoPlan[]
  /** El pago pedido entró: con lo demás ya anotado, el cobro sigue solo. */
  seguir: boolean
}

const planes = new Map<number, PlanCobro>()

export function guardarPlan(p: PlanCobro): void {
  planes.set(p.ventaId, p)
}

export function verPlan(ventaId: number): PlanCobro | null {
  return planes.get(ventaId) ?? null
}

export function tomarPlan(ventaId: number): PlanCobro | null {
  const p = verPlan(ventaId)
  planes.delete(ventaId)
  return p
}

const otros = (p: PlanCobro): PagoPlan[] => p.pagos.filter((x) => x.tramo.id !== p.pedidoId)

/**
 * Qué se retoma según lo que falta cobrar ahora: si falta lo mismo, el pago no entró y vuelven todos; si bajó justo por
 * el monto pedido, entró y siguen los demás. Con cualquier otro importe no se retoma nada: decide el cajero.
 */
export function retomarPlan(p: PlanCobro, faltaAhoraCentavos: number): PlanRetomado | null {
  if (faltaAhoraCentavos === p.aCobrarCentavos) return { pagos: p.pagos, seguir: false }
  const pedido = p.pagos.find((x) => x.tramo.id === p.pedidoId)
  const resto = otros(p)
  if (pedido === undefined || resto.length === 0 || faltaAhoraCentavos !== p.aCobrarCentavos - pedido.montoCentavos) return null
  if (resto.reduce((s, x) => s + x.montoCentavos, 0) !== faltaAhoraCentavos) return null
  return { pagos: resto, seguir: true }
}

/**
 * Un pago digital no entró (falló, venció o se canceló): ¿la caja vuelve al cobro o al ticket? Al cobro si quedó otro
 * pago anotado o si esa venta ya tiene una parte cobrada (propuesta 0142; N-21): con plata cobrada lo único que sigue
 * es cobrar el resto. Con un solo pago por todo el ticket, al ticket (ADR 0030).
 */
export function vuelveAlCobro(p: PlanCobro | null, hayParteCobrada: boolean): boolean {
  return hayParteCobrada || textoAnotado(p) !== ''
}

/** «Efectivo $2.000 ya anotado» para la espera; vacío si no hay otros pagos. */
export function textoAnotado(p: PlanCobro | null): string {
  const lista = p === null || p.pedidoId === null ? [] : otros(p)
  if (lista.length === 0) return ''
  const nombres = lista.map((x) => `${etiquetaMedio(x.tramo.medio)} ${formatearPantalla(x.montoCentavos)}`)
  return `${nombres.join(' y ')} ya ${lista.length === 1 ? 'anotado' : 'anotados'}`
}
