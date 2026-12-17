// Cliente de /api/notas-turno (T-PC4-08; RF-91, CP-72; contrato en contabilidad/adaptadores/http/notas_turno.go).
// Solo mapea snake_case a camelCase. Sin PIN ni reintentos.
import type { Api } from './api'

export interface NotaTurno {
  id: number
  texto: string
  creadaPor: string
  /** UTC tal cual del backend. */
  creadaEn: string
  hecha: boolean
  hechaPor: string | null
  hechaEn: string | null
}

export interface NotaTurnoJSON {
  id: number
  texto: string
  creada_por: string
  creada_en: string
  hecha: boolean
  hecha_por: string | null
  hecha_en: string | null
}

export type EstadoNotas = 'pendientes' | 'hechas'

export interface ClienteNotasTurno {
  listarNotas(estado: EstadoNotas): Promise<NotaTurno[]>
  crearNota(texto: string): Promise<NotaTurno>
  marcarHecha(id: number): Promise<NotaTurno>
}

export function mapearNota(n: NotaTurnoJSON): NotaTurno {
  return {
    id: n.id,
    texto: n.texto,
    creadaPor: n.creada_por,
    creadaEn: n.creada_en,
    hecha: n.hecha,
    hechaPor: n.hecha_por ?? null,
    hechaEn: n.hecha_en ?? null,
  }
}

export function crearClienteNotasTurno(api: Api): ClienteNotasTurno {
  return {
    async listarNotas(estado) {
      const r = await api.pedir<{ notas: NotaTurnoJSON[] | null }>('GET', `/api/notas-turno?estado=${estado}`)
      return (r.notas ?? []).map(mapearNota)
    },
    async crearNota(texto) {
      return mapearNota(await api.pedir<NotaTurnoJSON>('POST', '/api/notas-turno', { texto }))
    },
    async marcarHecha(id) {
      return mapearNota(await api.pedir<NotaTurnoJSON>('POST', `/api/notas-turno/${id}/hecha`))
    },
  }
}
