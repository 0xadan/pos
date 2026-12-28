// Nombre de cada medio y a qué pago apunta un error del cobro (RF-06, ADR 0028). El reparto vive en repartoCobro.
import type { MedioPago } from './cobro'

const ETIQUETAS: Record<MedioPago, string> = {
  EFECTIVO: 'Efectivo', TRANSFERENCIA: 'Transferencia', QR: 'QR', TARJETA: 'Tarjeta', FIADO: 'Fiado',
}
export const etiquetaMedio = (m: MedioPago): string => ETIQUETAS[m]

/** El id de tramo de un selector de error de tramosCobro (`[data-tramo="7"] …`), o null. */
export function tramoDeSelector(selector: string | null): number | null {
  const m = selector === null ? null : /\[data-tramo="(\d+)"\]/.exec(selector)
  return m ? Number(m[1]) : null
}
