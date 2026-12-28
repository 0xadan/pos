// T-DIS-01 Tanda 3. RF-54 RN-09 RN-11 RN-16 CP-28 ADR-0041.
// Derivados fiscales del modal de cobro (receptor, rubros, tope, aviso pendiente) como
// funciones de entrada -> salida; el componente los envuelve en `$derived`. Centavos int64.
import {
  avisoRubro,
  avisoRubroC,
  CODIGO_RUBRO_C,
  exigeReceptor,
  validarDocumento,
  type AptitudCobro,
  type MedioPago,
  type ReceptorCobro,
} from './cobro'
import type { CuitFacturable } from './ticket'
import { avisoNivelCuit, type NivelTope } from './topeVista'
import type { ErrorCobro } from './tramosCobro'

export interface TramoDigital {
  id: number
  cuentaId: number | null
}

export interface AvisoPendiente {
  tramoId: number | null
  cuentaId: number | null
  texto: string
}

/** CUIT de la factura C (efectivo/fiado): el elegido o el único apto (RN-16). */
export function cuitDeC(cuitElegido: string, facturables: { cuit: string }[]): string {
  return cuitElegido !== '' ? cuitElegido : facturables.length === 1 ? facturables[0].cuit : ''
}

/** T-PC3-09: aviso de nivel del tope para los CUIT que van a facturar este cobro (informativo). */
export function avisosTope(e: {
  aptitud: AptitudCobro | null
  digitales: TramoDigital[]
  facturar: boolean
  cuitC: string
  cuitsFacturables: CuitFacturable[]
}): Array<{ cuit: string; nivel: NivelTope; texto: string }> {
  const { aptitud } = e
  if (aptitud === null) return []
  const cuits: string[] = []
  for (const t of e.digitales) {
    const c = aptitud.cuentas.find((a) => a.id === t.cuentaId)?.cuit
    if (c !== undefined && !cuits.includes(c)) cuits.push(c)
  }
  if (e.facturar && e.cuitC !== '' && !cuits.includes(e.cuitC)) cuits.push(e.cuitC)
  const lista: Array<{ cuit: string; nivel: NivelTope; texto: string }> = []
  for (const cuit of cuits) {
    const n = aptitud.topesMonotributo.find((x) => x.cuit === cuit)
    const texto = n === undefined ? null : avisoNivelCuit(cuit, n.nivel, n.porcentajePB, e.cuitsFacturables.find((f) => f.cuit === cuit)?.razonSocial)
    if (n !== undefined && texto !== null) lista.push({ cuit, nivel: n.nivel, texto })
  }
  return lista
}

/**
 * Primer aviso de rubro sin confirmar: el de un tramo digital (cuenta no apta, RF-54, CP-28) o, si el backend dijo
 * `rubro_no_habilitado_c`, el de la C (CUIT sin el rubro, RN-16). `tramoId` null = es el aviso de la C.
 */
export function avisoPendiente(e: {
  aptitud: AptitudCobro | null
  digitales: TramoDigital[]
  cuentasConfirmadas: number[]
  codigoErrorExterno: string | null
  facturar: boolean
  cuitC: string
  cuitsCConfirmados: string[]
}): AvisoPendiente | null {
  const { aptitud } = e
  if (aptitud !== null) {
    for (const t of e.digitales) {
      if (t.cuentaId === null || e.cuentasConfirmadas.includes(t.cuentaId)) continue
      const ap = aptitud.cuentas.find((a) => a.id === t.cuentaId)
      if (ap === undefined || ap.apta) continue
      const texto = avisoRubro(ap.faltantes, aptitud.rubros)
      if (texto !== null) return { tramoId: t.id, cuentaId: t.cuentaId, texto }
    }
  }
  if (e.codigoErrorExterno === CODIGO_RUBRO_C && e.facturar && e.cuitC !== '' && !e.cuitsCConfirmados.includes(e.cuitC)) {
    return { tramoId: null, cuentaId: null, texto: avisoRubroC(e.cuitC) }
  }
  return null
}

/** Cuentas de los tramos digitales confirmadas con «Cobrar igual» (solo las que no eran aptas). */
export function rubrosConfirmados(digitales: TramoDigital[], cuentasConfirmadas: number[], aptitud: AptitudCobro | null): number[] {
  const ids: number[] = []
  for (const t of digitales) {
    if (t.cuentaId === null || ids.includes(t.cuentaId)) continue
    if (cuentasConfirmadas.includes(t.cuentaId) && aptitud?.cuentas.find((a) => a.id === t.cuentaId)?.apta === false) ids.push(t.cuentaId)
  }
  return ids
}

export function rubrosConfirmadosC(facturar: boolean, cuitC: string, cuitsCConfirmados: string[]): string[] {
  return facturar && cuitC !== '' && cuitsCConfirmados.includes(cuitC) ? [cuitC] : []
}

/** RN-09: el mayor comprobante (digital con recargo, o la parte C = efectivo + fiado), en centavos. */
export function montoComprobante(e: {
  digitales: { medio: MedioPago; montoCentavos: number | null; recargoCentavos: number | null }[]
  facturar: boolean
  efectivoCentavos: number | null
  fiadoCentavos: number | null
}): number {
  let mayor = 0
  for (const t of e.digitales) {
    const monto = (t.montoCentavos ?? 0) + (t.medio === 'TARJETA' ? (t.recargoCentavos ?? 0) : 0)
    if (monto > mayor) mayor = monto
  }
  if (e.facturar) mayor = Math.max(mayor, (e.efectivoCentavos ?? 0) + (e.fiadoCentavos ?? 0))
  return mayor
}

export function derivarReceptor(e: {
  aptitud: AptitudCobro | null
  receptorForzado: boolean
  receptorAbierto: boolean
  hayComprobante: boolean
  montoComprobanteCentavos: number
  docTipo: 80 | 86 | 96
  docNro: string
  condicionIva: string
  /** Se tocó «Cambiar» sobre el documento ya guardado en la venta: vuelve a valer lo cargado en la pantalla. */
  corrigiendo?: boolean
}): { obligatorio: boolean; visible: boolean; bloquea: boolean; aEnviar: ReceptorCobro | undefined } {
  const { aptitud } = e
  const obligatorio = e.receptorForzado || (aptitud !== null && exigeReceptor(e.montoComprobanteCentavos, aptitud.topeCentavos))
  // Si el backend dijo `falta_receptor` el bloque se muestra aunque la aptitud no haya cargado (offline) o vaya vieja (F5).
  const visible = e.receptorForzado || (aptitud !== null && (aptitud.receptorFijado === null || e.corrigiendo === true) && e.hayComprobante && (obligatorio || e.receptorAbierto))
  const doc = validarDocumento(e.docTipo, e.docNro)
  const bloquea = visible && !doc.valido && (obligatorio || e.docNro.trim() !== '')
  const aEnviar = !visible || !doc.valido ? undefined : { docTipo: doc.docTipo, docNro: doc.docNro, condicionIva: Number(e.condicionIva) }
  return { obligatorio, visible, bloquea, aEnviar }
}

/** El documento se corrige solo mientras no se cobró ninguna parte: todas las facturas de la venta van al mismo nombre. */
export const puedeCambiarDocumento = (cobradoCentavos: number): boolean => cobradoCentavos === 0

/**
 * «Identificar cliente» sin documento; con uno ya cargado queda «Cliente: DNI …» y al lado «Cambiar» (U-115): un
 * documento mal tipeado se corrige antes de cobrar, porque la factura sale a ese número.
 */
export const ofrecerIdentificar = (
  identificable: boolean,
  receptor: { aEnviar: ReceptorCobro | undefined },
  cobradoCentavos = 0,
): 'identificar' | 'cambiar' | null =>
  !identificable ? null : receptor.aEnviar === undefined ? 'identificar' : puedeCambiarDocumento(cobradoCentavos) ? 'cambiar' : null

export function faltaAlgoFiscal(aviso: object | null, receptorBloquea: boolean): boolean {
  return aviso !== null || receptorBloquea
}

/** Qué impide confirmar: el aviso de rubro va antes que el receptor. */
export function errorFiscalAlConfirmar(e: { avisoPendiente: object | null; receptorBloquea: boolean; docNro: string }): ErrorCobro | null {
  if (e.avisoPendiente !== null) return { mensaje: 'Elegí otra cuenta o tocá «Cobrar igual».', selector: '[data-testid="aviso-rubro"] button' }
  if (e.receptorBloquea) {
    const mensaje = e.docNro.trim() === '' ? 'Pedí DNI, CUIT o CUIL del cliente.' : 'Revisá el documento del cliente.'
    return { mensaje, selector: '[data-testid="bloque-receptor"] input' }
  }
  return null
}

const ERRORES_DEL_DOCUMENTO = ['Pedí DNI, CUIT o CUIL del cliente.', 'Revisá el documento del cliente.']

/** En los datos del cliente, lo del documento va debajo de Número y no en la franja (U-097). */
export function errorDelNumero(errorVisible: string | null, errorDoc: string | null): { campo: string | null; franja: boolean } {
  const delDocumento = errorVisible !== null && ERRORES_DEL_DOCUMENTO.includes(errorVisible)
  return { campo: errorDoc ?? (delDocumento ? errorVisible : null), franja: errorVisible !== null && !delDocumento }
}

export function errorCuitFactura(pedirCuitFactura: boolean, cuitFacturaElegido: string): ErrorCobro | null {
  return pedirCuitFactura && cuitFacturaElegido === ''
    ? { mensaje: MENSAJE_SIN_NEGOCIO, selector: '[data-testid="selector-cuit-factura"]' }
    : null
}

/** Va debajo del campo del negocio, no en la franja. */
export const MENSAJE_SIN_NEGOCIO = 'Elegí el negocio que hace la factura.'
