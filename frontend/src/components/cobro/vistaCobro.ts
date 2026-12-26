// Textos y filas del cobro (lienzo «POS desde cero», K-*): derivados puros de lo que ModalCobro ya calculó. Todo en
// centavos enteros; acá no se valida ni se cobra nada (RF-06, RF-53, RN-04).
import type { CuentaCobro, MedioPago } from '../../lib/cobro'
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

/** La frase de la factura según el medio que se ve. */
export function textoFactura(e: {
  medio: MedioPago
  estado: 'auto' | 'si' | 'parte' | 'no'
  facturar: boolean
  montoCentavos: number | null
  recargoCentavos: number
  razonSocial: string | undefined
}): { titulo: string; texto: string } {
  const recargo = e.medio === 'TARJETA' ? e.recargoCentavos : 0
  const porTotal = e.montoCentavos === null ? '' : ` por ${formatearPantalla(e.montoCentavos + recargo)}`
  if (esDigital(e.medio)) {
    const a = e.razonSocial ? `, a nombre de ${e.razonSocial}` : ''
    if (e.estado === 'parte') {
      return { titulo: 'Se factura la parte digital:', texto: `Factura C${porTotal}${a}.` }
    }
    return { titulo: 'Se factura sola:', texto: `Factura C${porTotal}${recargo > 0 ? ', con el recargo incluido' : ''}${a}.` }
  }
  if (e.facturar) return { titulo: 'Con factura:', texto: `Factura C${porTotal}.` }
  if (e.medio === 'FIADO') return { titulo: 'Sin factura.', texto: 'El fiado se factura cuando lo paga.' }
  return { titulo: 'Sin factura.', texto: '' }
}

/** Lo que distingue a la cuenta: la terminal (Point) o el alias, y el negocio que factura si se sabe. */
export function detalleCuenta(c: CuentaCobro, conPoint: boolean, razonSocial: string | undefined): string {
  const dato = conPoint ? (c.terminalId ? `Terminal ${c.terminalId}` : '') : (c.alias ?? c.cvu ?? '')
  return [dato, razonSocial ? `factura ${razonSocial}` : ''].filter((x) => x !== '').join(' · ')
}
