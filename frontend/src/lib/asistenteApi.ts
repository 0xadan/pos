// Cliente del asistente de consultas (RF-82, RN-24; T-PC5-10): GET /api/asistente/estado, POST /mensajes,
// POST /cancelar y GET /conversaciones[/{id}]. Solo Dueño verificado. Pasa de snake a camel con enteros validados
// (un valor no entero tira `RespuestaInvalida`). `argumentos` y `resultado` quedan como JSON opaco. Importes: no se
// tocan (vienen como texto). `adjunto` y `borradores` (RF-83, T-PC6-09) se mapean tolerantes: si faltan, null y [];
// un borrador de `tipo` desconocido se descarta. `herramientas` no se usa.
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
  /** Paso en curso y sobre qué busca; faltan hasta que corre la primera función. */
  pasoActual?: number
  buscando?: string
  /** La conversación de la consulta en curso. */
  conversacionId?: number
}
export interface AdjuntoAsistente {
  id: number
  proveedorId: number
  bytes: number
  /** Nombre del archivo; falta en los adjuntos de antes o sin nombre. */
  nombre?: string
}
/** Lo que dejó una función de borrador (RF-83). Nunca activa, envía ni imprime: solo se abre para revisar. */
export type Borrador =
  | { tipo: 'ETIQUETAS'; pasoId: number; etiquetaIds: number[]; yaEstaban: string[] }
  | { tipo: 'OFERTA'; pasoId: number; ofertaId: number }
  | { tipo: 'COMPRA_A_REVISAR'; pasoId: number; lecturaId: number; venceEn: string; totalCentavos?: number }
  | { tipo: 'PEDIDO'; pasoId: number; pedidoId: number; yaHabia: boolean }
export interface DatosAdjunto {
  foto: Blob
  proveedorId: number
  /** Nombre del archivo: el backend lo guarda para mostrarlo; no va al modelo. */
  nombre?: string
}
export interface RespuestaMensaje {
  conversacionId: number
  pedido: { id: number; texto: string; creadoEn: string }
  respuesta: { id: number; texto: string; estado: string; creadoEn: string }
  pasos: PasoAsistente[]
  cupo: { usados: number; total: number }
  adjunto: AdjuntoAsistente | null
  borradores: Borrador[]
  /** Productos de los que habla la respuesta (ADR 0089); falta si no nombra ninguno. */
  productoIds?: number[]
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
  adjunto: AdjuntoAsistente | null
  borradores: Borrador[]
  productoIds?: number[]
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

function adjuntoDe(a: unknown): AdjuntoAsistente | null {
  if (typeof a !== 'object' || a === null) return null
  const o = a as Record<string, unknown>
  return { id: entero(o.id, 'adjunto.id'), proveedorId: entero(o.proveedor_id, 'adjunto.proveedor_id'), bytes: entero(o.bytes, 'adjunto.bytes'), ...(typeof o.nombre === 'string' && o.nombre !== '' ? { nombre: o.nombre } : {}) }
}
function enteros(v: unknown, campo: string): number[] {
  return (Array.isArray(v) ? v : []).map((x) => entero(x, campo))
}
function productosDe(v: unknown): { productoIds?: number[] } {
  const ids = enteros(v, 'producto_ids')
  return ids.length > 0 ? { productoIds: ids } : {}
}
function borradoresDe(bs: unknown): Borrador[] {
  const out: Borrador[] = []
  for (const b of Array.isArray(bs) ? bs : []) {
    if (typeof b !== 'object' || b === null) continue
    const o = b as Record<string, unknown>
    switch (o.tipo) {
      case 'ETIQUETAS':
        out.push({ tipo: 'ETIQUETAS', pasoId: entero(o.paso_id, 'borrador.paso_id'), etiquetaIds: enteros(o.etiqueta_ids, 'etiqueta_ids'), yaEstaban: (Array.isArray(o.ya_estaban) ? o.ya_estaban : []).map((x) => texto(x, 'ya_estaban')) })
        break
      case 'OFERTA':
        out.push({ tipo: 'OFERTA', pasoId: entero(o.paso_id, 'borrador.paso_id'), ofertaId: entero(o.oferta_id, 'oferta_id') })
        break
      case 'COMPRA_A_REVISAR':
        out.push({ tipo: 'COMPRA_A_REVISAR', pasoId: entero(o.paso_id, 'borrador.paso_id'), lecturaId: entero(o.lectura_id, 'lectura_id'), venceEn: texto(o.vence_en, 'vence_en'), ...(typeof o.total_centavos === 'number' ? { totalCentavos: entero(o.total_centavos, 'total_centavos') } : {}) })
        break
      case 'PEDIDO':
        out.push({ tipo: 'PEDIDO', pasoId: entero(o.paso_id, 'borrador.paso_id'), pedidoId: entero(o.pedido_id, 'pedido_id'), yaHabia: o.ya_habia === true })
        break
      default:
        break // un tipo que no conocemos no se dibuja
    }
  }
  return out
}

/** JSON como siempre; con adjunto, multipart (`texto`, `conversacion_id?`, `proveedor_id`, `foto`). */
function cuerpo(conversacionId: number | null, textoPedido: string, adjunto?: DatosAdjunto): unknown {
  if (!adjunto) return { conversacion_id: conversacionId, texto: textoPedido }
  const f = new FormData()
  f.append('texto', textoPedido)
  if (conversacionId !== null) f.append('conversacion_id', String(conversacionId))
  f.append('proveedor_id', String(adjunto.proveedorId))
  f.append('foto', adjunto.foto, adjunto.nombre || 'boleta')
  return f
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
        paso_actual?: unknown
        buscando?: unknown
        conversacion_id?: unknown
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
        ...(typeof e.paso_actual === 'number' ? { pasoActual: e.paso_actual } : {}),
        ...(typeof e.buscando === 'string' ? { buscando: e.buscando } : {}),
        ...(typeof e.conversacion_id === 'number' ? { conversacionId: e.conversacion_id } : {}),
      }
    },

    /** Sin tiempo propio: el servidor corta a los 90 s. Un estado distinto de RESPONDIDO también es 200. */
    async enviar(conversacionId: number | null, textoPedido: string, signal?: AbortSignal, adjunto?: DatosAdjunto): Promise<RespuestaMensaje> {
      const r = await api.pedir<{
        conversacion_id: number
        pedido: { id: number; texto: string; created_at: string }
        respuesta: { id: number; texto: string; estado: string; created_at: string }
        pasos: PasoJSON[]
        cupo: { usados: number; total: number }
        adjunto?: unknown
        borradores?: unknown
        producto_ids?: unknown
      }>('POST', '/api/asistente/mensajes', cuerpo(conversacionId, textoPedido, adjunto), signal ? { signal } : undefined)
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
        adjunto: adjuntoDe(r.adjunto),
        borradores: borradoresDe(r.borradores),
        ...productosDe(r.producto_ids),
      }
    },

    /** Oferta en borrador con esos productos (RF-83, ADR 0089): nunca se activa sola. Devuelve su id. */
    async armarOferta(productoIds: number[]): Promise<number> {
      const r = await api.pedir<{ oferta: { id: number } }>('POST', '/api/asistente/borradores/oferta', { producto_ids: productoIds })
      return entero(r.oferta.id, 'oferta.id')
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
        mensajes: Array<{ id: number; rol: string; texto: string; estado: string | null; created_at: string; pasos: PasoJSON[]; adjunto?: unknown; borradores?: unknown; producto_ids?: unknown }>
      }>('GET', `/api/asistente/conversaciones/${entero(id, 'id')}`)
      return {
        id: entero(r.id, 'id'),
        creadoEn: r.created_at,
        mensajes: r.mensajes.map((m) => {
          if (m.rol !== 'DUENO' && m.rol !== 'ASISTENTE') throw new RespuestaInvalida('rol')
          return { id: entero(m.id, 'mensaje.id'), rol: m.rol, texto: texto(m.texto, 'mensaje.texto'), estado: m.estado ?? null, creadoEn: m.created_at, pasos: pasos(m.pasos), adjunto: adjuntoDe(m.adjunto), borradores: borradoresDe(m.borradores), ...productosDe(m.producto_ids) }
        }),
      }
    },
  }
}
export type ClienteAsistente = ReturnType<typeof crearClienteAsistente>
