// Cliente del asistente de consultas (RF-82, RN-24; T-PC5-10): GET /api/asistente/estado, POST /mensajes,
// POST /cancelar y GET /conversaciones[/{id}]. Solo Dueño verificado. Pasa de snake a camel con enteros validados
// (un valor no entero tira `RespuestaInvalida`). `argumentos` y `resultado` quedan como JSON opaco. Importes: no se
// tocan (vienen como texto). `adjunto`, `borradores` y `herramientas` se ignoran: son de T-PC6-09 o no se usan.
import type { Api } from './api'
import type { PasoAsistente } from './asistente'

export class RespuestaInvalida extends Error {
  constructor(campo: string) {
    super(`respuesta del asistente fuera de contrato: ${campo}`)
    this.name = 'RespuestaInvalida'
  }
}

export interface EstadoAsistente {
  disponible: boolean
  motivo: string | null
  modelo: string
  cupoDiario: number
  usadosHoy: number
  maxPasos: number
  plazoSegundos: number
  ocupado: boolean
}
export interface RespuestaMensaje {
  conversacionId: number
  pedido: { id: number; texto: string; creadoEn: string }
  respuesta: { id: number; texto: string; estado: string; creadoEn: string }
  pasos: PasoAsistente[]
  cupo: { usados: number; total: number }
}
export interface ResumenConversacion {
  id: number
  creadoEn: string
  primeraPregunta: string
  mensajes: number
  ultimoEstado: string | null
}
export interface PaginaConversaciones {
  conversaciones: ResumenConversacion[]
  siguienteAntesDeId: number | null
}
export interface MensajeConversacion {
  id: number
  rol: 'DUENO' | 'ASISTENTE'
  texto: string
  estado: string | null
  creadoEn: string
  pasos: PasoAsistente[]
}
export interface Conversacion {
  id: number
  creadoEn: string
  mensajes: MensajeConversacion[]
}

interface PasoJSON {
  id: number
  numero: number
  herramienta: string
  argumentos: unknown
  estado: string
  resultado: unknown
  filas: number
  recortado: boolean
}

function entero(n: unknown, campo: string): number {
  if (typeof n !== 'number' || !Number.isSafeInteger(n)) throw new RespuestaInvalida(campo)
  return n
}
function texto(s: unknown, campo: string): string {
  if (typeof s !== 'string') throw new RespuestaInvalida(campo)
  return s
}
function pasos(ps: PasoJSON[] | null | undefined): PasoAsistente[] {
  return (ps ?? []).map((p) => ({
    id: entero(p.id, 'paso.id'),
    numero: entero(p.numero, 'paso.numero'),
    herramienta: texto(p.herramienta, 'paso.herramienta'),
    argumentos: p.argumentos ?? null,
    estado: texto(p.estado, 'paso.estado'),
    resultado: p.resultado ?? null,
    filas: entero(p.filas, 'paso.filas'),
    recortado: p.recortado === true,
  }))
}

export function crearClienteAsistente(api: Api) {
  return {
    async estado(): Promise<EstadoAsistente> {
      const e = await api.pedir<{
        disponible: boolean
        motivo: string | null
        modelo: string
        cupo_diario: number
        usados_hoy: number
        max_pasos: number
        plazo_segundos: number
        ocupado: boolean
      }>('GET', '/api/asistente/estado')
      return {
        disponible: e.disponible === true,
        motivo: e.motivo ?? null,
        modelo: texto(e.modelo, 'modelo'),
        cupoDiario: entero(e.cupo_diario, 'cupo_diario'),
        usadosHoy: entero(e.usados_hoy, 'usados_hoy'),
        maxPasos: entero(e.max_pasos, 'max_pasos'),
        plazoSegundos: entero(e.plazo_segundos, 'plazo_segundos'),
        ocupado: e.ocupado === true,
      }
    },

    /** Sin tiempo propio: el servidor corta a los 90 s. Un estado distinto de RESPONDIDO también es 200. */
    async enviar(conversacionId: number | null, textoPedido: string, signal?: AbortSignal): Promise<RespuestaMensaje> {
      const r = await api.pedir<{
        conversacion_id: number
        pedido: { id: number; texto: string; created_at: string }
        respuesta: { id: number; texto: string; estado: string; created_at: string }
        pasos: PasoJSON[]
        cupo: { usados: number; total: number }
      }>('POST', '/api/asistente/mensajes', { conversacion_id: conversacionId, texto: textoPedido }, signal ? { signal } : undefined)
      return {
        conversacionId: entero(r.conversacion_id, 'conversacion_id'),
        pedido: { id: entero(r.pedido.id, 'pedido.id'), texto: texto(r.pedido.texto, 'pedido.texto'), creadoEn: r.pedido.created_at },
        respuesta: {
          id: entero(r.respuesta.id, 'respuesta.id'),
          texto: texto(r.respuesta.texto, 'respuesta.texto'),
          estado: texto(r.respuesta.estado, 'respuesta.estado'),
          creadoEn: r.respuesta.created_at,
        },
        pasos: pasos(r.pasos),
        cupo: { usados: entero(r.cupo.usados, 'cupo.usados'), total: entero(r.cupo.total, 'cupo.total') },
      }
    },

    /** 204; el resultado llega por la respuesta pendiente de `enviar` (CANCELADO). */
    async cancelar(): Promise<void> {
      await api.pedir<void>('POST', '/api/asistente/cancelar', {})
    },

    async conversaciones(antesDeId?: number, limite = 20): Promise<PaginaConversaciones> {
      const q = new URLSearchParams({ limite: String(limite) })
      if (antesDeId !== undefined) q.set('antes_de_id', String(antesDeId))
      const r = await api.pedir<{
        conversaciones: Array<{ id: number; created_at: string; primera_pregunta: string; mensajes: number; ultimo_estado: string | null }>
        siguiente_antes_de_id: number | null
      }>('GET', `/api/asistente/conversaciones?${q}`)
      return {
        conversaciones: r.conversaciones.map((c) => ({
          id: entero(c.id, 'conversacion.id'),
          creadoEn: c.created_at,
          primeraPregunta: texto(c.primera_pregunta, 'primera_pregunta'),
          mensajes: entero(c.mensajes, 'mensajes'),
          ultimoEstado: c.ultimo_estado ?? null,
        })),
        siguienteAntesDeId: r.siguiente_antes_de_id === null || r.siguiente_antes_de_id === undefined ? null : entero(r.siguiente_antes_de_id, 'siguiente_antes_de_id'),
      }
    },

    async conversacion(id: number): Promise<Conversacion> {
      const r = await api.pedir<{
        id: number
        created_at: string
        mensajes: Array<{ id: number; rol: string; texto: string; estado: string | null; created_at: string; pasos: PasoJSON[] }>
      }>('GET', `/api/asistente/conversaciones/${entero(id, 'id')}`)
      return {
        id: entero(r.id, 'id'),
        creadoEn: r.created_at,
        mensajes: r.mensajes.map((m) => {
          if (m.rol !== 'DUENO' && m.rol !== 'ASISTENTE') throw new RespuestaInvalida('rol')
          return { id: entero(m.id, 'mensaje.id'), rol: m.rol, texto: texto(m.texto, 'mensaje.texto'), estado: m.estado ?? null, creadoEn: m.created_at, pasos: pasos(m.pasos) }
        }),
      }
    },
  }
}
export type ClienteAsistente = ReturnType<typeof crearClienteAsistente>
