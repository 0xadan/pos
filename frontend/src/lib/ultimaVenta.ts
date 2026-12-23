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
}

export interface TextoUltimaVenta {
  rotulo: string
  importeCentavos: number
  detalle: string
}

export function textoUltimaVenta(u: DatosUltimaVenta, hora: string): TextoUltimaVenta {
  const total = formatearPantalla(u.totalCentavos)
  if (!u.tuvoEfectivo) {
    return { rotulo: textoVentaCobrada(u.numeroTicket), importeCentavos: u.totalCentavos, detalle: `Cobrado ${total} · ${hora}` }
  }
  const dato = u.efectivoRecibidoCentavos
  if (u.soloEfectivo === true) {
    const recibido = dato ?? u.totalCentavos + u.vueltoCentavos
    return { rotulo: 'Vuelto', importeCentavos: u.vueltoCentavos, detalle: `Cobrado ${total} · recibió ${formatearPantalla(recibido)} en efectivo · ${hora}` }
  }
  const detalle =
    dato === undefined || dato === null
      ? `Cobrado ${total} · ${hora}`
      : `Cobrado ${total} · recibió ${formatearPantalla(dato)} en efectivo · ${hora}`
  return { rotulo: 'Vuelto', importeCentavos: u.vueltoCentavos, detalle }
}

/** Renglón de la última venta con el ticket vacío (lienzo 64be): «Efectivo · vuelto $4.950». */
export function textoResumenUltima(u: DatosUltimaVenta): string {
  if (u.soloEfectivo === true) return u.vueltoCentavos > 0 ? `Efectivo · vuelto ${formatearPantalla(u.vueltoCentavos)}` : 'Efectivo'
  return u.tuvoEfectivo ? 'Con efectivo' : 'Sin efectivo'
}
