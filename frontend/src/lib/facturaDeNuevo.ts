// «Facturar de nuevo» (RF-38, ADR 0109 y 0124): qué factura anulada se rehace, a nombre de quién y con qué CUIT sale, y
// el pedido con lo que se corrigió. La de un pago digital sale siempre con el CUIT de la cuenta que lo cobró (RN-16).
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import type { ComprobanteVenta, MedioFacturado } from './comprobantesApi'
import { formatearPantalla } from './dinero'
import { nombreDocReceptor, textoCondicion, validarReceptorReenvio } from './pendientes'

export interface CuitDeNuevo {
  cuit: string
  razonSocial: string
  /** Rubros de la venta que ese CUIT no factura (RN-16). */
  rubrosFaltan: string[]
}

export interface OpcionesDeNuevo {
  /** null = la «C» de efectivo o fiado. */
  pagoId: number | null
  medio: MedioFacturado | null
  cuentaNombre: string
  montoCentavos: number
  cuit: string
  receptor: { docTipo: number; docNroEnmascarado: string; condicionIva: number }
  /** Los que se pueden elegir; vacío en un pago digital. */
  cuits: CuitDeNuevo[]
}

interface FacturaJSON {
  pago_id: number | null
  medio: MedioFacturado | ''
  cuenta_nombre: string
  monto_centavos: number
  cuit: string
  receptor: { doc_tipo: number; doc_nro_enmascarado: string; condicion_iva: number }
  cuits: Array<{ cuit: string; razon_social: string; rubros_faltan: string[] }>
}

export async function leerOpcionesDeNuevo(api: Api, ventaId: number): Promise<OpcionesDeNuevo[]> {
  const r = await api.pedir<{ facturas: FacturaJSON[] }>('GET', `/api/ventas/${ventaId}/factura-de-nuevo`)
  if (!Array.isArray(r?.facturas) || r.facturas.length === 0) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
  return r.facturas.map((f) => ({
    pagoId: f.pago_id,
    medio: f.medio === '' ? null : f.medio,
    cuentaNombre: f.cuenta_nombre,
    montoCentavos: f.monto_centavos,
    cuit: f.cuit,
    receptor: { docTipo: f.receptor.doc_tipo, docNroEnmascarado: f.receptor.doc_nro_enmascarado, condicionIva: f.receptor.condicion_iva },
    cuits: f.cuits.map((c) => ({ cuit: c.cuit, razonSocial: c.razon_social, rubrosFaltan: c.rubros_faltan })),
  }))
}

const MEDIOS: Record<MedioFacturado, string> = { TRANSFERENCIA: 'Transferencia', QR: 'QR', TARJETA: 'Tarjeta' }

/** «Transferencia · Banco B · $13.000», o «Efectivo o fiado · $8.000». */
export function textoFacturaDeNuevo(o: Pick<OpcionesDeNuevo, 'medio' | 'cuentaNombre' | 'montoCentavos'>): string {
  return [o.medio === null ? 'Efectivo o fiado' : MEDIOS[o.medio], o.cuentaNombre, formatearPantalla(o.montoCentavos)].filter(Boolean).join(' · ')
}

/**
 * Si se ofrece «Facturar de nuevo»: una venta sin devoluciones con una factura anulada que nada volvió a cubrir. En un
 * pago digital, también con la nota por el total en trámite o rechazada: la ventana dice qué falta. El backend decide.
 */
export function puedeRefacturar(
  venta: { estado: string; conDevoluciones: boolean; refacturableCentavos?: number },
  comprobantes: readonly ComprobanteVenta[],
): boolean {
  if (venta.estado !== 'Confirmada' || venta.conDevoluciones) return false
  // 0 = no queda nada (también lo que ya usó un cobro de cuenta, F-041); sin el dato se deduce de las facturas.
  // También viene 0 cuando la ventana tiene que explicar por qué no: nota de crédito en trámite o rechazada, o un pago
  // digital anulado y sin factura nueva, donde el 0 solo puede ser que la plata puede estar ya facturada (ADR 0114).
  const notaSinTerminar = comprobantes.some((c) => c.tipoCbte === 13 && (c.estado === 'PendienteCAE' || c.estado === 'RechazadaARCA'))
  const pagoAnulado = comprobantes.some(
    (c) =>
      c.tipoCbte === 11 &&
      c.pagoId !== null &&
      c.estado === 'AnuladaConNC' &&
      !comprobantes.some((o) => o.tipoCbte === 11 && o.pagoId === c.pagoId && o.estado !== 'AnuladaConNC' && o.estado !== 'Descartado'),
  )
  if (venta.refacturableCentavos === 0 && !notaSinTerminar && !pagoAnulado) return false
  const facturas = comprobantes.filter((c) => c.tipoCbte === 11)
  const propias = facturas.filter((c) => c.pagoId === null && c.medio === null)
  if (propias.length > 0) {
    const primera = Math.min(...propias.map((c) => c.id))
    const anulado = propias.reduce((t, c) => t + c.ncConCaeCentavos, 0)
    const nuevas = propias.reduce((t, c) => t + (c.id > primera && c.estado !== 'Descartado' ? c.montoCentavos : 0), 0)
    if (anulado > nuevas) return true
  }
  return [...new Set(facturas.map((c) => c.pagoId))].some((pago) => {
    if (pago === null) return false
    const delPago = facturas.filter((c) => c.pagoId === pago && c.estado !== 'Descartado')
    const vigente = delPago.find((c) => c.estado !== 'AnuladaConNC')
    if (vigente === undefined) return delPago.length > 0
    const notas = comprobantes.filter((c) => c.tipoCbte === 13 && c.cbteAsociadoId === vigente.id)
    return notas.reduce((t, c) => t + c.montoCentavos, 0) >= vigente.montoCentavos
  })
}

/** Al anular la factura de un pago digital: si después se puede rehacer (ADR 0124) o no. null = la «C», que no avisa. */
export function avisoNcPago(
  medio: MedioFacturado | null,
  c: { entera: boolean; conDevoluciones: boolean; deCuenta: boolean },
): { tipo: 'info' | 'atencion'; titulo: string; texto: string } | null {
  if (medio === null) return null
  const titulo = `Es la factura de un pago con ${medio === 'QR' ? 'QR' : MEDIOS[medio].toLowerCase()}.`
  return c.entera && !c.conDevoluciones && !c.deCuenta
    ? { tipo: 'info', titulo, texto: 'Cuando ARCA la autorice, vas a poder hacer la factura de nuevo desde esta venta.' }
    : { tipo: 'atencion', titulo, texto: 'Lo que anules no se va a poder volver a facturar desde el sistema.' }
}

/** «DNI *****456 · Consumidor final», o «Consumidor final, sin documento». */
export function textoReceptorDeNuevo(r: OpcionesDeNuevo['receptor']): string {
  if (r.docTipo === 99) return 'Consumidor final, sin documento'
  return `${nombreDocReceptor(r.docTipo)} ${r.docNroEnmascarado} · ${textoCondicion(r.condicionIva)}`
}

/** Rubros a confirmar: solo si se eligió otro CUIT que el de la factura anulada. */
export function rubrosAConfirmar(o: OpcionesDeNuevo, cuit: string): string[] {
  if (cuit === o.cuit) return []
  return o.cuits.find((c) => c.cuit === cuit)?.rubrosFaltan ?? []
}

export interface CorreccionDeNuevo {
  /** null = sale con el mismo cliente. Consumidor final, sin documento, solo en un pago digital. */
  cliente: 'CONSUMIDOR_FINAL' | { docTipo: 80 | 86 | 96; docNro: string; condicionIva: number } | null
  cuit: string
  rubroConfirmado: boolean
}

export type CuerpoDeNuevo = {
  pago_id?: number
  receptor?: { doc_tipo: number; doc_nro: string; condicion_iva: number }
  cuit?: string
  rubro_confirmado?: true
}

/** El cuerpo del pedido (sin el PIN), o qué falta. El backend valida igual. */
export function armarDeNuevo(
  o: OpcionesDeNuevo,
  c: CorreccionDeNuevo,
): { valido: true; cuerpo: CuerpoDeNuevo } | { valido: false; campo: 'documento' | 'cuit'; mensaje: string } {
  const cuerpo: CuerpoDeNuevo = o.pagoId === null ? { cuit: c.cuit } : { pago_id: o.pagoId }
  if (c.cliente === 'CONSUMIDOR_FINAL') cuerpo.receptor = { doc_tipo: 99, doc_nro: '0', condicion_iva: 5 }
  else if (c.cliente !== null) {
    const r = validarReceptorReenvio(c.cliente.docTipo, c.cliente.docNro, c.cliente.condicionIva)
    if (!r.valido) return { valido: false, campo: 'documento', mensaje: r.mensaje }
    cuerpo.receptor = { doc_tipo: r.receptor.docTipo, doc_nro: r.receptor.docNro, condicion_iva: r.receptor.condicionIva }
  }
  if (o.pagoId !== null) return { valido: true, cuerpo }
  if (c.cuit === '') return { valido: false, campo: 'cuit', mensaje: 'Elegí el CUIT que factura.' }
  if (rubrosAConfirmar(o, c.cuit).length > 0) {
    if (!c.rubroConfirmado) return { valido: false, campo: 'cuit', mensaje: 'Confirmá el rubro o elegí otro CUIT.' }
    cuerpo.rubro_confirmado = true
  }
  return { valido: true, cuerpo }
}
