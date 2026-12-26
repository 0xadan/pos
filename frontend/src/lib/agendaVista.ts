// Lógica pura de la agenda de proveedores (RF-43, RF-90, HU-14, CP-71). Sin DOM, sin fechas propias: la situación de un
// pago y los avisos los calcula el backend (día local AR). Cantidades en milésimas y centavos, siempre enteros.
// Plan de pantalla T-PC6-03, tanda 1.
import { formatearPantalla } from './dinero'
import type { PagoPendiente, RenglonComparacion, SituacionPago, SituacionRenglon } from './agendaApi'
import type { CambioPedidoCompra, PedidoDeCompra } from './comprasApi'
import { textoCantidad } from './reposicionVista'
import type { ResumenPedido, TipoReposicion } from './reposicionApi'

export type TonoVista = 'exito' | 'info' | 'aviso' | 'error' | 'neutra'

export interface InsigniaVista {
  texto: string
  tono: TonoVista
}

export function insigniaPago(situacion: SituacionPago | null): InsigniaVista {
  switch (situacion) {
    case 'VENCIDO':
      return { texto: '✕ Vencido', tono: 'error' }
    case 'VENCE_HOY':
      return { texto: '! Vence hoy', tono: 'aviso' }
    case 'VENCE_MANANA':
      return { texto: '! Vence mañana', tono: 'aviso' }
    default:
      return { texto: 'Pendiente', tono: 'neutra' }
  }
}

/** Insignia de un renglón de la comparación; `tipo` solo cambia la unidad (pesable en kg o g). */
export function insigniaComparacion(r: Pick<RenglonComparacion, 'situacion' | 'faltanteMilesimas' | 'sobranteMilesimas'>, tipo: TipoReposicion = 'NORMAL'): InsigniaVista {
  const s: SituacionRenglon = r.situacion
  if (s === 'COMPLETO') return { texto: '✓ Completo', tono: 'exito' }
  if (s === 'FALTA') return { texto: `✕ Faltan ${textoCantidad(r.faltanteMilesimas, tipo)}`, tono: 'error' }
  if (s === 'DE_MENOS') return { texto: `! Faltan ${textoCantidad(r.faltanteMilesimas, tipo)}`, tono: 'aviso' }
  if (s === 'DE_MAS') return { texto: `+ ${textoCantidad(r.sobranteMilesimas, tipo)} de más`, tono: 'info' }
  return { texto: 'No pedido', tono: 'neutra' }
}

/** «Quedan 2 productos con faltantes.»; sin faltantes, null (no hay línea). */
export function textoFaltantes(renglones: ReadonlyArray<Pick<RenglonComparacion, 'situacion'>>): string | null {
  const n = renglones.filter((r) => r.situacion === 'FALTA' || r.situacion === 'DE_MENOS').length
  if (n === 0) return null
  return n === 1 ? 'Queda 1 producto con faltantes.' : `Quedan ${n} productos con faltantes.`
}

/** Texto del backend con el punto final (una sola vez). */
export function textoAviso(a: { texto: string }): string {
  const t = a.texto.trim()
  return t.endsWith('.') ? t : `${t}.`
}

export interface TramoAgenda {
  id: 'vencidos' | 'hoy' | 'semana' | 'despues'
  titulo: string
  pagos: PagoPendiente[]
  totalCentavos: number
}

const TITULOS: Record<TramoAgenda['id'], string> = { vencidos: 'Vencidos', hoy: 'Vencen hoy', semana: 'En los próximos 7 días', despues: 'Más adelante' }

/** En qué tramo de la agenda cae un pago pendiente. */
export function tramoDe(p: Pick<PagoPendiente, 'situacion' | 'diasParaVencer'>): TramoAgenda['id'] {
  if (p.situacion === 'VENCIDO') return 'vencidos'
  if (p.situacion === 'VENCE_HOY') return 'hoy'
  return (p.diasParaVencer ?? 0) <= 7 ? 'semana' : 'despues'
}

function sumaPagos(pagos: readonly PagoPendiente[]): number {
  return pagos.reduce((s, p) => s + p.montoCentavos, 0)
}

/** Los pagos pendientes por cuándo vencen, cada tramo con su total; los tramos vacíos no van. */
export function tramosAgenda(pagos: readonly PagoPendiente[]): TramoAgenda[] {
  const orden = [...pagos].sort((a, b) => (a.vence < b.vence ? -1 : a.vence > b.vence ? 1 : a.id - b.id))
  return (['vencidos', 'hoy', 'semana', 'despues'] as const).flatMap((id) => {
    const suyos = orden.filter((p) => tramoDe(p) === id)
    return suyos.length === 0 ? [] : [{ id, titulo: TITULOS[id], pagos: suyos, totalCentavos: sumaPagos(suyos) }]
  })
}

/** Tarjeta «Por pagar» de Compras: el total y lo que apura («$20.000 vencido · $15.000 en 7 días»). */
export function resumenPorPagar(pagos: readonly PagoPendiente[]): { totalCentavos: number; vencidoCentavos: number; texto: string } {
  const vencidoCentavos = sumaPagos(pagos.filter((p) => tramoDe(p) === 'vencidos'))
  const cerca = sumaPagos(pagos.filter((p) => tramoDe(p) === 'hoy' || tramoDe(p) === 'semana'))
  const partes = [vencidoCentavos > 0 ? `${formatearPantalla(vencidoCentavos)} vencido` : '', cerca > 0 ? `${formatearPantalla(cerca)} en 7 días` : ''].filter((x) => x !== '')
  return {
    totalCentavos: sumaPagos(pagos),
    vencidoCentavos,
    texto: partes.length > 0 ? partes.join(' · ') : pagos.length === 0 ? 'Sin pagos pendientes' : 'Nada vence esta semana',
  }
}

/** «2026-12-15» → «15/12». */
export function fechaDiaMes(vence: string): string {
  const [, m, d] = vence.split('-')
  return `${d}/${m}`
}

const MESES = ['enero', 'febrero', 'marzo', 'abril', 'mayo', 'junio', 'julio', 'agosto', 'septiembre', 'octubre', 'noviembre', 'diciembre']

/** «Se anotó el de enero, vence el 31/01.» (el pago del mes siguiente de uno que se repite). */
export function textoSiguiente(vence: string): string {
  const mes = MESES[Number(vence.split('-')[1]) - 1] ?? ''
  return `Se anotó el de ${mes}, vence el ${fechaDiaMes(vence)}.`
}

const FORMATO_DIA = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', day: '2-digit', month: '2-digit' })

/** Día y mes de un instante UTC en hora de Buenos Aires: «16/12». */
export function diaMesDeInstante(iso: string): string {
  return FORMATO_DIA.format(new Date(iso))
}

function productos(n: number): string {
  return n === 1 ? '1 producto' : `${n} productos`
}

/** «Pedido del 16/12 · 2 productos». */
export function textoOpcionPedido(r: Pick<ResumenPedido, 'enviadoEn' | 'createdAt' | 'cantidadItems'>): string {
  return `Pedido del ${diaMesDeInstante(r.enviadoEn ?? r.createdAt)} · ${productos(r.cantidadItems)}`
}

/** Id de «Sin pedido» entre las opciones de «Cambiar pedido». */
export const SIN_PEDIDO = 'ninguno'

/** Opciones de «Cambiar pedido» (RF-90): los enviados sin el de ahora y, si hoy tiene uno, «Sin pedido». */
export function opcionesCambioPedido(
  enviados: ReadonlyArray<Pick<ResumenPedido, 'id' | 'enviadoEn' | 'createdAt' | 'cantidadItems'>>,
  actual: number | null,
): { id: string; nombre: string; detalle?: string }[] {
  const otros = enviados.filter((p) => p.id !== actual).map((p) => {
    const [nombre, detalle] = textoOpcionPedido(p).split(' · ')
    return { id: String(p.id), nombre, detalle }
  })
  return actual === null ? otros : [...otros, { id: SIN_PEDIDO, nombre: 'Sin pedido' }]
}

/** «Listo. El pedido del 17/12 quedó recibido y el del 10/12 volvió a enviado.» */
export function textoCambioPedido(r: Pick<CambioPedidoCompra, 'anterior' | 'nuevo'>): string {
  const del = (p: PedidoDeCompra): string => `del ${diaMesDeInstante(p.enviadoEn)}`
  const { anterior, nuevo } = r
  const quedo =
    nuevo === null ? 'La compra quedó sin pedido' : nuevo.estado === 'RECIBIDO' ? `El pedido ${del(nuevo)} quedó recibido` : `La compra quedó en el pedido ${del(nuevo)}`
  const volvio = anterior?.reabierto === true ? ` y el ${nuevo === null ? 'pedido ' : ''}${del(anterior)} volvió a enviado` : ''
  return `Listo. ${quedo}${volvio}.`
}

/** «Factura A-0001-123 · vence 15/12». */
export function textoDetallePago(p: Pick<PagoPendiente, 'concepto' | 'vence'>): string {
  return `${p.concepto} · vence ${fechaDiaMes(p.vence)}`
}

/** «16/12 · A-0003-00012398»; sin factura, solo la fecha. */
export function textoCompraPedido(c: { fecha: string; numeroComprobante: string | null }): string {
  const f = fechaDiaMes(c.fecha)
  return c.numeroComprobante === null || c.numeroComprobante.trim() === '' ? f : `${f} · ${c.numeroComprobante}`
}

function porInstante(a: string | null, b: string | null): number {
  return Date.parse(a ?? '') - Date.parse(b ?? '')
}

export const TOPE_CERRADOS = 500

/** «Todos» de Pagos cerrados: pagados y anulados unidos, lo último cerrado primero, con tope. */
export function mezclarCerrados(pagados: readonly PagoPendiente[], anulados: readonly PagoPendiente[], tope = TOPE_CERRADOS): PagoPendiente[] {
  return [...pagados, ...anulados].sort((a, b) => porInstante(b.cerradoEn, a.cerradoEn) || b.id - a.id).slice(0, tope)
}

export type AccionErrorPago = 'recargar' | 'cargar_igual' | 'campo' | 'aviso'

/** Qué hace la pantalla ante un error de la API de pagos. El resto (404, padre_inactivo…) va en aviso rojo. */
export function accionErrorPago(codigo: string): AccionErrorPago {
  if (codigo === 'pago_cerrado' || codigo === 'pago_no_pagado' || codigo === 'pago_ya_reabierto' || codigo === 'compra_anulada') return 'recargar'
  if (codigo === 'pago_repetido') return 'cargar_igual'
  if (codigo === 'datos_invalidos') return 'campo'
  return 'aviso'
}

export type AccionErrorPedido = 'recargar' | 'volver' | 'aviso'

export function accionErrorPedido(codigo: string): AccionErrorPedido {
  if (codigo === 'pedido_cerrado' || codigo === 'pedido_con_compras' || codigo === 'pedido_no_enviado') return 'recargar'
  if (codigo === 'no_existe') return 'volver'
  return 'aviso'
}

/** Códigos con los que guardar una compra puede rechazar el pedido elegido: aviso rojo y vuelve a «Sin pedido». */
export function esErrorDePedidoElegido(codigo: string, estado: number): boolean {
  return codigo === 'pedido_cerrado' || codigo === 'pedido_no_enviado' || codigo === 'pedido_otro_proveedor' || (codigo === 'datos_invalidos' && estado === 400)
}
