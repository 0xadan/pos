// Cliente HTTP de compras (RF-65). Importes enteros en centavos (RNF-12). Sin
// reintentos en el POST: lo repite la persona con la misma clave_solicitud.
// Plan T-PC1-21, tanda C.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export interface ItemCompra {
  productoId: number
  descripcion: string
  cantidadMilesimas: number
  unidadesPorPack: number
  costoUnitarioCentavos: number
  /** Lo que se ve en el renglón cuando la compra sumó impuestos: sin ellos (RF-92). */
  costoNetoUnitarioCentavos?: number
  importeNetoCentavos?: number
}

export interface Compra {
  id: number
  proveedorId: number
  fecha: string
  numeroComprobante: string | null
  totalCentavos: number
  /** Pedido enviado al que está vinculada (RF-90); null en las compras sin pedido. */
  pedidoId: number | null
  items: ItemCompra[]
  /**
   * Cómo está el pago de la compra (columna «Pago», lienzo 64be): lo que se eligió al cargarla y, si quedó a pagar,
   * cómo sigue su pago en la agenda. Las compras anteriores a este dato vienen en null y la lista muestra «—».
   */
  pago?: PagoCompra | null
  /** Se anuló por mal cargada (propuesta 0067): se ve en la lista, pero no suma. */
  anulada?: boolean
  /** Cuándo se cargó (instante UTC). */
  cargadaEn?: string
  /** Desglose de la boleta (T-NUE-35); sin desglose, ausentes. */
  subtotalCentavos?: number
  ivaCentavos?: number
  percepcionesCentavos?: number
  /** Bonificación de la boleta: baja el total y la deuda, no los costos. */
  descuentoCentavos?: number
  usuarioNombre?: string
  anuladaPor?: string
  anuladaEn?: string
}

export interface PagoCompra {
  estado: 'PAGADA' | 'PENDIENTE'
  /** AAAA-MM-DD; null si está pagada o no tiene vencimiento. */
  vence: string | null
}

export interface FiltroCompras {
  desde?: string
  hasta?: string
  proveedorId?: number | null
}

/** Revisión del costo de un producto (RF-72, HU-20). `variacionPb` va con signo; la pantalla no calcula porcentajes. */
export interface RevisionCosto {
  productoId: number
  costoAnteriorCentavos: number
  costoNuevoCentavos: number
  /** Solo en las subas; null en las bajadas. */
  subaPb: number | null
  /** Con signo (10000 = 100%); 0 si no cambia; null si el costo anterior o el nuevo es 0. */
  variacionPb: number | null
  variacionGrande: boolean
  factorSospechoso: boolean
  alertaCosto: boolean
  margenActualPb: number | null
  margenObjetivoPb: number
  margenBajo: boolean
  precioVigenteCentavos: number | null
  precioSugeridoCentavos: number | null
}

export interface LineaRevision {
  productoId: number
  costoUnitarioCentavos: number
}

export interface RespuestaRevision {
  umbralPb: number
  multiploCentavos: number
  revisiones: RevisionCosto[]
}

/** Compra recién guardada, con las alertas de costo que calculó el backend. */
export type CompraGuardada = Compra & { alertasCosto: RevisionCosto[] }

/** Cómo quedó uno de los dos pedidos al cambiar el de una compra (RF-90). */
export interface PedidoDeCompra {
  id: number
  /** Instante UTC. */
  enviadoEn: string
  estado: 'ENVIADO' | 'RECIBIDO' | 'ANULADO'
  /** Estaba recibido y volvió a «Enviado» porque sin esta compra le faltan productos. */
  reabierto: boolean
}

export interface CambioPedidoCompra {
  compra: Compra
  /** null = sin pedido. */
  anterior: PedidoDeCompra | null
  nuevo: PedidoDeCompra | null
}

export interface ClienteCompras {
  listar(f?: FiltroCompras): Promise<Compra[]>
  ver(id: number): Promise<Compra>
  registrar(pedido: Record<string, unknown>): Promise<CompraGuardada>
  revisarCostos(lineas: LineaRevision[]): Promise<RespuestaRevision>
  /** POST /api/compras/{id}/aplicar-precios: cambia de una vez el precio de venta de los productos tildados (RF-72). */
  /** POST /api/compras/{id}/anular: devuelve la compra anulada. 409 `compra_anulada` si ya lo estaba. */
  anular(id: number): Promise<Compra>
  /** POST /api/compras/{id}/pedido: la une a otro pedido enviado, o a ninguno (null). Repetirlo no cambia nada. */
  cambiarPedido(id: number, pedidoId: number | null): Promise<CambioPedidoCompra>
  aplicarPrecios(compraId: number, precios: readonly { productoId: number; precioCentavos: number }[]): Promise<{ cambiados: number }>
}

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function obj(v: unknown): Record<string, unknown> {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) throw invalido()
  return v as Record<string, unknown>
}

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) throw invalido()
  return v
}

function texto(v: unknown): string {
  if (typeof v !== 'string') throw invalido()
  return v
}

function logico(v: unknown): boolean {
  if (typeof v !== 'boolean') throw invalido()
  return v
}

function enteroONulo(v: unknown): number | null {
  return v === null ? null : entero(v)
}

/** Mapeo estricto de una revisión de costo (compras y boleta): un tipo inválido da ErrorApi genérico. */
export function mapearRevision(v: unknown): RevisionCosto {
  const o = obj(v)
  return {
    productoId: entero(o.producto_id),
    costoAnteriorCentavos: entero(o.costo_anterior_centavos),
    costoNuevoCentavos: entero(o.costo_nuevo_centavos),
    subaPb: enteroONulo(o.suba_pb),
    variacionPb: enteroONulo(o.variacion_pb),
    variacionGrande: logico(o.variacion_grande),
    factorSospechoso: logico(o.factor_sospechoso),
    alertaCosto: logico(o.alerta_costo),
    margenActualPb: enteroONulo(o.margen_actual_pb),
    margenObjetivoPb: entero(o.margen_objetivo_pb),
    margenBajo: logico(o.margen_bajo),
    precioVigenteCentavos: enteroONulo(o.precio_vigente_centavos),
    precioSugeridoCentavos: enteroONulo(o.precio_sugerido_centavos),
  }
}

export function mapearAlertas(v: unknown): RevisionCosto[] {
  if (!Array.isArray(v)) throw invalido()
  return v.map(mapearRevision)
}

function mapearItem(v: unknown): ItemCompra {
  const o = obj(v)
  return {
    productoId: entero(o.producto_id),
    descripcion: texto(o.descripcion),
    cantidadMilesimas: entero(o.cantidad_milesimas),
    unidadesPorPack: entero(o.unidades_por_pack),
    costoUnitarioCentavos: entero(o.costo_unitario_centavos),
    // Sin impuestos: solo si la compra los sumó aparte.
    ...(typeof o.costo_neto_unitario_centavos === 'number' && typeof o.importe_neto_centavos === 'number'
      ? { costoNetoUnitarioCentavos: entero(o.costo_neto_unitario_centavos), importeNetoCentavos: entero(o.importe_neto_centavos) }
      : {}),
  }
}

/** Mapeo estricto de una compra; exportado para el cliente de la boleta (misma forma). */
export function mapearCompra(v: unknown): Compra {
  const o = obj(v)
  const items = o.items ?? []
  if (!Array.isArray(items)) throw invalido()
  return {
    id: entero(o.id),
    proveedorId: entero(o.proveedor_id),
    fecha: texto(o.fecha),
    numeroComprobante: o.numero_comprobante === null ? null : texto(o.numero_comprobante),
    totalCentavos: entero(o.total_centavos),
    pedidoId: enteroONulo(o.pedido_id ?? null),
    items: items.map(mapearItem),
    pago: mapearPagoCompra(o.pago),
    anulada: o.anulada === true,
    ...(typeof o.created_at === 'string' ? { cargadaEn: o.created_at } : {}),
    ...desglose(o),
  }
}

function desglose(o: Record<string, unknown>): Partial<Compra> {
  const d: Partial<Compra> = {}
  const importe = (v: unknown): v is number => typeof v === 'number' && Number.isSafeInteger(v)
  const nombre = (v: unknown): v is string => typeof v === 'string' && v !== ''
  if (importe(o.subtotal_centavos)) d.subtotalCentavos = o.subtotal_centavos
  if (importe(o.iva_centavos)) d.ivaCentavos = o.iva_centavos
  if (importe(o.percepciones_centavos)) d.percepcionesCentavos = o.percepciones_centavos
  if (importe(o.descuento_centavos) && o.descuento_centavos > 0) d.descuentoCentavos = o.descuento_centavos
  if (nombre(o.usuario_nombre)) d.usuarioNombre = o.usuario_nombre
  if (nombre(o.anulada_por)) d.anuladaPor = o.anulada_por
  if (nombre(o.anulada_en)) d.anuladaEn = o.anulada_en
  return d
}

function mapearPagoCompra(v: unknown): PagoCompra | null {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) return null
  const o = v as Record<string, unknown>
  if (o.estado !== 'PAGADA' && o.estado !== 'PENDIENTE') return null
  return { estado: o.estado, vence: typeof o.vence === 'string' && o.vence !== '' ? o.vence : null }
}

function mapearPedidoDeCompra(v: unknown): PedidoDeCompra | null {
  if (v === null) return null
  const o = obj(v)
  if (o.estado !== 'ENVIADO' && o.estado !== 'RECIBIDO' && o.estado !== 'ANULADO') throw invalido()
  return { id: entero(o.id), enviadoEn: texto(o.enviado_en), estado: o.estado, reabierto: logico(o.reabierto) }
}

const mapear = mapearCompra

export function crearClienteCompras(api: Api): ClienteCompras {
  return {
    async listar(f) {
      const p = new URLSearchParams()
      if (f?.desde) p.set('desde', f.desde)
      if (f?.hasta) p.set('hasta', f.hasta)
      if (f?.proveedorId != null) p.set('proveedor_id', String(f.proveedorId))
      const qs = p.toString()
      const r = await api.pedir<unknown>('GET', qs === '' ? '/api/compras' : `/api/compras?${qs}`)
      if (!Array.isArray(r)) throw invalido()
      return r.map(mapear)
    },
    async ver(id) {
      return mapear(await api.pedir<unknown>('GET', `/api/compras/${id}`))
    },
    async registrar(pedido) {
      const r = await api.pedir<unknown>('POST', '/api/compras', pedido)
      return { ...mapear(r), alertasCosto: mapearAlertas(obj(r).alertas_costo) }
    },
    async revisarCostos(lineas) {
      const cuerpo = { lineas: lineas.map((l) => ({ producto_id: l.productoId, costo_unitario_centavos: l.costoUnitarioCentavos })) }
      const o = obj(await api.pedir<unknown>('POST', '/api/compras/revisar-costos', cuerpo))
      return { umbralPb: entero(o.umbral_pb), multiploCentavos: entero(o.multiplo_centavos), revisiones: mapearAlertas(o.revisiones) }
    },
    async anular(id) {
      return mapear(await api.pedir<unknown>('POST', `/api/compras/${id}/anular`, {}))
    },
    async cambiarPedido(id, pedidoId) {
      const o = obj(await api.pedir<unknown>('POST', `/api/compras/${id}/pedido`, { pedido_id: pedidoId }))
      return { compra: mapear(o.compra), anterior: mapearPedidoDeCompra(o.pedido_anterior), nuevo: mapearPedidoDeCompra(o.pedido_nuevo) }
    },
    async aplicarPrecios(compraId, precios) {
      const cuerpo = { precios: precios.map((p) => ({ producto_id: p.productoId, precio_centavos: p.precioCentavos })) }
      const o = obj(await api.pedir<unknown>('POST', `/api/compras/${compraId}/aplicar-precios`, cuerpo))
      return { cambiados: entero(o.cambiados) }
    },
  }
}
