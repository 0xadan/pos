// Receptor de la factura en el cobro de cuenta (Alt+W; T-PC3-12, RN-09, RN-11, ADR 0041). Lógica pura: el backend
// decide y valida igual; acá solo se decide qué mostrar y qué enviar. Reutiliza lib/cobro.ts.
import { validarDocumento, type ReceptorCobro } from './cobro'
import type { AptitudCobroCC, ClienteClientesApi } from './clientesApi'

export interface EstadoReceptorCC {
  visible: boolean
  obligatorio: boolean
}

export function estadoReceptorCC(e: { medio: string; aptitud: AptitudCobroCC | null; faltaReceptor: boolean }): EstadoReceptorCC {
  if (e.medio === 'EFECTIVO') return { visible: false, obligatorio: false }
  if (e.faltaReceptor || e.aptitud?.exigeReceptor === true) return { visible: true, obligatorio: true }
  const a = e.aptitud
  // Tope 0 (nunca exige) con algo facturable: el receptor es opcional.
  if (a !== null && a.topeCentavos === 0 && a.facturableCentavos > 0) return { visible: true, obligatorio: false }
  return { visible: false, obligatorio: false }
}

export function receptorAEnviarCC(
  estado: EstadoReceptorCC,
  campos: { docTipo: 80 | 86 | 96; docNro: string; condicionIva: number },
): { receptor?: ReceptorCobro; bloqueo?: string } {
  if (!estado.visible) return {}
  if (campos.docNro.trim() === '') {
    return estado.obligatorio ? { bloqueo: 'Pedí DNI, CUIT o CUIL del cliente.' } : {}
  }
  const r = validarDocumento(campos.docTipo, campos.docNro)
  if (!r.valido) return { bloqueo: r.mensaje }
  return { receptor: { docTipo: r.docTipo, docNro: r.docNro, condicionIva: campos.condicionIva } }
}

/** Precarga desde cliente.doc_nro solo si valida; si no, null (no frena). */
export function precargarReceptorCC(docNroCliente: string | null): ReceptorCobro | null {
  if (docNroCliente === null) return null
  const d = docNroCliente.replace(/[\s.-]/g, '')
  const tipo = d.length === 11 ? 80 : 96
  const r = validarDocumento(tipo, d)
  return r.valido ? { docTipo: r.docTipo, docNro: r.docNro, condicionIva: 5 } : null
}

/** Consulta la aptitud descartando respuestas viejas; ante falla (offline) devuelve null. */
export function crearConsultorAptitudCC(api: Pick<ClienteClientesApi, 'aptitudCobroCC'>) {
  let ultima = 0
  return {
    async consultar(clienteId: number, medio: string, montoCentavos: number): Promise<AptitudCobroCC | null> {
      const mia = ++ultima
      if (medio === 'EFECTIVO' || montoCentavos <= 0) return null
      try {
        const r = await api.aptitudCobroCC(clienteId, medio, montoCentavos)
        return mia === ultima ? r : null
      } catch {
        return null
      }
    },
  }
}
