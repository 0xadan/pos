// Lo puro de stores/operacionesCaja (T-DIS-01 Tanda 4c): fondo de apertura, cancelación del ticket,
// ajuste, factura C y seña/envase devueltos. Sin runas, DOM ni audio. RF-19 RF-10 RF-33 RN-21 CP-45.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import { formatearPantalla, parsearCentavos } from './dinero'
import type { VentaTicket } from './ticket'

export const TXT_ILEGIBLE = 'Ingresá un importe válido'
export const AVISO_AJUSTE_SIN_PRODUCTO = 'Agregá al menos un producto antes de aplicar un ajuste.'
export const AVISO_FACTURA_SIN_TICKET = 'Escaneá algo antes de marcar la factura.'
export const AVISO_SIN_TICKET_PARA_CANCELAR = 'No hay un ticket en curso para cancelar.'

export function validarFondo(texto: string): { ok: true; centavos: number } | { ok: false; mensaje: string } {
  const centavos = parsearCentavos(texto)
  if (centavos === null) return { ok: false, mensaje: TXT_ILEGIBLE }
  return { ok: true, centavos }
}

export type ResolucionErrorFondo = { tipo: 'turno_abierto'; aviso: string } | { tipo: 'error'; mensaje: string }

export function resolverErrorFondo(e: unknown): ResolucionErrorFondo {
  if (e instanceof ErrorApi && e.codigo === 'turno_abierto') return { tipo: 'turno_abierto', aviso: e.message }
  if (e instanceof ErrorApi) return { tipo: 'error', mensaje: e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message }
  return { tipo: 'error', mensaje: MENSAJE_GENERICO }
}

export type DecisionCancelar =
  | { tipo: 'sin_ticket'; aviso: 'No hay un ticket en curso para cancelar.' }
  | { tipo: 'cancelar_vacio' }
  | { tipo: 'pago_parcial' }
  | { tipo: 'confirmar' }

export function decidirCancelacion(v: Pick<VentaTicket, 'items' | 'pagosParciales'> | null): DecisionCancelar {
  if (v === null) return { tipo: 'sin_ticket', aviso: AVISO_SIN_TICKET_PARA_CANCELAR }
  if (v.items.length === 0) return { tipo: 'cancelar_vacio' }
  if ((v.pagosParciales ?? []).some((p) => p.pasadoManual !== true)) return { tipo: 'pago_parcial' }
  return { tipo: 'confirmar' }
}

export function validarAjuste(v: Pick<VentaTicket, 'items'> | null): { ok: true } | { ok: false; aviso: string } {
  if (v === null || !v.items.some((i) => i.tipo !== 'AJUSTE')) return { ok: false, aviso: AVISO_AJUSTE_SIN_PRODUCTO }
  return { ok: true }
}

export function avisoFacturaSinTicket(v: unknown | null): string | null {
  return v === null ? AVISO_FACTURA_SIN_TICKET : null
}

export function avisoSenaEnvaseDevuelta(d: { tipo: string; montoCentavos: number }): string {
  const etiqueta = d.tipo === 'SENA' ? 'Seña devuelta' : 'Envase devuelto'
  return `${etiqueta}: ${formatearPantalla(d.montoCentavos)}.`
}
