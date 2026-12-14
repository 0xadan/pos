// Aspecto de la espera de un cobro (QR, transferencia, Point), sin DOM (T-DIS-03, tanda 3; T-DIS-05, tanda 5).
// Solo presentación: el estado sale del cobro que manda el backend. Nunca solo color: cada tono lleva
// su ícono y su título (ADR 0028). Títulos, textos y botones del lienzo (decisión 1), sin «La factura se
// hace sola» ni «Sin internet»: sin respuesta, el título dice el problema («Mercado Pago no responde»).
import { ventanaTerminada, type BotonQR, type CobroQR } from './cobroQR'

export type TonoEspera = 'espera' | 'aviso' | 'error'
export interface VisualEspera {
  tono: TonoEspera
  icono: '…' | '!' | '✕'
  titulo: string
  /** Texto bajo el título; si hay `destacado` (alias o CVU), va pegado al final. */
  texto: string
  destacado: string
}

/** Adónde transfiere el cliente (solo transferencia). */
export interface DestinoTransferencia {
  alias?: string | null
  cvu?: string | null
}

const ICONOS = { espera: '…', aviso: '!', error: '✕' } as const
const NO_COBRO_REINTENTO = 'No se cobró nada. Podés generar otro o elegir otro medio.'
const SIN_RESPUESTA = 'Mercado Pago no responde'

/** Mercado Pago no contesta. Con `revisarPago` sí contestó (el pago no sirve): no es falta de respuesta. */
const sinRespuesta = (c: CobroQR): boolean => c.sinConexion && !c.revisarPago

/** Vencido o rechazado: el cobro terminó sin pago (la transferencia nunca termina así: sigue buscando). */
function terminoSinPago(c: CobroQR): 'Vencido' | 'Rechazado' | null {
  if (c.medio === 'TRANSFERENCIA') return null
  return c.estado === 'Vencido' || c.estado === 'Rechazado' ? c.estado : null
}

function titulo(c: CobroQR): string {
  const fin = terminoSinPago(c)
  if (c.medio === 'POINT') {
    if (fin === 'Vencido') return 'El cobro en el Point venció'
    if (fin === 'Rechazado') return 'El Point rechazó la tarjeta'
    if (sinRespuesta(c)) return SIN_RESPUESTA
    return c.cancelacionPendiente ? 'Cancelando en el Point' : 'Pasá la tarjeta por el Point'
  }
  if (fin === 'Vencido') return 'El QR venció sin pago'
  if (fin === 'Rechazado') return 'Mercado Pago rechazó el pago'
  if (sinRespuesta(c)) return SIN_RESPUESTA
  return c.medio === 'TRANSFERENCIA' ? 'Esperando la transferencia' : 'Esperando el pago'
}

function texto(c: CobroQR, destino: DestinoTransferencia): { texto: string; destacado: string } {
  const fin = terminoSinPago(c)
  const solo = (t: string) => ({ texto: t, destacado: '' })
  if (c.medio === 'POINT') {
    if (fin === 'Rechazado') return solo('No se cobró nada. Probá con otra tarjeta u otro medio.')
    if (fin === 'Vencido') return solo('No se cobró nada. Podés reintentar o elegir otro medio.')
    if (sinRespuesta(c)) return solo('No se puede ver si pagó. Si el Point lo aprobó, cargalo a mano.')
    return solo(c.cancelacionPendiente ? 'Confirmando la cancelación con Mercado Pago…' : 'El Point ya muestra el monto')
  }
  if (c.medio === 'QR') {
    if (fin !== null) return solo(NO_COBRO_REINTENTO)
    if (sinRespuesta(c)) return solo('No se puede ver si pagó. Si lo ves en el celular, cargalo a mano.')
    return solo('Que escanee el QR de la caja')
  }
  if (sinRespuesta(c)) return solo('No se puede ver si llegó. Si la ves en el celular, cargala a mano.')
  if (destino.alias) return { texto: 'Por el monto exacto, al alias ', destacado: destino.alias }
  if (destino.cvu) return { texto: 'Por el monto exacto, al CVU ', destacado: destino.cvu }
  return solo('Por el monto exacto')
}

function tono(c: CobroQR, ahoraMs: number): TonoEspera {
  const fin = terminoSinPago(c)
  if (fin === 'Rechazado') return 'error'
  if (fin === 'Vencido') return 'aviso'
  if (c.sinConexion || c.limitado || c.revisarPago || ventanaTerminada(c, ahoraMs)) return 'aviso'
  return 'espera'
}

export function estadoVisualEspera(c: CobroQR, ahoraMs: number, destino: DestinoTransferencia = {}): VisualEspera {
  const t = tono(c, ahoraMs)
  return { tono: t, icono: ICONOS[t], titulo: titulo(c), ...texto(c, destino) }
}

/** Texto de cada botón de la espera, como el lienzo. */
export function textoBotonEspera(c: CobroQR, b: BotonQR): string {
  switch (b) {
    case 'cancelar':
      return c.medio === 'QR' ? 'Cancelar el QR' : c.medio === 'POINT' ? 'Cancelar en el Point' : 'Cancelar'
    case 'manual':
      return c.medio === 'QR' ? 'Ya pagó: cargar a mano' : c.medio === 'POINT' ? 'Cargar a mano' : 'Ya llegó: cargar a mano'
    case 'verificar':
      return sinRespuesta(c) ? 'Reintentar' : 'Revisar ahora'
    case 'otro':
      if (c.medio === 'POINT') return c.estado === 'Rechazado' ? 'Probar otra tarjeta' : 'Reintentar en el Point'
      return c.medio === 'QR' ? 'Generar otro QR' : 'Buscar de nuevo'
    case 'volver':
      return 'Elegir otro medio'
  }
}

/**
 * Reparte los botones de la espera: la fila del lienzo y «Revisar ahora» aparte, como botón secundario
 * junto a la cuenta regresiva (decisión 9). Sin respuesta de Mercado Pago, «Reintentar» encabeza la fila.
 */
export function botonesEspera(c: CobroQR, botones: readonly BotonQR[]): { principales: BotonQR[]; secundario: BotonQR | null } {
  const hay = (b: BotonQR) => botones.includes(b)
  if (hay('volver') || hay('otro')) return { principales: (['volver', 'otro'] as const).filter(hay), secundario: null }
  if (sinRespuesta(c)) return { principales: (['verificar', 'manual', 'cancelar'] as const).filter(hay), secundario: null }
  return { principales: (['cancelar', 'manual'] as const).filter(hay), secundario: hay('verificar') ? 'verificar' : null }
}

/** Botón gris del pie: «Esperando $X…» mientras sigue la espera; «No cobrado» cuando terminó sin pago. */
export function pieEspera(botones: readonly BotonQR[]): 'esperando' | 'no-cobrado' {
  return botones.includes('volver') ? 'no-cobrado' : 'esperando'
}
