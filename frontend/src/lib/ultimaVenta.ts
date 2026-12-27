// Textos de la tarjeta de la última venta (caja vacía, lienzo CajaVacia; T-DIS-02, decisión 3 del
// relevamiento completo). Con efectivo, el protagonista es el vuelto y el renglón dice lo recibido.
import type { MedioPago, PagoParcialCobro } from './cobro'
import { textoVentaCobrada } from './cobroQR'
import type { ComprobanteVenta } from './comprobantesApi'
import { formatearPantalla } from './dinero'
import { numeroComprobante } from './ventasLista'

/** Un pago de la venta, para nombrarlo en el resumen. */
export interface MedioDeLaVenta {
  medio: MedioPago
  montoCentavos: number
}

export interface DatosUltimaVenta {
  numeroTicket: number | null
  totalCentavos: number
  vueltoCentavos: number
  tuvoEfectivo: boolean
  /** Todos los pagos fueron en efectivo. */
  soloEfectivo?: boolean
  /** Efectivo que entregó el cliente (centavos enteros, lo devuelve el backend al cobrar). */
  efectivoRecibidoCentavos?: number | null
  /** Todos los pagos de la venta, en el orden en que se cobraron (F-004, F-020). Sin el dato, la tarjeta dice lo de antes. */
  medios?: MedioDeLaVenta[]
  /** A quién se le anotó el fiado. */
  fiadoA?: string | null
  /** Se pidió la factura de una venta que no muestra el resumen digital (efectivo o fiado con `C`): se sigue acá (U-052). */
  conFactura?: { ventaId: number }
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
  /** Renglón de arriba, con el tilde: «Venta 12 cobrada» o «Venta 8 fiada». */
  titulo: string
  rotulo: string
  importeCentavos: number
  detalle: string
  /** Un renglón por medio, solo si la venta se pagó con más de uno: «QR $2.700». */
  medios: string[]
}

const NOMBRE_MEDIO: Record<MedioPago, string> = { EFECTIVO: 'Efectivo', TRANSFERENCIA: 'Transferencia', QR: 'QR', TARJETA: 'Tarjeta', FIADO: 'Fiado' }

/** Los pagos de la venta: lo ya cobrado en partes (sin lo pasado a mano, que vuelve en el pedido) y lo de este pedido. */
export function mediosDeLaVenta(parciales: readonly PagoParcialCobro[] | undefined, pagos: readonly MedioDeLaVenta[]): MedioDeLaVenta[] {
  const previos = (parciales ?? []).filter((p) => p.pasadoManual !== true)
  return [...previos, ...pagos].map((p) => ({ medio: p.medio, montoCentavos: p.montoCentavos }))
}

/** Los medios distintos, en orden, con lo que sumó cada uno. */
function porMedio(medios: readonly MedioDeLaVenta[] | undefined): MedioDeLaVenta[] {
  const out: MedioDeLaVenta[] = []
  for (const m of medios ?? []) {
    const ya = out.find((x) => x.medio === m.medio)
    if (ya) ya.montoCentavos += m.montoCentavos
    else out.push({ medio: m.medio, montoCentavos: m.montoCentavos })
  }
  return out
}

function tituloVentaFiada(numeroTicket: number | null): string {
  return textoVentaCobrada(numeroTicket).replace(/cobrada$/, 'fiada')
}

export function textoUltimaVenta(u: DatosUltimaVenta, hora: string): TextoUltimaVenta {
  const total = formatearPantalla(u.totalCentavos)
  const usados = porMedio(u.medios)
  // Con una parte fiada no se cobró todo (N-33).
  const cobrada = textoVentaCobrada(u.numeroTicket) + (usados.length > 1 && usados.some((m) => m.medio === 'FIADO') ? ' en parte' : '')
  // Un fiado no se cobró: se anotó (F-004).
  if (usados.length === 1 && usados[0]?.medio === 'FIADO') {
    const quien = u.fiadoA ? `de ${u.fiadoA}` : 'del cliente'
    return { titulo: tituloVentaFiada(u.numeroTicket), rotulo: `Anotado en la cuenta ${quien}`, importeCentavos: u.totalCentavos, detalle: `Total ${total} · ${hora}`, medios: [] }
  }
  // Con más de un medio se nombra cada uno con su monto (F-020).
  const medios =
    usados.length < 2
      ? []
      : usados.map((m) => `${NOMBRE_MEDIO[m.medio]} ${formatearPantalla(m.montoCentavos)}${m.medio === 'FIADO' && u.fiadoA ? ` · ${u.fiadoA}` : ''}`)
  if (!u.tuvoEfectivo) {
    return { titulo: cobrada, rotulo: cobrada, importeCentavos: u.totalCentavos, detalle: `Total ${total} · ${hora}`, medios }
  }
  const dato = u.efectivoRecibidoCentavos
  if (u.soloEfectivo === true) {
    const recibido = dato ?? u.totalCentavos + u.vueltoCentavos
    return { titulo: cobrada, rotulo: 'Vuelto', importeCentavos: u.vueltoCentavos, detalle: `Total ${total} · pagó ${formatearPantalla(recibido)} en efectivo · ${hora}`, medios }
  }
  // Mixto con el desglose y sin vuelto: «Vuelto $0» parecía plata que faltaba; adelante va el total.
  if (medios.length > 0 && u.vueltoCentavos === 0) {
    return { titulo: cobrada, rotulo: cobrada, importeCentavos: u.totalCentavos, detalle: `Total ${total} · ${hora}`, medios }
  }
  const detalle =
    dato === undefined || dato === null
      ? `Total ${total} · ${hora}`
      : `Total ${total} · pagó ${formatearPantalla(dato)} en efectivo · ${hora}`
  return { titulo: cobrada, rotulo: 'Vuelto', importeCentavos: u.vueltoCentavos, detalle, medios }
}

/** Renglón de la última venta con el ticket vacío (lienzo 64be): «Efectivo · vuelto $4.950». */
export function textoResumenUltima(u: DatosUltimaVenta): string {
  if (u.soloEfectivo === true) return u.vueltoCentavos > 0 ? `Efectivo · vuelto ${formatearPantalla(u.vueltoCentavos)}` : 'Efectivo'
  const usados = porMedio(u.medios)
  if (usados.length === 1 && usados[0]?.medio === 'FIADO') return u.fiadoA ? `Fiado · ${u.fiadoA}` : 'Fiado'
  if (usados.length > 0) return usados.map((m) => NOMBRE_MEDIO[m.medio]).join(' + ')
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

/**
 * El renglón «Factura C» del resumen de una venta con la factura pedida (tecla `C`). El resumen de un cobro digital ya
 * lo tiene: ahí no se repite (U-052).
 */
export function facturaPedidaDe(venta: { id: number; facturarManual?: boolean }, digital: boolean): Pick<DatosUltimaVenta, 'conFactura'> {
  return venta.facturarManual === true && !digital ? { conFactura: { ventaId: venta.id } } : {}
}
