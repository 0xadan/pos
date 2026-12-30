// Ayudas de «Cobrar» (láminas 04e). El vuelto y el total de la venta son los del servidor; esto es la vista previa.
import { MAX_IMPORTE_CENTAVOS } from '../../lib/dinero'

const BILLETES = [100_000, 200_000, 1_000_000, 2_000_000]

/** Los dos billetes redondos que siguen al total («Justo» va aparte). */
export function billetesPara(totalCentavos: number): number[] {
  if (!Number.isSafeInteger(totalCentavos) || totalCentavos <= 0) return []
  const arriba = BILLETES.map((b) => totalCentavos - (totalCentavos % b) + b).filter((n) => n <= MAX_IMPORTE_CENTAVOS)
  return [...new Set(arriba)].sort((a, b) => a - b).slice(0, 2)
}

/** Cuánto pasa del límite de fiado con esta venta; 0 si no pasa. */
export function excesoDeLimite(saldoCentavos: number, totalCentavos: number, limiteCentavos: number): number {
  return Math.max(0, saldoCentavos + totalCentavos - limiteCentavos)
}
