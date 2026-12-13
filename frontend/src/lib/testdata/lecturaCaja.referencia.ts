// T-DIS-01 Tanda 0. Transcripción LITERAL (no se edita después) de `alLeer` de
// frontend/src/views/CajaPC.svelte en 1c8e6bc, como función pura: devuelve la
// decisión como datos; el audio, los avisos y la cola los aplica la vista.
// RN-15 ADR-0013 F2 CP-37 CP-38.
import { AVISO_COBRO, AVISO_MODAL, entradaParaLectura, type DestinoLectura } from '../../teclado/modos'
import { modalAbiertoSinConsultor, type Banderas } from './modalesCaja.referencia'

export const TXT_ESPERA = 'Esperá un momento y volvé a escanear.'

export interface ContextoLectura {
  banderas: Banderas
  /** `sinTeclaConsultor(codigo)` ya resuelto (quita la V inicial si corresponde). */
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
  | { tipo: 'rapido'; codigo: string }
  | { tipo: 'ticket'; entrada: string; limpiarEntrada: boolean; tomarMultiplicador: boolean }

export function alLeer(codigo: string, d: DestinoLectura, c: ContextoLectura): DecisionLectura {
  const b = c.banderas
  // Fila 1
  if (b.cobro || b.esperaQR) return { tipo: 'error', aviso: AVISO_COBRO, fila: 1 }
  // Fila 2
  if (
    b.espera ||
    b.ayuda ||
    b.cliente ||
    b.cobroCC ||
    b.cancelar ||
    b.caja ||
    b.ajuste ||
    b.cajon ||
    b.consultarVentas ||
    b.informe ||
    b.senaEnvase ||
    b.cobrosRecibidos
  ) {
    return { tipo: 'error', aviso: AVISO_MODAL, fila: 2 }
  }
  // Fila 3
  if (b.consultor && (d.tipo === 'campo_codigo' || !modalAbiertoSinConsultor(b))) {
    const lectura = d.tipo === 'campo_codigo' ? codigo : c.codigoSinTeclaConsultor
    return { tipo: 'consultor', codigo: lectura }
  }
  // Fila 4
  if (b.etiquetas && d.tipo === 'campo_codigo') return { tipo: 'etiquetas', codigo }
  // Fila 5
  if (d.tipo === 'campo_codigo') {
    if (!b.rapido || c.ticketEnviando) return { tipo: 'error', aviso: TXT_ESPERA, fila: 5 }
    return { tipo: 'rapido', codigo }
  }
  // Fila 6
  if (d.tipo === 'ignorar') return { tipo: 'error', aviso: d.aviso, fila: 6 }
  // Fila 7
  if (c.operandoEspera || c.esperaEnviando) return { tipo: 'error', aviso: TXT_ESPERA, fila: 7 }
  // Fila 8
  const entrada = entradaParaLectura(c.busquedaAbierta ? '' : c.entradaCodigo, codigo, c.multiplicador)
  const limpiarEntrada = !c.busquedaAbierta
  const tomarMultiplicador = entrada.includes('*')
  if (c.colaLlena) return { tipo: 'error', aviso: TXT_ESPERA, fila: 8 }
  return { tipo: 'ticket', entrada, limpiarEntrada, tomarMultiplicador }
}
