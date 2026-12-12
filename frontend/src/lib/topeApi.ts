// Cliente de /api/fiscal/tope y /api/fiscal/topes (T-PC3-09, RF-11, RF-70, RN-21). Solo mapea.
import type { Api } from './api'
import type { NivelTope, ProyeccionTope } from './topeVista'

export interface DatosTope {
  categoria: string
  topeAnualCentavos: number
  vigenciaDesde: string
}
export interface TopeCategoria extends DatosTope {
  id: number
}
export interface CuitTope {
  cuit: string
  razonSocial: string
  categoria: string
  topeAnualCentavos: number | null
  facturadoCentavos: number
  enTramiteCentavos: number
  categoriaInvalida: boolean
  porcentajePB: number | null
  nivel: NivelTope
  margenCentavos: number | null
  proyeccion: ProyeccionTope
}
export interface ResumenTope {
  aclaracion: string
  ventana: { desde: string; hasta: string }
  cuits: CuitTope[]
  cuitSugerido: string | null
  recordatorio: { vence: string } | null
}

interface CuitJSON {
  cuit: string
  razon_social: string
  categoria: string
  tope_anual_centavos: number | null
  facturado_centavos: number
  en_tramite_centavos: number
  categoria_invalida: boolean
  porcentaje_pb: number | null
  nivel: NivelTope
  margen_centavos: number | null
  proyeccion: { tipo: 'meses' | 'sin_datos' | 'superado' | 'sin_tope'; meses?: number }
}
interface ResumenJSON {
  aclaracion: string
  ventana: { desde: string; hasta: string }
  cuits: CuitJSON[] | null
  cuit_sugerido: string | null
  recordatorio: { vence: string } | null
}

function proyeccion(p: CuitJSON['proyeccion']): ProyeccionTope {
  return p.tipo === 'meses' ? { tipo: 'meses', meses: p.meses ?? 0 } : { tipo: p.tipo }
}

export interface ClienteTope {
  resumen(): Promise<ResumenTope>
  listarTopes(): Promise<TopeCategoria[]>
  crearTope(d: DatosTope, pin: string): Promise<void>
  editarTope(id: number, d: { topeAnualCentavos: number; vigenciaDesde: string }, pin: string): Promise<void>
}

export function crearClienteTope(api: Api): ClienteTope {
  return {
    async resumen() {
      const r = await api.pedir<ResumenJSON>('GET', '/api/fiscal/tope')
      return {
        aclaracion: r.aclaracion,
        ventana: { desde: r.ventana.desde, hasta: r.ventana.hasta },
        cuits: (r.cuits ?? []).map((c) => ({
          cuit: c.cuit,
          razonSocial: c.razon_social,
          categoria: c.categoria,
          topeAnualCentavos: c.tope_anual_centavos,
          facturadoCentavos: c.facturado_centavos,
          enTramiteCentavos: c.en_tramite_centavos,
          categoriaInvalida: c.categoria_invalida,
          porcentajePB: c.porcentaje_pb,
          nivel: c.nivel,
          margenCentavos: c.margen_centavos,
          proyeccion: proyeccion(c.proyeccion),
        })),
        cuitSugerido: r.cuit_sugerido,
        recordatorio: r.recordatorio,
      }
    },
    async listarTopes() {
      const r = await api.pedir<Array<{ id: number; categoria: string; tope_anual_centavos: number; vigencia_desde: string }> | null>('GET', '/api/fiscal/topes')
      return (r ?? []).map((t) => ({ id: t.id, categoria: t.categoria, topeAnualCentavos: t.tope_anual_centavos, vigenciaDesde: t.vigencia_desde }))
    },
    async crearTope(d, pin) {
      await api.pedir('POST', '/api/fiscal/topes', {
        categoria: d.categoria,
        tope_anual_centavos: d.topeAnualCentavos,
        vigencia_desde: d.vigenciaDesde,
        pin,
      })
    },
    async editarTope(id, d, pin) {
      await api.pedir('PUT', `/api/fiscal/topes/${id}`, {
        tope_anual_centavos: d.topeAnualCentavos,
        vigencia_desde: d.vigenciaDesde,
        pin,
      })
    },
  }
}
