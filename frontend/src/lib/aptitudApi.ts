// Cliente de GET /api/caja/ticket/aptitud-cobro (T-PC3-05, RF-54, RN-09, CP-28). Solo mapea; las reglas viven en el backend.
import type { Api } from './api'
import type { AptitudCobro, ReceptorCobro } from './cobro'
import type { NivelTope } from './topeVista'

interface ReceptorJSON {
  doc_tipo: number
  doc_nro: string
  condicion_iva: number
}

interface AptitudJSON {
  tope_centavos: number
  rubros_ticket: number[] | null
  cuentas: Array<{ id: number; apta: boolean; faltantes: number[] | null; cuit?: string }> | null
  condiciones: Array<{ id: number; descripcion: string }> | null
  receptor_precargado: ReceptorJSON | null
  receptor_fijado: ReceptorJSON | null
  cuit_sugerido?: string | null
  cuits?: Array<{ cuit: string; razon_social: string }> | null
  point_a_mano?: number[] | null
  topes_monotributo?: Array<{ cuit: string; nivel: NivelTope; porcentaje_pb: number | null }> | null
}

function receptor(r: ReceptorJSON | null): ReceptorCobro | null {
  if (r === null) return null
  // Un tipo que no conocemos no se descarta en silencio: se corta y el cobro sigue sin aptitud (el backend valida igual).
  if (r.doc_tipo !== 80 && r.doc_tipo !== 86 && r.doc_tipo !== 96) throw new Error(`doc_tipo desconocido: ${r.doc_tipo}`)
  return { docTipo: r.doc_tipo, docNro: r.doc_nro, condicionIva: r.condicion_iva }
}

export function crearClienteAptitud(api: Api): { cargar(): Promise<AptitudCobro> } {
  return {
    async cargar() {
      const nombres = api
        .pedir<unknown>('GET', '/api/rubros')
        .then((x) => {
          const lista = Array.isArray(x) ? x : ((x as { rubros?: unknown }).rubros ?? [])
          return (lista as Array<{ id: number; nombre: string }>).map((y) => ({ id: y.id, nombre: y.nombre }))
        })
        // Sin nombres, el aviso muestra «rubro N»: no frena el cobro.
        .catch(() => [] as Array<{ id: number; nombre: string }>)
      const [r, rubros] = await Promise.all([api.pedir<AptitudJSON>('GET', '/api/caja/ticket/aptitud-cobro'), nombres])
      return {
        topeCentavos: r.tope_centavos,
        rubrosTicket: r.rubros_ticket ?? [],
        cuentas: (r.cuentas ?? []).map((c) => ({ id: c.id, apta: c.apta, faltantes: c.faltantes ?? [], cuit: c.cuit })),
        condiciones: r.condiciones ?? [],
        receptorPrecargado: receptor(r.receptor_precargado),
        receptorFijado: receptor(r.receptor_fijado),
        rubros,
        cuitSugerido: r.cuit_sugerido ?? null,
        topesMonotributo: (r.topes_monotributo ?? []).map((t) => ({ cuit: t.cuit, nivel: t.nivel, porcentajePB: t.porcentaje_pb })),
        pointAMano: r.point_a_mano ?? [],
        // Un backend que no manda la lista no dice nada: la frase de la factura queda como estaba.
        ...(Array.isArray(r.cuits) ? { cuitsListos: r.cuits.map((c) => ({ cuit: c.cuit, razonSocial: c.razon_social })) } : {}),
      }
    },
  }
}
