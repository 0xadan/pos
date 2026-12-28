// Reparto del cobro entre uno o varios medios (RF-06), en centavos enteros. Un pago sin monto escrito vale «lo que
// falta»: así el cobro es una sola pantalla y el resto siempre cierra solo (decisión del Dueño, 2026-12-26).
import { parsearCentavos } from './dinero'

export interface PagoARepartir {
  id: number
  /** Lo escrito en «Monto»; vacío = lo que falta. */
  monto: string
}

const escrito = (t: PagoARepartir): boolean => t.monto.trim() !== ''
// La coma final ("1250,") existe solo mientras se escribe (lib/montoEntrada).
const leer = (t: PagoARepartir): number | null => parsearCentavos(t.monto.replace(/,$/, ''))

/** Monto de un pago: lo escrito (null si no se entiende) o lo que dejan los demás. Con dos vacíos, el resto va al último. */
export function montoRepartido(id: number, pagos: readonly PagoARepartir[], aCobrarCentavos: number): number | null {
  const t = pagos.find((x) => x.id === id)
  if (t === undefined) return null
  if (escrito(t)) return leer(t)
  if (pagos.findLast((x) => !escrito(x))?.id !== id) return null
  return Math.max(0, faltaSinPago(id, pagos, aCobrarCentavos))
}

/** Lo que falta cobrar sin contar ese pago: el importe grande de la pantalla. */
export function faltaSinPago(id: number | null, pagos: readonly PagoARepartir[], aCobrarCentavos: number): number {
  return pagos.reduce((falta, x) => (x.id === id || !escrito(x) ? falta : falta - Math.max(0, leer(x) ?? 0)), aCobrarCentavos)
}

/** Lo que ningún pago cubre (positivo) o lo que se pasan (negativo). */
export function diferenciaReparto(pagos: readonly PagoARepartir[], aCobrarCentavos: number): number {
  return pagos.reduce((dif, x) => dif - Math.max(0, montoRepartido(x.id, pagos, aCobrarCentavos) ?? 0), aCobrarCentavos)
}
