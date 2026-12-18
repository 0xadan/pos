// Cliente HTTP de la cola de etiquetas (RF-13, RF-15): listar pendientes,
// agregar a mano por producto o por código, descartar e imprimir. Una falla de
// la impresora no es error HTTP: viene en la respuesta (lo impreso, la que
// falló y el mensaje). Sin reintentos. Plan T-PC1-20, tanda C.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export type MotivoEtiqueta = 'AUMENTO_MASIVO' | 'PRECIO_MANUAL' | 'PRODUCTO_NUEVO' | 'MANUAL'
export type EstadoEtiqueta = 'PENDIENTE' | 'IMPRESA' | 'DESCARTADA'

export interface Etiqueta {
  id: number
  productoId: number
  nombre: string
  motivo: MotivoEtiqueta
  estado: EstadoEtiqueta
  impresaEn: string | null
  createdAt: string
  updatedAt: string
  /** T-DIS-04: true si el precio es por kilo. */
  pesable?: boolean
  /** T-DIS-04: precio actual (por kg en pesables); null sin precio fijo. */
  precioCentavos?: number | null
  /** T-DIS-04: precio anterior del historial (tachado); null en las agregadas a mano o sin cambio. */
  precioAnteriorCentavos?: number | null
  /** RF-83: quién la pidió (`ASISTENTE` = la armó el asistente). Ausente en respuestas viejas. */
  origen?: 'MANUAL' | 'ASISTENTE'
  asistentePasoId?: number | null
}

export interface ResultadoImpresion {
  impresas: number[]
  fallidaId: number | null
  mensaje: string
}

export interface ClienteEtiquetas {
  pendientes(): Promise<Etiqueta[]>
  agregarProducto(productoId: number): Promise<Etiqueta>
  agregarCodigo(codigo: string): Promise<Etiqueta>
  descartar(id: number): Promise<void>
  imprimir(ids: number[]): Promise<ResultadoImpresion>
}

const MOTIVOS: readonly MotivoEtiqueta[] = ['AUMENTO_MASIVO', 'PRECIO_MANUAL', 'PRODUCTO_NUEVO', 'MANUAL']
const ESTADOS: readonly EstadoEtiqueta[] = ['PENDIENTE', 'IMPRESA', 'DESCARTADA']

export function textoMotivo(m: MotivoEtiqueta): string {
  switch (m) {
    case 'AUMENTO_MASIVO':
      return 'Aumento'
    case 'PRECIO_MANUAL':
      return 'Cambio de precio'
    case 'PRODUCTO_NUEVO':
      return 'Producto nuevo'
    case 'MANUAL':
      return 'Agregada a mano'
  }
}

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function id(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v) || v <= 0) throw invalido()
  return v
}

function texto(v: unknown): string {
  if (typeof v !== 'string') throw invalido()
  return v
}

/** Centavos opcionales (T-DIS-04): ausente = undefined, null = null; otra cosa rompe. */
function centavosOpcionales(v: unknown): number | null | undefined {
  if (v === undefined || v === null) return v
  if (typeof v !== 'number' || !Number.isSafeInteger(v) || v < 0) throw invalido()
  return v
}

function mapear(v: unknown): Etiqueta {
  if (typeof v !== 'object' || v === null) throw invalido()
  const o = v as Record<string, unknown>
  if (!MOTIVOS.includes(o.motivo as MotivoEtiqueta) || !ESTADOS.includes(o.estado as EstadoEtiqueta)) throw invalido()
  return {
    id: id(o.id),
    productoId: id(o.producto_id),
    nombre: texto(o.nombre),
    motivo: o.motivo as MotivoEtiqueta,
    estado: o.estado as EstadoEtiqueta,
    impresaEn: o.impresa_en === null || o.impresa_en === undefined ? null : texto(o.impresa_en),
    createdAt: texto(o.created_at),
    updatedAt: texto(o.updated_at),
    ...(o.origen === 'MANUAL' || o.origen === 'ASISTENTE' ? { origen: o.origen as 'MANUAL' | 'ASISTENTE' } : {}),
    ...(typeof o.asistente_paso_id === 'number' && Number.isSafeInteger(o.asistente_paso_id) ? { asistentePasoId: o.asistente_paso_id } : o.asistente_paso_id === null ? { asistentePasoId: null } : {}),
    ...(typeof o.pesable === 'boolean' ? { pesable: o.pesable } : {}),
    ...(o.precio_centavos !== undefined ? { precioCentavos: centavosOpcionales(o.precio_centavos) } : {}),
    ...(o.precio_anterior_centavos !== undefined ? { precioAnteriorCentavos: centavosOpcionales(o.precio_anterior_centavos) } : {}),
  }
}

function exigirId(n: number): void {
  if (!Number.isSafeInteger(n) || n <= 0) throw new ErrorApi('datos_invalidos', 'Ese número no es válido.', 0)
}

export function crearClienteEtiquetas(api: Api): ClienteEtiquetas {
  return {
    async pendientes() {
      const r = await api.pedir<unknown>('GET', '/api/etiquetas?estado=PENDIENTE')
      if (!Array.isArray(r)) throw invalido()
      return r.map(mapear)
    },

    async agregarProducto(productoId) {
      exigirId(productoId)
      return mapear(await api.pedir<unknown>('POST', '/api/etiquetas', { producto_id: productoId }))
    },

    async agregarCodigo(codigo) {
      const c = codigo.trim()
      if (c === '') throw new ErrorApi('datos_invalidos', 'Ingresá un código.', 0)
      return mapear(await api.pedir<unknown>('POST', '/api/etiquetas', { codigo: c }))
    },

    async descartar(etiquetaId) {
      exigirId(etiquetaId)
      await api.pedir<void>('POST', `/api/etiquetas/${etiquetaId}/descartar`)
    },

    async imprimir(ids) {
      if (ids.length === 0) throw new ErrorApi('datos_invalidos', 'Elegí al menos una etiqueta.', 0)
      ids.forEach(exigirId)
      const r = await api.pedir<unknown>('POST', '/api/etiquetas/imprimir', { ids })
      if (typeof r !== 'object' || r === null) throw invalido()
      const o = r as Record<string, unknown>
      if (!Array.isArray(o.impresas)) throw invalido()
      return {
        impresas: o.impresas.map(id),
        fallidaId: o.fallida_id === null || o.fallida_id === undefined ? null : id(o.fallida_id),
        mensaje: typeof o.mensaje === 'string' ? o.mensaje : '',
      }
    },
  }
}

/** Botón del pie del modal Alt+E (lienzo Etiquetas): «Imprimir 3 etiquetas» / «Imprimir 1 etiqueta». T-DIS-04. */
export function textoImprimirEtiquetas(n: number): string {
  return n === 1 ? 'Imprimir 1 etiqueta' : `Imprimir ${n} etiquetas`
}

/** Nombre de la fila: los pesables llevan «(por kilo)» (el precio es por kg). T-DIS-04. */
export function nombreEtiqueta(e: Pick<Etiqueta, 'nombre' | 'pesable'>): string {
  return e.pesable ? `${e.nombre} (por kilo)` : e.nombre
}
