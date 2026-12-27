// Lotes de tarjeta de la terminal a mano (RN-22, CP-93; propuesta 0132, ADR 0130): el Dueño controla cada lote contra la
// liquidación después del Cierre Z. Cliente de /api/lotes-tarjeta y lógica de la pantalla. Importes en centavos enteros.
import type { Api } from './api'
import { fechaHoraBA } from './conciliacionVista'
import { formatearPantalla, parsearCentavos } from './dinero'
import { sinComaFinal } from './montoEntrada'

export const MAX_NOTA_LOTE = 200

export interface CierreLote {
  conciliacionId: number
  /** Número del Cierre Z. */
  turnoId: number
  cierre: string
  cantidadPagos: number
  esperadoCentavos: number
  /** Lo anotado en ese Cierre Z; null = nada. */
  declaradoCentavos: number | null
  diferenciaCentavos: number | null
}

export interface ControlLote {
  declaradoCentavos: number
  diferenciaCentavos: number
  cerrado: boolean
  nota: string
  usuario: string
  fechaHora: string
  /** false: después entró otro cierre del mismo lote o se anuló un cobro. */
  vigente: boolean
}

export interface LoteTarjeta {
  cuentaCobroId: number
  cuentaNombre: string
  lote: string
  cantidadPagos: number
  esperadoCentavos: number
  declaradoCentavos: number | null
  /** Declarado − esperado: negativo, la terminal pagó de menos. */
  diferenciaCentavos: number | null
  porControlar: boolean
  /** Cero o negativo: neto de los turnos que anularon cobros del lote y no lo conciliaron. Ya está en `esperadoCentavos`. */
  anuladoOtroTurnoCentavos: number
  /** Del más viejo al más nuevo. */
  cierres: CierreLote[]
  /** El último control; null si coincidía con lo anotado en el Cierre Z o si nadie lo controló. */
  control: ControlLote | null
}

export interface LotesTarjeta {
  /** Alguna vez se cobró con una terminal a mano. */
  huboLotes: boolean
  porControlar: LoteTarjeta[]
  controlados: LoteTarjeta[]
}

interface LoteJSON {
  cuenta_cobro_id: number
  cuenta_nombre: string
  lote: string
  cantidad_pagos: number
  esperado_centavos: number
  declarado_centavos: number | null
  diferencia_centavos: number | null
  anulado_otro_turno_centavos: number
  por_controlar: boolean
  cierres: { conciliacion_id: number; turno_id: number; cierre: string; cantidad_pagos: number; esperado_centavos: number; declarado_centavos: number | null; diferencia_centavos: number | null }[]
  control: { declarado_centavos: number; diferencia_centavos: number; cerrado: boolean; nota: string; usuario: string; fecha_hora: string; vigente: boolean } | null
}

function loteDeJSON(l: LoteJSON): LoteTarjeta {
  return {
    cuentaCobroId: l.cuenta_cobro_id,
    cuentaNombre: l.cuenta_nombre,
    lote: l.lote,
    cantidadPagos: l.cantidad_pagos,
    esperadoCentavos: l.esperado_centavos,
    declaradoCentavos: l.declarado_centavos,
    diferenciaCentavos: l.diferencia_centavos,
    anuladoOtroTurnoCentavos: l.anulado_otro_turno_centavos,
    porControlar: l.por_controlar,
    cierres: l.cierres.map((c) => ({
      conciliacionId: c.conciliacion_id,
      turnoId: c.turno_id,
      cierre: c.cierre,
      cantidadPagos: c.cantidad_pagos,
      esperadoCentavos: c.esperado_centavos,
      declaradoCentavos: c.declarado_centavos,
      diferenciaCentavos: c.diferencia_centavos,
    })),
    control: l.control && {
      declaradoCentavos: l.control.declarado_centavos,
      diferenciaCentavos: l.control.diferencia_centavos,
      cerrado: l.control.cerrado,
      nota: l.control.nota,
      usuario: l.control.usuario,
      fechaHora: l.control.fecha_hora,
      vigente: l.control.vigente,
    },
  }
}

export interface PedidoControl {
  declaradoCentavos: number
  cerrarConDiferencia: boolean
  nota: string
}

export function crearClienteLotes(api: Api) {
  return {
    async listar(): Promise<LotesTarjeta> {
      const r = await api.pedir<{ hubo_lotes: boolean; por_controlar: LoteJSON[]; controlados: LoteJSON[] }>('GET', '/api/lotes-tarjeta')
      return { huboLotes: r.hubo_lotes, porControlar: r.por_controlar.map(loteDeJSON), controlados: r.controlados.map(loteDeJSON) }
    },
    /** Va con todos los cierres que se vieron: si entró otro, el backend responde `lote_cambio`. */
    async controlar(l: LoteTarjeta, p: PedidoControl): Promise<LoteTarjeta> {
      const r = await api.pedir<{ lote: LoteJSON }>('POST', '/api/lotes-tarjeta/controlar', {
        conciliaciones: l.cierres.map((c) => c.conciliacionId),
        declarado_centavos: p.declaradoCentavos,
        cerrar_con_diferencia: p.cerrarConDiferencia,
        nota: p.nota,
      })
      return loteDeJSON(r.lote)
    },
  }
}

export type ClienteLotes = ReturnType<typeof crearClienteLotes>

/** El primer cierre identifica el renglón: no cambia cuando entra otro del mismo lote. */
export function claveLoteTarjeta(l: LoteTarjeta): number {
  return l.cierres[0].conciliacionId
}

export type ResultadoValidacion = { ok: true; declaradoCentavos: number; nota: string } | { ok: false; campo: 'total' | 'nota'; error: string }

/** Las mismas reglas y textos que el backend. */
export function validarControl(total: string, nota: string, cerrarConDiferencia: boolean): ResultadoValidacion {
  if (total.trim() === '') return { ok: false, campo: 'total', error: 'Escribí el total de ventas del lote.' }
  const declaradoCentavos = parsearCentavos(sinComaFinal(total))
  if (declaradoCentavos === null) return { ok: false, campo: 'total', error: 'El total del lote tiene que estar entre $0 y $100.000.000.' }
  if (!cerrarConDiferencia) return { ok: true, declaradoCentavos, nota: '' }
  if (nota.trim() === '') return { ok: false, campo: 'nota', error: 'Escribí por qué no coincide.' }
  return { ok: true, declaradoCentavos, nota: nota.trim() }
}

/** «21/12», «21/12 · 2 cierres», «21/12 y 22/12» o «21/12 al 23/12», en hora argentina. */
export function cuandoCerro(cierres: readonly CierreLote[]): string {
  const dias = [...new Set(cierres.map((c) => fechaHoraBA(c.cierre).slice(0, 5)))]
  if (dias.length === 1) return cierres.length === 1 ? dias[0] : `${dias[0]} · ${cierres.length} cierres`
  return `${dias[0]} ${dias.length === 2 ? 'y' : 'al'} ${dias[dias.length - 1]}`
}

export function textoDiferencia(centavos: number): string {
  if (centavos === 0) return 'Coincide'
  return `${centavos < 0 ? 'Faltan' : 'Sobran'} ${formatearPantalla(Math.abs(centavos))}`
}

/**
 * La diferencia en la tabla. Con la columna angosta (menos de 1366 de ancho) un importe de millones no entra con la
 * palabra: queda el importe con su signo.
 */
export function textoDiferenciaTabla(centavos: number, angosta: boolean): string {
  const t = textoDiferencia(centavos)
  return angosta && t.length > 14 ? formatearPantalla(centavos) : t
}

/** El aviso después de guardar. */
export function resultadoLote(l: LoteTarjeta): string {
  const diferencia = l.diferenciaCentavos ?? 0
  if (l.porControlar) return `Lote ${l.lote} guardado. ${textoDiferencia(diferencia)}: queda en la lista.`
  return diferencia === 0 ? `Lote ${l.lote} controlado: coincide.` : `Lote ${l.lote} cerrado con diferencia.`
}
