// Cliente HTTP de la auditoría (RF-46, HU-15, T-PC6-06): GET /api/auditoria y GET /api/auditoria/filtros.
// Solo Dueño, solo lectura. Pasa de snake_case a camelCase; el `detalle` queda tal cual lo escribió cada acción
// (dato libre: la pantalla lo muestra siempre como texto). Los errores salen como ErrorApi con el mensaje del servidor.
import type { Api } from './api'

export interface PersonaAuditoria {
  id: number
  nombre: string
}

export interface EntradaAuditoria {
  id: number
  /** RFC 3339 en hora argentina (con -03:00). */
  fechaHora: string
  accion: string
  usuario: PersonaAuditoria
  /** null si la acción no pidió PIN o la hizo el Dueño sin autorizante. */
  autorizante: PersonaAuditoria | null
  dispositivo: PersonaAuditoria
  entidad: string
  entidadId: number | null
  detalle: Record<string, unknown>
  /** El detalle en una frase, si el backend lo manda (contrato pendiente). */
  resumen?: string
}

export interface PaginaAuditoria {
  entradas: EntradaAuditoria[]
  /** `id` desde el que pedir la página siguiente; null en la última. */
  siguienteAntesDe: number | null
  /** Cuántos hay en total con esos filtros, si el backend lo manda (contrato pendiente). */
  total?: number
}

export interface UsuarioFiltro {
  id: number
  nombre: string
  rol: string
  activo: boolean
}

export interface FiltrosAuditoria {
  acciones: string[]
  usuarios: UsuarioFiltro[]
}

export interface ConsultaAuditoria {
  desde: string
  hasta: string
  accion?: string
  usuarioId?: number
  limite?: number
  antesDe?: number
}

interface PersonaJSON {
  id: number
  nombre: string
}
interface EntradaJSON {
  id: number
  fecha_hora: string
  accion: string
  usuario: PersonaJSON | null
  autorizante: PersonaJSON | null
  dispositivo: PersonaJSON | null
  entidad: string | null
  entidad_id: number | null
  detalle: Record<string, unknown> | null
  resumen?: string
}
interface PaginaJSON {
  entradas: EntradaJSON[] | null
  siguiente_antes_de: number | null
  total?: number
}
interface FiltrosJSON {
  acciones: string[] | null
  usuarios: UsuarioFiltro[] | null
}

const SIN_PERSONA: PersonaAuditoria = { id: 0, nombre: '' }

function persona(p: PersonaJSON | null | undefined): PersonaAuditoria {
  return p ? { id: p.id, nombre: p.nombre } : SIN_PERSONA
}

function entrada(e: EntradaJSON): EntradaAuditoria {
  return {
    id: e.id,
    fechaHora: e.fecha_hora,
    accion: e.accion,
    usuario: persona(e.usuario),
    autorizante: e.autorizante ? persona(e.autorizante) : null,
    dispositivo: persona(e.dispositivo),
    entidad: e.entidad ?? '',
    entidadId: e.entidad_id ?? null,
    detalle: e.detalle && typeof e.detalle === 'object' && !Array.isArray(e.detalle) ? e.detalle : {},
    ...(typeof e.resumen === 'string' && e.resumen !== '' ? { resumen: e.resumen } : {}),
  }
}

/** Query exacta: solo viajan los parámetros que tienen valor. */
export function consultaAQuery(c: ConsultaAuditoria): string {
  const q = new URLSearchParams()
  q.set('desde', c.desde)
  q.set('hasta', c.hasta)
  if (c.accion) q.set('accion', c.accion)
  if (c.usuarioId !== undefined) q.set('usuario_id', String(c.usuarioId))
  if (c.limite !== undefined) q.set('limite', String(c.limite))
  if (c.antesDe !== undefined) q.set('antes_de', String(c.antesDe))
  return q.toString()
}

export interface ClienteAuditoria {
  listar(c: ConsultaAuditoria): Promise<PaginaAuditoria>
  filtros(): Promise<FiltrosAuditoria>
}

export function crearClienteAuditoria(api: Api): ClienteAuditoria {
  return {
    async listar(c) {
      const r = await api.pedir<PaginaJSON>('GET', `/api/auditoria?${consultaAQuery(c)}`)
      return { entradas: (r.entradas ?? []).map(entrada), siguienteAntesDe: r.siguiente_antes_de ?? null, ...(typeof r.total === 'number' ? { total: r.total } : {}) }
    },
    async filtros() {
      const r = await api.pedir<FiltrosJSON>('GET', '/api/auditoria/filtros')
      return { acciones: r.acciones ?? [], usuarios: r.usuarios ?? [] }
    },
  }
}
