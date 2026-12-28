// Aspecto de la espera de un cobro (QR, transferencia, Point), sin DOM. Láminas K-Espera-* del lienzo «POS desde
// cero» (T-CERO-03). Solo presentación: el estado sale del cobro que manda el backend. Nunca solo color: cada tono
// lleva su ícono y su título (ADR 0028). Sin respuesta, el título dice el problema («Mercado Pago no responde»).
import { ventanaTerminada, type BotonQR, type CobroQR } from './cobroQR'
import { formatearPantalla } from './dinero'

export type TonoEspera = 'espera' | 'aviso' | 'error'
export interface VisualEspera {
  tono: TonoEspera
  titulo: string
  /** Texto bajo el título; si hay `destacado` (alias o CVU), va pegado al final y lleva el punto. */
  texto: string
  destacado: string
}

/** Adónde transfiere el cliente (solo transferencia). */
export interface DestinoTransferencia {
  alias?: string | null
  cvu?: string | null
}

/** Mercado Pago no contesta. Con `revisarPago` sí contestó (el pago no sirve): no es falta de respuesta. */
const sinRespuesta = (c: CobroQR): boolean => c.sinConexion && !c.revisarPago

/** Vencido o rechazado: el cobro terminó sin pago (la transferencia nunca termina así: sigue buscando). */
function terminoSinPago(c: CobroQR): 'Vencido' | 'Rechazado' | null {
  if (c.medio === 'TRANSFERENCIA') return null
  return c.estado === 'Vencido' || c.estado === 'Rechazado' ? c.estado : null
}

export const NO_SE_PUDO_CANCELAR = 'No se pudo cancelar'

/** El error de «Cancelar el cobro» sin respuesta de Mercado Pago, con dónde mirar si se pagó. Otro error queda igual. */
export function errorAlCancelar(mensaje: string, medio: CobroQR['medio']): string {
  if (!mensaje.startsWith('Mercado Pago no responde')) return mensaje
  const donde = medio === 'POINT' ? 'Fijate en la terminal.' : 'Miralo en el celular del cliente.'
  return `${NO_SE_PUDO_CANCELAR}: Mercado Pago no responde. ${donde}`
}

/** Franja amarilla: qué se está cobrando. */
export function tituloBanda(c: CobroQR): string {
  const fin = terminoSinPago(c) !== null
  if (c.medio === 'TRANSFERENCIA') return 'A cobrar por transferencia'
  if (c.medio === 'POINT') return fin ? 'A cobrar con tarjeta' : 'Esperando el pago con tarjeta'
  return fin ? 'A cobrar con QR' : 'Esperando el pago con QR'
}

export function estadoVisualEspera(c: CobroQR, ahoraMs: number, destino: DestinoTransferencia = {}): VisualEspera {
  const ver = (tono: TonoEspera, titulo: string, texto: string, destacado = ''): VisualEspera => ({ tono, titulo, texto, destacado })
  const fin = terminoSinPago(c)
  if (fin === 'Rechazado') {
    if (c.cuotasRechazadas === true) {
      return ver('error', `Mercado Pago rechazó el cobro en ${c.cuotas} cuotas`, 'No se cobró nada. Probá con otra cantidad u otro medio.')
    }
    return c.medio === 'POINT'
      ? ver('error', 'El Point rechazó la tarjeta', 'No se cobró nada. Probá con otra tarjeta u otro medio.')
      : ver('error', 'Mercado Pago rechazó el pago', 'El cliente puede probar con otra tarjeta o cuenta.')
  }
  if (fin === 'Vencido') {
    return c.medio === 'POINT'
      ? ver('error', 'El cobro en el Point venció', 'No se cobró nada. Fijate si la terminal está prendida.')
      : ver('error', 'El QR venció sin pago', 'No se cobró nada. Podés cobrar de nuevo o elegir otro medio acá arriba.')
  }
  if (sinRespuesta(c)) {
    const texto =
      c.medio === 'TRANSFERENCIA'
        ? 'No sabemos si llegó. Miralo en el celular del cliente antes de seguir.'
        : c.medio === 'POINT'
          ? 'No sabemos si pagó. Fijate en la terminal antes de seguir.'
          : 'No sabemos si pagó. Miralo en el celular del cliente antes de seguir.'
    return ver('aviso', 'Mercado Pago no responde', texto)
  }
  if (c.limitado) return ver('aviso', 'Mercado Pago pide esperar un momento', 'No hace falta tocar nada.')
  if (c.revisarPago) return ver('aviso', 'Revisá el pago', 'El cobro sigue esperando.')
  // «Creado»: Mercado Pago todavía no tomó el cobro, el cliente no ve nada.
  if (c.estado === 'Creado' && c.medio !== 'TRANSFERENCIA' && !c.cancelacionPendiente) return ver('espera', 'Preparando el cobro…', '')
  if (c.medio === 'POINT') {
    return c.cancelacionPendiente
      ? ver('espera', 'Cancelando en el Point…', 'Confirmando la cancelación con Mercado Pago.')
      : ver('espera', 'Pasá la tarjeta por el Point', 'Seguí las instrucciones de la terminal.')
  }
  if (c.medio === 'QR') {
    return ver(
      'espera',
      'Que escanee el QR de la caja',
      `Le aparece ${formatearPantalla(c.montoCentavos)} en el celular. Cuando paga, la venta se cierra sola.`,
    )
  }
  if (ventanaTerminada(c, ahoraMs)) return ver('aviso', 'No apareció', 'Si ya la mandó, miralo en su celular y cargala a mano.')
  const cuenta = destino.alias || destino.cvu
  return cuenta ? ver('espera', 'Todavía no llegó', 'Que transfiera el monto exacto a ', cuenta) : ver('espera', 'Todavía no llegó', 'Que transfiera el monto exacto.')
}

/** Texto de cada botón de la espera, como el lienzo. */
export function textoBotonEspera(c: CobroQR, b: BotonQR): string {
  switch (b) {
    case 'cancelar':
      return 'Cancelar el cobro'
    case 'manual':
      return 'Ya pagó: cargar a mano'
    case 'verificar':
      return 'Revisar ahora'
    case 'otro':
      if (c.medio === 'POINT') return 'Cobrar de nuevo con el Point'
      return c.medio === 'QR' ? 'Cobrar de nuevo con QR' : 'Buscar de nuevo'
    case 'volver':
      return 'Volver al ticket'
  }
}

/** Reparte los botones de la espera: «Revisar ahora» y cargar a mano en el cuerpo; el resto, en el pie. */
export function botonesEspera(botones: readonly BotonQR[]): { cuerpo: BotonQR[]; pie: BotonQR[] } {
  const hay = (b: BotonQR) => botones.includes(b)
  return { cuerpo: (['verificar', 'manual'] as const).filter(hay), pie: (['cancelar', 'volver', 'otro'] as const).filter(hay) }
}
