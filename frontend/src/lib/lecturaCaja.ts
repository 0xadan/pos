// Decisión de cada lectura del lector en la caja (T-DIS-01 Tanda 4a, F2; RN-15,
// ADR 0013, CP-37, CP-38). Pura: devuelve DATOS; el sonido, el aviso, la cola y
// el llenado de campos los aplica la vista. Orden de los pasos: 1 cobro/esperaQR,
// 2 modales que ignoran, 3 consultor, 4 etiquetas y mermaBaja, 5 campo_codigo/rápido,
// 6 destino ignorar, 7 espera en vuelo, 8 ticket (y cola llena).
import { AVISO_COBRO, AVISO_MODAL, entradaParaLectura, type DestinoLectura } from '../teclado/modos'
import { bloqueoDeLectura, hayModalSinConsultor, type EstadoModalesCaja } from './modalesCaja'

export const TXT_ESPERA = 'Esperá un momento y volvé a escanear.'

export interface EstadoLectura {
  banderas: EstadoModalesCaja
  /** La lectura sin la letra de consultar_precio inicial, ya resuelta. */
  codigoSinTeclaConsultor: string
  ticketEnviando: boolean
  operandoEspera: boolean
  esperaEnviando: boolean
  busquedaAbierta: boolean
  entradaCodigo: string
  multiplicador: number
  colaLlena: boolean
}

export type DecisionLectura =
  | { tipo: 'error'; aviso: string; fila: number }
  | { tipo: 'consultor'; codigo: string }
  | { tipo: 'etiquetas'; codigo: string }
  | { tipo: 'mermaBaja'; codigo: string }
  | { tipo: 'rapido'; codigo: string }
  | { tipo: 'ticket'; entrada: string; limpiarEntrada: boolean; tomarMultiplicador: boolean }

export function decidirLectura(codigo: string, d: DestinoLectura, c: EstadoLectura): DecisionLectura {
  const b = c.banderas
  const bloqueo = bloqueoDeLectura(b)
  if (bloqueo === 'cobro') return { tipo: 'error', aviso: AVISO_COBRO, fila: 1 }
  if (bloqueo === 'modal') return { tipo: 'error', aviso: AVISO_MODAL, fila: 2 }
  // Consultor V: la lectura llena su campo y consulta sola (RF-30, RN-15).
  if (b.consultor && (d.tipo === 'campo_codigo' || !hayModalSinConsultor(b))) {
    return { tipo: 'consultor', codigo: d.tipo === 'campo_codigo' ? codigo : c.codigoSinTeclaConsultor }
  }
  if (b.etiquetas && d.tipo === 'campo_codigo') return { tipo: 'etiquetas', codigo }
  // T-PC5-07: «Dar de baja» (mermas) elige el producto con la lectura (RN-15).
  if (b.mermaBaja && d.tipo === 'campo_codigo') return { tipo: 'mermaBaja', codigo }
  if (d.tipo === 'campo_codigo') {
    // Mientras se confirma el alta, la lectura no se pierde en silencio (hallazgo 11).
    if (!b.rapido || c.ticketEnviando) return { tipo: 'error', aviso: TXT_ESPERA, fila: 5 }
    return { tipo: 'rapido', codigo }
  }
  if (d.tipo === 'ignorar') return { tipo: 'error', aviso: d.aviso, fila: 6 }
  if (c.operandoEspera || c.esperaEnviando) return { tipo: 'error', aviso: TXT_ESPERA, fila: 7 }
  if (c.colaLlena) return { tipo: 'error', aviso: TXT_ESPERA, fila: 8 }
  const entrada = entradaParaLectura(c.busquedaAbierta ? '' : c.entradaCodigo, codigo, c.multiplicador)
  return { tipo: 'ticket', entrada, limpiarEntrada: !c.busquedaAbierta, tomarMultiplicador: entrada.includes('*') }
}
