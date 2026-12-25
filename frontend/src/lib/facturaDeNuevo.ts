// «Facturar de nuevo» (RF-38, ADR 0109): a nombre de quién y con qué CUIT sale, y el pedido con lo que se corrigió.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { nombreDocReceptor, textoCondicion, validarReceptorReenvio } from './pendientes'

export interface CuitDeNuevo {
  cuit: string
  razonSocial: string
  /** Rubros de la venta que ese CUIT no factura (RN-16). */
  rubrosFaltan: string[]
}

export interface OpcionesDeNuevo {
  montoCentavos: number
  cuit: string
  receptor: { docTipo: number; docNroEnmascarado: string; condicionIva: number }
  cuits: CuitDeNuevo[]
}

interface Respuesta {
  monto_centavos: number
  cuit: string
  receptor: { doc_tipo: number; doc_nro_enmascarado: string; condicion_iva: number }
  cuits: Array<{ cuit: string; razon_social: string; rubros_faltan: string[] }>
}

export async function leerOpcionesDeNuevo(api: Api, ventaId: number): Promise<OpcionesDeNuevo> {
  const r = await api.pedir<Respuesta>('GET', `/api/ventas/${ventaId}/factura-de-nuevo`)
  if (!r?.receptor || !Array.isArray(r.cuits)) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
  return {
    montoCentavos: r.monto_centavos,
    cuit: r.cuit,
    receptor: { docTipo: r.receptor.doc_tipo, docNroEnmascarado: r.receptor.doc_nro_enmascarado, condicionIva: r.receptor.condicion_iva },
    cuits: r.cuits.map((c) => ({ cuit: c.cuit, razonSocial: c.razon_social, rubrosFaltan: c.rubros_faltan })),
  }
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
  /** null = sale con el mismo cliente. */
  cliente: { docTipo: 80 | 86 | 96; docNro: string; condicionIva: number } | null
  cuit: string
  rubroConfirmado: boolean
}

export type CuerpoDeNuevo = {
  receptor?: { doc_tipo: number; doc_nro: string; condicion_iva: number }
  cuit: string
  rubro_confirmado?: true
}

/** El cuerpo del pedido (sin el PIN), o qué falta. El backend valida igual. */
export function armarDeNuevo(
  o: OpcionesDeNuevo,
  c: CorreccionDeNuevo,
): { valido: true; cuerpo: CuerpoDeNuevo } | { valido: false; campo: 'documento' | 'cuit'; mensaje: string } {
  const cuerpo: CuerpoDeNuevo = { cuit: c.cuit }
  if (c.cliente !== null) {
    const r = validarReceptorReenvio(c.cliente.docTipo, c.cliente.docNro, c.cliente.condicionIva)
    if (!r.valido) return { valido: false, campo: 'documento', mensaje: r.mensaje }
    cuerpo.receptor = { doc_tipo: r.receptor.docTipo, doc_nro: r.receptor.docNro, condicion_iva: r.receptor.condicionIva }
  }
  if (c.cuit === '') return { valido: false, campo: 'cuit', mensaje: 'Elegí el CUIT que factura.' }
  if (rubrosAConfirmar(o, c.cuit).length > 0) {
    if (!c.rubroConfirmado) return { valido: false, campo: 'cuit', mensaje: 'Confirmá el rubro o elegí otro CUIT.' }
    cuerpo.rubro_confirmado = true
  }
  return { valido: true, cuerpo }
}
