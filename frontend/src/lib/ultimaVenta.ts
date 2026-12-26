// Textos de la tarjeta de la última venta (caja vacía, lienzo CajaVacia; T-DIS-02, decisión 3 del
// relevamiento completo). Con efectivo, el protagonista es el vuelto y el renglón dice lo recibido.
import { textoVentaCobrada } from './cobroQR'
import type { ComprobanteVenta } from './comprobantesApi'
import { formatearPantalla } from './dinero'
import { numeroComprobante } from './ventasLista'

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

/**
 * La factura que muestra «Después de cobrar»: la propia de la venta o, si no hay, la que ya tenía el cobro recibido unido
 * a su pago. Esa, anulada entera con Nota de Crédito, no cuenta: por la venta sale otra (RN-23.3).
 */
export function facturaDespues<T extends Pick<ComprobanteVenta, 'tipoCbte' | 'estado' | 'delCobroRecibido'>>(lista: T[]): T | null {
  const facturas = lista.filter((c) => c.tipoCbte === 11)
  return (
    facturas.find((c) => c.delCobroRecibido !== true) ??
    facturas.find((c) => c.estado !== 'AnuladaConNC') ??
    null
  )
}

/**
 * Renglón «Factura C» de «Después de cobrar» (RF-55). `terminado`: ya no se vuelve a preguntar. Sin comprobante no es
 * que no va a salir: el pedido puede estar esperando (elegir la transferencia, el punto de venta) y salir solo después.
 * `imprime` en false: la factura sale igual, pero no en papel. La del cobro recibido ya estaba: ni sale otra ni se imprime.
 */
export function estadoFacturaDespues(
  factura: Pick<ComprobanteVenta, 'estado' | 'puntoVenta' | 'numero' | 'delCobroRecibido'> | null,
  terminado: boolean,
  imprime = true,
): { tono: 'listo' | 'atencion' | 'error' | 'espera'; texto: string } {
  const saliendo = { tono: 'espera', texto: imprime ? 'Saliendo: se imprime sola en unos segundos' : 'Saliendo…' } as const
  if (factura === null) return terminado ? { tono: 'atencion', texto: 'Todavía no salió: mirala en Facturas' } : saliendo
  if (factura.estado === 'RechazadaARCA') return { tono: 'error', texto: 'Rechazada: resolvela en Facturas' }
  if (factura.delCobroRecibido === true) {
    if (factura.estado === 'PendienteCAE') return { tono: 'espera', texto: 'Ya estaba pedida: sale sola cuando ARCA responda' }
    if (factura.estado === 'Descartado') return { tono: 'atencion', texto: 'La factura de este cobro se descartó' }
  }
  if (factura.estado !== 'PendienteCAE') {
    const numero = factura.numero !== null ? numeroComprobante(factura.puntoVenta, factura.numero) : ''
    if (factura.delCobroRecibido === true) return { tono: 'listo', texto: `Ya estaba facturada · ${numero}` }
    return { tono: 'listo', texto: `Factura C ${numero} · lista` }
  }
  return terminado ? { tono: 'espera', texto: 'En trámite: sale sola cuando ARCA responda' } : saliendo
}
