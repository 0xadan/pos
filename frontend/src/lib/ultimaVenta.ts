// Textos de la tarjeta de la última venta (caja vacía, lienzo CajaVacia; T-DIS-02, decisión 3 del
// relevamiento completo). Con efectivo, el protagonista es el vuelto y el renglón dice lo recibido.
import { textoVentaCobrada } from './cobroQR'
import { formatearPantalla } from './dinero'

export interface DatosUltimaVenta {
  numeroTicket: number | null
  totalCentavos: number
  vueltoCentavos: number
  tuvoEfectivo: boolean
  /** Todos los pagos fueron en efectivo. */
  soloEfectivo?: boolean
  /** Efectivo que entregó el cliente (centavos enteros, lo devuelve el backend al cobrar). */
  efectivoRecibidoCentavos?: number | null
  /** Solo si la venta se pagó entera con un medio digital: lo que muestra «Después de cobrar» (RF-55). */
  digital?: {
    ventaId: number
    medio: 'QR' | 'TARJETA' | 'TRANSFERENCIA'
    cuenta: string
    /** Confirmado por Mercado Pago (no anotado a mano). */
    automatico: boolean
  }
}

export interface TextoUltimaVenta {
  rotulo: string
  importeCentavos: number
  detalle: string
}

export function textoUltimaVenta(u: DatosUltimaVenta, hora: string): TextoUltimaVenta {
  const total = formatearPantalla(u.totalCentavos)
  if (!u.tuvoEfectivo) {
    return { rotulo: textoVentaCobrada(u.numeroTicket), importeCentavos: u.totalCentavos, detalle: `Total ${total} · ${hora}` }
  }
  const dato = u.efectivoRecibidoCentavos
  if (u.soloEfectivo === true) {
    const recibido = dato ?? u.totalCentavos + u.vueltoCentavos
    return { rotulo: 'Vuelto', importeCentavos: u.vueltoCentavos, detalle: `Total ${total} · pagó ${formatearPantalla(recibido)} en efectivo · ${hora}` }
  }
  const detalle =
    dato === undefined || dato === null
      ? `Total ${total} · ${hora}`
      : `Total ${total} · pagó ${formatearPantalla(dato)} en efectivo · ${hora}`
  return { rotulo: 'Vuelto', importeCentavos: u.vueltoCentavos, detalle }
}

/** Renglón de la última venta con el ticket vacío (lienzo 64be): «Efectivo · vuelto $4.950». */
export function textoResumenUltima(u: DatosUltimaVenta): string {
  if (u.soloEfectivo === true) return u.vueltoCentavos > 0 ? `Efectivo · vuelto ${formatearPantalla(u.vueltoCentavos)}` : 'Efectivo'
  return u.tuvoEfectivo ? 'Con efectivo' : 'Sin efectivo'
}
