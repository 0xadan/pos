// Textos y filas del cobro (lienzo «POS desde cero», K-*): derivados puros de lo que ModalCobro ya calculó. Todo en
// centavos enteros; acá no se valida ni se cobra nada (RF-06, RF-53, RN-04).
import type { CuentaCobro, MedioPago } from '../../lib/cobro'
import { formatearPantalla } from '../../lib/dinero'
import { etiquetaMedio } from '../../lib/resumenMixto'

const esDigital = (m: MedioPago): boolean => m === 'TRANSFERENCIA' || m === 'QR' || m === 'TARJETA'

export interface Banda {
  rotulo: string
  nota: string
  importe: string
  /** Con recargo de tarjeta: de qué se compone. */
  ticket: string | null
  recargo: string | null
  totalTicket: string | null
  digital: boolean
}

/** La franja amarilla: lo que se cobra con el medio que se ve (con su recargo de tarjeta). */
export function bandaCobro(e: {
  medio: MedioPago | null
  enPartes: boolean
  numeroParte: number
  montoParteCentavos: number | null
  recargoParteCentavos: number
  aCobrarCentavos: number
  recargoTotalCentavos: number
  totalFinalCentavos: number
  articulos: number | null
}): Banda {
  const m = e.medio
  const recargo = m === 'TARJETA' ? e.recargoParteCentavos : 0
  const conRecargo = e.enPartes ? (e.montoParteCentavos ?? 0) + recargo : e.aCobrarCentavos + e.recargoTotalCentavos
  const digital = m !== null && esDigital(m)
  let rotulo = 'A cobrar'
  if (e.enPartes) rotulo = `A cobrar ahora · parte ${e.numeroParte}`
  else if (m === 'FIADO') rotulo = 'Se anota en la cuenta'
  else if (digital) rotulo = m === 'QR' ? 'A cobrar con QR' : m === 'TARJETA' ? 'A cobrar con tarjeta' : 'A cobrar por transferencia'
  let nota = ''
  if (m === 'TRANSFERENCIA') nota = 'monto exacto'
  else if (e.enPartes && m === 'TARJETA' && recargo === 0) nota = 'sin recargo'
  else if (!e.enPartes && !digital && m !== 'FIADO' && e.articulos !== null) nota = e.articulos === 1 ? '1 artículo' : `${e.articulos} artículos`
  const hayRecargo = !e.enPartes && conRecargo > e.aCobrarCentavos
  return {
    rotulo,
    nota,
    importe: formatearPantalla(conRecargo),
    ticket: hayRecargo ? formatearPantalla(e.totalFinalCentavos) : null,
    recargo: hayRecargo ? formatearPantalla(conRecargo - e.aCobrarCentavos) : null,
    totalTicket: e.enPartes ? null : formatearPantalla(e.totalFinalCentavos),
    digital: digital && !e.enPartes,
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
  hayEfectivo: boolean
}): { titulo: string; texto: string } {
  const recargo = e.medio === 'TARJETA' ? e.recargoCentavos : 0
  const porTotal = e.montoCentavos === null ? '' : ` por ${formatearPantalla(e.montoCentavos + recargo)}`
  if (esDigital(e.medio)) {
    const a = e.razonSocial ? `, a nombre de ${e.razonSocial}` : ''
    if (e.estado === 'parte') {
      return { titulo: 'Se factura la parte digital:', texto: `Factura C${porTotal}${a}.${e.hayEfectivo ? ' El efectivo no se factura.' : ''}` }
    }
    return { titulo: 'Se factura sola:', texto: `Factura C${porTotal}${recargo > 0 ? ', con el recargo incluido' : ''}${a}.` }
  }
  if (e.facturar) return { titulo: 'Con factura:', texto: `Factura C${porTotal}.` }
  if (e.medio === 'FIADO') return { titulo: 'Sin factura.', texto: 'El fiado se factura cuando lo paga.' }
  return { titulo: 'Sin factura.', texto: 'El efectivo no se factura salvo que la pida.' }
}

export interface FilaParte {
  clave: string
  medio: MedioPago
  titulo: string
  importe: string
  estado: 'Cargada' | 'Cobrada' | 'Por cobrar' | ''
  elegida: boolean
  /** null: ya cobrada, no se toca. */
  tramoId: number | null
}

/** Las partes del pago: primero las ya cobradas, después las de este cobro. */
export function filasPartes(
  aprobados: readonly { medio: MedioPago; montoCentavos: number }[],
  tramos: readonly { id: number; medio: MedioPago; montoCentavos: number | null; integrado: boolean }[],
  visibleId: number | null,
): FilaParte[] {
  const cobradas = aprobados.map<FilaParte>((p, i) => ({
    clave: `p${i}`,
    medio: p.medio,
    titulo: `${i + 1} · ${etiquetaMedio(p.medio)}`,
    importe: formatearPantalla(p.montoCentavos),
    estado: 'Cobrada',
    elegida: false,
    tramoId: null,
  }))
  const porCobrar = tramos.map<FilaParte>((t, i) => ({
    clave: `t${t.id}`,
    medio: t.medio,
    titulo: `${aprobados.length + i + 1} · ${etiquetaMedio(t.medio)}`,
    importe: formatearPantalla(t.montoCentavos ?? 0),
    estado: t.id === visibleId ? '' : t.integrado ? 'Por cobrar' : 'Cargada',
    elegida: t.id === visibleId,
    tramoId: t.id,
  }))
  return [...cobradas, ...porCobrar]
}

/** Lo que distingue a la cuenta: la terminal (Point) o el alias, y el negocio que factura si se sabe. */
export function detalleCuenta(c: CuentaCobro, conPoint: boolean, razonSocial: string | undefined): string {
  const dato = conPoint ? (c.terminalId ? `Terminal ${c.terminalId}` : '') : (c.alias ?? c.cvu ?? '')
  return [dato, razonSocial ? `factura ${razonSocial}` : ''].filter((x) => x !== '').join(' · ')
}
