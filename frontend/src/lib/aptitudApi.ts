// Cliente de GET /api/caja/ticket/aptitud-cobro (T-PC3-05, RF-54, RN-09, CP-28). Solo mapea; las reglas viven en el backend.
import type { Api } from './api'
import type { AptitudCobro, ReceptorCobro } from './cobro'

interface ReceptorJSON {
  doc_tipo: number
  doc_nro: string
  condicion_iva: number
}

interface AptitudJSON {
  tope_centavos: number
  rubros_ticket: number[] | null
  cuentas: Array<{ id: number; apta: boolean; faltantes: number[] | null }> | null
  condiciones: Array<{ id: number; descripcion: string }> | null
  receptor_precargado: ReceptorJSON | null
  receptor_fijado: ReceptorJSON | null
}

function receptor(r: ReceptorJSON | null): ReceptorCobro | null {
  if (r === null || (r.doc_tipo !== 80 && r.doc_tipo !== 86 && r.doc_tipo !== 96)) return null
  return { docTipo: r.doc_tipo, docNro: r.doc_nro, condicionIva: r.condicion_iva }
}

export function crearClienteAptitud(api: Api): { cargar(): Promise<AptitudCobro> } {
  return {
    async cargar() {
      const r = await api.pedir<AptitudJSON>('GET', '/api/caja/ticket/aptitud-cobro')
      let rubros: Array<{ id: number; nombre: string }> = []
      try {
        const x = await api.pedir<unknown>('GET', '/api/rubros')
        const lista = Array.isArray(x) ? x : ((x as { rubros?: unknown }).rubros ?? [])
        rubros = (lista as Array<{ id: number; nombre: string }>).map((y) => ({ id: y.id, nombre: y.nombre }))
      } catch {
        // Sin nombres, el aviso muestra «rubro N»: no frena el cobro.
      }
      return {
        topeCentavos: r.tope_centavos,
        rubrosTicket: r.rubros_ticket ?? [],
        cuentas: (r.cuentas ?? []).map((c) => ({ id: c.id, apta: c.apta, faltantes: c.faltantes ?? [] })),
        condiciones: r.condiciones ?? [],
        receptorPrecargado: receptor(r.receptor_precargado),
        receptorFijado: receptor(r.receptor_fijado),
        rubros,
      }
    },
  }
}
