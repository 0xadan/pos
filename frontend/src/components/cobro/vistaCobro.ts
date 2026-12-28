// Textos y filas del cobro (lienzo «POS desde cero», K-*): derivados puros de lo que ModalCobro ya calculó. Todo en
// centavos enteros; acá no se valida ni se cobra nada (RF-06, RF-53, RN-04).
import type { CuentaCobro, MedioPago } from '../../lib/cobro'
import { AVISO_COBRO_SIN_RESPUESTA } from '../../lib/cobro'
import { MENSAJE_SIN_CONEXION } from '../../lib/api'
import { formatearPantalla } from '../../lib/dinero'

const esDigital = (m: MedioPago): boolean => m === 'TRANSFERENCIA' || m === 'QR' || m === 'TARJETA'

export interface Banda {
  rotulo: string
  nota: string
  importe: string
  /** Con recargo de tarjeta: de qué se compone. */
  ticket: string | null
  recargo: string | null
  totalTicket: string
}

/** La franja amarilla: lo que falta cobrar (con el recargo de la tarjeta que lo cubre). */
export function bandaCobro(e: {
  /** Hay pagos cobrados o anotados además del que se ve. */
  conPagos: boolean
  faltaCentavos: number
  recargoCentavos: number
  totalFinalCentavos: number
  articulos: number | null
}): Banda {
  const falta = Math.max(0, e.faltaCentavos)
  const conRecargo = e.recargoCentavos > 0
  return {
    rotulo: e.conPagos ? 'Falta cobrar' : 'A cobrar',
    nota: e.conPagos || e.articulos === null ? '' : e.articulos === 1 ? '1 artículo' : `${e.articulos} artículos`,
    importe: formatearPantalla(falta + e.recargoCentavos),
    ticket: conRecargo ? formatearPantalla(falta) : null,
    recargo: conRecargo ? formatearPantalla(e.recargoCentavos) : null,
    totalTicket: formatearPantalla(e.totalFinalCentavos),
  }
}

/** El efectivo y el fiado se facturan solo si se pide (RN-04): su renglón lleva la casilla «Pedir factura». */
export const ofreceFacturaEnCobro = (medio: MedioPago | null): boolean => medio === 'EFECTIVO' || medio === 'FIADO'

/**
 * Por cuánto sale la Factura C pedida (RN-04): el efectivo y el fiado de la venta van juntos en un solo comprobante.
 * null si alguna de esas partes todavía no tiene importe.
 */
export function montoFacturaPedida(partes: readonly { medio: MedioPago; montoCentavos: number | null }[]): number | null {
  let suma = 0
  for (const p of partes) {
    if (!ofreceFacturaEnCobro(p.medio)) continue
    if (p.montoCentavos === null) return null
    suma += p.montoCentavos
  }
  return suma
}

/** La frase de la factura según el medio que se ve. */
export function textoFactura(e: {
  medio: MedioPago
  estado: 'auto' | 'si' | 'parte' | 'no'
  facturar: boolean
  montoCentavos: number | null
  recargoCentavos: number
  razonSocial: string | undefined
  /** false: al negocio de la cuenta elegida le falta el certificado o el punto de venta; sin dato, no se sabe. */
  negocioListo?: boolean
  /** El Dueño puede completar la facturación del negocio: se le dice qué falta. */
  esDueno?: boolean
}): { titulo: string; texto: string; pendiente: boolean } {
  const recargo = e.medio === 'TARJETA' ? e.recargoCentavos : 0
  const porTotal = e.montoCentavos === null ? '' : ` por ${formatearPantalla(e.montoCentavos + recargo)}`
  if (esDigital(e.medio)) {
    if (e.negocioListo === false) {
      const texto = e.esDueno
        ? 'al negocio de esta cuenta le falta el certificado o el punto de venta de ARCA.'
        : 'falta terminar la facturación de este negocio. Avisale al Dueño.'
      return { titulo: 'La factura queda pendiente:', texto, pendiente: true }
    }
    const a = e.razonSocial ? `, a nombre de ${e.razonSocial}` : ''
    if (e.estado === 'parte') {
      return { titulo: 'Se factura la parte digital:', texto: `Factura C${porTotal}${a}.`, pendiente: false }
    }
    return { titulo: 'Se factura sola:', texto: `Factura C${porTotal}${recargo > 0 ? ', con el recargo incluido' : ''}${a}.`, pendiente: false }
  }
  if (e.facturar) return { titulo: '', texto: `Factura C${porTotal}.`, pendiente: false }
  if (e.medio === 'FIADO') return { titulo: 'Sin factura.', texto: 'El fiado se factura al pagarlo con QR, tarjeta o transferencia. En efectivo, solo si lo piden.', pendiente: false }
  return { titulo: 'Sin factura.', texto: '', pendiente: false }
}

/**
 * Si el negocio de ese CUIT puede facturar ya: está entre los que tienen certificado y punto de venta.
 * undefined cuando no se sabe (no llegó la aptitud, o la cuenta no tiene CUIT a la vista).
 */
export function negocioListoParaFacturar(cuit: string | undefined, listos: readonly { cuit: string }[] | undefined): boolean | undefined {
  if (listos === undefined || cuit === undefined || cuit === '') return undefined
  return listos.some((c) => c.cuit === cuit)
}

/** Lo que distingue a la cuenta: la terminal (Point) o el alias, y el negocio que factura si se sabe. */
export function detalleCuenta(c: CuentaCobro, conPoint: boolean, razonSocial: string | undefined): string {
  const dato = conPoint ? (c.terminalId ? `Terminal ${c.terminalId}` : '') : (c.alias ?? c.cvu ?? '')
  return [dato, razonSocial ? `factura ${razonSocial}` : ''].filter((x) => x !== '').join(' · ')
}

/** El verbo del botón principal. Nunca nombra un medio digital distinto del que se está cargando (U-114). */
export function etiquetaPrincipal(e: {
  /** Sin medio en el panel y con pagos anotados, o los montos no suman: el botón está apagado. */
  noSuma: boolean
  soloFiado: boolean
  visible: MedioPago | null
  visibleEsElPedido: boolean
  /** El pago que se manda por Mercado Pago al confirmar, con el recargo incluido. */
  pedido: { medio: MedioPago; centavos: number } | null
  hayAnotados: boolean
}): string {
  // Cuánto falta o sobra lo dice el recuadro, una sola vez.
  if (e.noSuma) return 'Cobrar'
  if (e.pedido !== null) {
    if (e.visible !== null && esDigital(e.visible) && !e.visibleEsElPedido) return 'Cobrar'
    // Con otros pagos en la venta, el botón dice cuánto se pide por Mercado Pago.
    const cuanto = e.hayAnotados ? ` ${formatearPantalla(e.pedido.centavos)}` : ''
    if (e.pedido.medio === 'TARJETA') return `Cobrar${cuanto} con el Point`
    return e.pedido.medio === 'QR' ? `Cobrar${cuanto} con QR` : 'Esperar transferencia'
  }
  return e.soloFiado ? 'Anotar en su cuenta' : 'Cobrar'
}

/**
 * El error del cobro tal como se lee. Si se cortó la conexión con el cobro ya mandado (`mandado`), el pedido pudo entrar
 * igual: dice lo mismo que el aviso de la caja, que queda tapado por la ventana. Si no, solo que hay que esperar (U-005).
 */
export function textoErrorCobro(error: string, mandado: boolean): string {
  if (error !== MENSAJE_SIN_CONEXION) return error
  return mandado ? AVISO_COBRO_SIN_RESPUESTA : `${error} Esperá a que vuelva antes de cobrar.`
}
