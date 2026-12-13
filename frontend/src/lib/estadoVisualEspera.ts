// Aspecto de la espera de un cobro (QR, transferencia, Point), sin DOM (T-DIS-03, tanda 3).
// Solo presentación: el estado sale del cobro que manda el backend. Nunca solo color: cada tono lleva
// su ícono y su título (ADR 0028).
import { ventanaTerminada, type CobroQR } from './cobroQR'

export type TonoEspera = 'espera' | 'aviso' | 'error'
export interface VisualEspera {
  tono: TonoEspera
  icono: '…' | '!' | '✕'
  titulo: string
}

const ICONOS = { espera: '…', aviso: '!', error: '✕' } as const

function titulo(c: CobroQR): string {
  if (c.medio === 'TRANSFERENCIA') return 'Esperando la transferencia'
  if (c.medio === 'POINT') {
    if (c.estado === 'Vencido') return 'El cobro venció'
    if (c.estado === 'Rechazado') return 'Cobro rechazado en terminal'
    return c.cancelacionPendiente ? 'Cancelando en la terminal' : 'Esperando la terminal Point'
  }
  if (c.estado === 'Vencido') return 'El QR venció'
  return c.estado === 'Rechazado' ? 'Cobro rechazado' : 'Esperando el pago'
}

function tono(c: CobroQR, ahoraMs: number): TonoEspera {
  if (c.estado === 'Rechazado' && c.medio !== 'TRANSFERENCIA') return 'error'
  if (c.estado === 'Vencido' && c.medio !== 'TRANSFERENCIA') return 'aviso'
  if (c.sinConexion || c.limitado || c.revisarPago || ventanaTerminada(c, ahoraMs)) return 'aviso'
  return 'espera'
}

export function estadoVisualEspera(c: CobroQR, ahoraMs: number): VisualEspera {
  const t = tono(c, ahoraMs)
  return { tono: t, icono: ICONOS[t], titulo: titulo(c) }
}
