// Lógica pura de cobro en efectivo y fiado en centavos enteros (RF-06, RF-40,
// RF-47, RF-67, RF-71, CP-04, CP-29, CP-31, CP-34, CP-43, HU-04, HU-07, HU-18,
// RNF-09, RNF-12). Espejo exacto de pos/dominio/cobro.go; sin float ni DOM.
import type { ImpresionDefault, ImpresionModo } from './clientesApi'
import { MAX_IMPORTE_CENTAVOS } from './dinero'

export type MedioPago = 'EFECTIVO' | 'FIADO'

export type AccionBillete =
  | 'billete_1000'
  | 'billete_2000'
  | 'billete_10000'
  | 'billete_20000'
  | 'justo'
  | 'retroceso'

export interface TramoCobroInput {
  medio: MedioPago
  montoCentavos: number
  efectivoRecibidoCentavos?: number | null
}

export interface EstadoClienteFiado {
  limiteCentavos: number
  saldoCentavos: number
}

export type ResultadoValidacionCobro =
  | {
      valido: true
      efectivoCentavos: number
      efectivoRecibidoCentavos: number
      vueltoCentavos: number
      fiadoCentavos: number
      superaLimiteFiado: boolean
    }
  | {
      valido: false
      errorCodigo: 'datos_invalidos' | 'cliente_requerido' | 'no_disponible'
      errorMensaje: string
      vueltoCentavos: number
      superaLimiteFiado: boolean
    }

export const DENOMINACIONES_BILLETES: Readonly<
  Record<'billete_1000' | 'billete_2000' | 'billete_10000' | 'billete_20000', number>
> = Object.freeze({
  billete_1000: 100_000,
  billete_2000: 200_000,
  billete_10000: 1_000_000,
  billete_20000: 2_000_000,
})

function errorValidacion(
  errorCodigo: 'datos_invalidos' | 'cliente_requerido' | 'no_disponible',
  errorMensaje: string,
): ResultadoValidacionCobro {
  return {
    valido: false,
    errorCodigo,
    errorMensaje,
    vueltoCentavos: 0,
    superaLimiteFiado: false,
  }
}

export function aplicarBilleteRapido(
  recibidoActualCentavos: number,
  accion: AccionBillete,
  totalEfectivoCentavos: number,
): number {
  if (accion === 'retroceso') return 0
  if (accion === 'justo') {
    if (!Number.isSafeInteger(totalEfectivoCentavos) || totalEfectivoCentavos <= 0) return 0
    return Math.min(totalEfectivoCentavos, MAX_IMPORTE_CENTAVOS)
  }
  const base = Number.isSafeInteger(recibidoActualCentavos) && recibidoActualCentavos > 0 ? recibidoActualCentavos : 0
  const suma = base + DENOMINACIONES_BILLETES[accion]
  if (!Number.isSafeInteger(suma) || suma > MAX_IMPORTE_CENTAVOS) return MAX_IMPORTE_CENTAVOS
  return suma
}

export function calcularVueltoEfectivo(
  totalEfectivoCentavos: number,
  efectivoRecibidoCentavos: number,
): { cubre: boolean; vueltoCentavos: number } {
  if (
    !Number.isSafeInteger(totalEfectivoCentavos) ||
    totalEfectivoCentavos <= 0 ||
    !Number.isSafeInteger(efectivoRecibidoCentavos) ||
    efectivoRecibidoCentavos < totalEfectivoCentavos
  ) {
    return { cubre: false, vueltoCentavos: 0 }
  }
  return {
    cubre: true,
    vueltoCentavos: efectivoRecibidoCentavos - totalEfectivoCentavos,
  }
}

export function resolverImpresion(
  modo: ImpresionModo,
  porDefecto: ImpresionDefault,
  solicitado?: boolean | null,
): boolean {
  if (modo === 'siempre') return true
  if (modo === 'nunca') return false
  if (solicitado !== undefined && solicitado !== null) return solicitado
  return porDefecto === 'imprimir'
}

export function superaLimiteFiado(cliente: EstadoClienteFiado, montoFiadoCentavos: number): boolean {
  if (!Number.isSafeInteger(cliente.limiteCentavos) || !Number.isSafeInteger(cliente.saldoCentavos)) {
    return false
  }
  if (!Number.isSafeInteger(montoFiadoCentavos) || montoFiadoCentavos <= 0) return false
  if (cliente.limiteCentavos <= 0) return false
  return montoFiadoCentavos > cliente.limiteCentavos - cliente.saldoCentavos
}

export function validarCobro(p: {
  totalFinalCentavos: number
  cliente: EstadoClienteFiado | null
  fiadoEnabled: boolean
  tramos: TramoCobroInput[]
}): ResultadoValidacionCobro {
  if (
    !Number.isSafeInteger(p.totalFinalCentavos) ||
    p.totalFinalCentavos <= 0 ||
    p.totalFinalCentavos > MAX_IMPORTE_CENTAVOS
  ) {
    return errorValidacion('datos_invalidos', 'El total del ticket no es válido para cobrar.')
  }
  if (p.tramos.length === 0) {
    return errorValidacion('datos_invalidos', 'Elegí al menos un medio de pago.')
  }

  const vistos = new Set<MedioPago>()
  let suma = 0
  let efectivoCentavos = 0
  let efectivoRecibidoCentavos = 0
  let vueltoCentavos = 0
  let fiadoCentavos = 0
  let incluyeFiado = false

  for (const tr of p.tramos) {
    if (tr.medio !== 'EFECTIVO' && tr.medio !== 'FIADO') {
      return errorValidacion('datos_invalidos', 'Ese medio de pago no está habilitado.')
    }
    if (vistos.has(tr.medio)) {
      return errorValidacion('datos_invalidos', 'No podés repetir el mismo medio de pago.')
    }
    vistos.add(tr.medio)

    if (!Number.isSafeInteger(tr.montoCentavos) || tr.montoCentavos <= 0 || tr.montoCentavos > MAX_IMPORTE_CENTAVOS) {
      return errorValidacion(
        'datos_invalidos',
        'El monto de cada pago tiene que ser mayor a $0 y hasta $100.000.000.',
      )
    }

    if (tr.medio === 'EFECTIVO') {
      const rec = tr.efectivoRecibidoCentavos
      if (rec === undefined || rec === null || !Number.isSafeInteger(rec)) {
        return errorValidacion('datos_invalidos', 'Ingresá el efectivo recibido.')
      }
      if (rec < tr.montoCentavos) {
        return errorValidacion('datos_invalidos', 'El efectivo recibido no puede ser menor al monto a cobrar.')
      }
      if (rec > MAX_IMPORTE_CENTAVOS) {
        return errorValidacion('datos_invalidos', 'El efectivo recibido no puede superar $100.000.000.')
      }
      efectivoCentavos = tr.montoCentavos
      efectivoRecibidoCentavos = rec
      vueltoCentavos = rec - tr.montoCentavos
    } else {
      if (tr.efectivoRecibidoCentavos !== undefined && tr.efectivoRecibidoCentavos !== null) {
        return errorValidacion('datos_invalidos', 'El fiado no lleva efectivo recibido.')
      }
      incluyeFiado = true
      fiadoCentavos = tr.montoCentavos
    }

    if (suma > MAX_IMPORTE_CENTAVOS - tr.montoCentavos) {
      return errorValidacion('datos_invalidos', 'La suma de los pagos supera el tope permitido.')
    }
    suma += tr.montoCentavos
  }

  if (suma !== p.totalFinalCentavos) {
    return errorValidacion('datos_invalidos', 'La suma de los pagos tiene que ser igual al total del ticket.')
  }

  let superaLimite = false
  if (incluyeFiado) {
    if (!p.fiadoEnabled) {
      return errorValidacion('no_disponible', 'El pago fiado no está habilitado.')
    }
    if (p.cliente === null) {
      return errorValidacion('cliente_requerido', 'Asigná un cliente antes de cobrar con fiado.')
    }
    superaLimite = superaLimiteFiado(p.cliente, fiadoCentavos)
  }

  return {
    valido: true,
    efectivoCentavos,
    efectivoRecibidoCentavos,
    vueltoCentavos,
    fiadoCentavos,
    superaLimiteFiado: superaLimite,
  }
}
