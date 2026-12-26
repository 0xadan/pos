// Cliente HTTP de la agenda de proveedores (RF-43, RF-90, HU-14, CP-71): pagos pendientes, avisos, comparación de un
// pedido contra lo recibido y cierre del pedido. Importes en centavos y cantidades en milésimas, siempre enteros
// (RNF-12). El backend calcula situación, avisos y diferencias: la pantalla no recalcula fechas. Contrato:
// docs/tareas/T-PC6-03/02-plan.md. Plan de pantalla T-PC6-03, tanda 1.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { mapearPedido, type EstadoPedido, type Pedido } from './reposicionApi'

export type EstadoPago = 'PENDIENTE' | 'PAGADO' | 'ANULADO'
export type SituacionPago = 'VENCIDO' | 'VENCE_HOY' | 'VENCE_MANANA' | 'AL_DIA'
export type NivelAviso = 'advertencia' | 'grave'
export type SituacionRenglon = 'COMPLETO' | 'FALTA' | 'DE_MENOS' | 'DE_MAS' | 'NO_PEDIDO'

export interface PagoPendiente {
  id: number
  proveedorId: number
  proveedorNombre: string
  concepto: string
  montoCentavos: number
  /** AAAA-MM-DD, día local. */
  vence: string
  estado: EstadoPago
  /** null si el pago no está PENDIENTE. */
  situacion: SituacionPago | null
  diasParaVencer: number | null
  usuarioId: number
  usuarioNombre: string
  cerradoPorUsuarioId: number | null
  cerradoEn: string | null
  /** Quién lo marcó o anuló. */
  cerradoPorNombre?: string
  createdAt: string
  /** «mensual» si al marcarlo pagado se anota el del mes siguiente. */
  repite: 'mensual' | null
  compraId: number | null
  /** El pago que este reemplaza (se deshizo su «pagado»). */
  reabrePagoId: number | null
  reabiertoComoId: number | null
  /** Solo en la respuesta de «pagado», si anotó el del mes siguiente. */
  siguiente?: { id: number; vence: string }
}

export interface AvisoPago {
  codigo: string
  nivel: NivelAviso
  texto: string
  datos: {
    pagoPendienteId: number
    proveedorId: number
    proveedorNombre: string
    concepto: string
    montoCentavos: number
    vence: string
    diasParaVencer: number
  }
}

export interface CompraDePedido {
  id: number
  fecha: string
  numeroComprobante: string | null
  origen: string
  totalCentavos: number
}

export interface RenglonComparacion {
  productoId: number
  descripcion: string
  pedidoMilesimas: number
  recibidoMilesimas: number
  faltanteMilesimas: number
  sobranteMilesimas: number
  situacion: SituacionRenglon
}

export interface ResumenComparacion {
  completos: number
  faltan: number
  deMenos: number
  deMas: number
  noPedidos: number
}

export interface ComparacionPedido {
  pedidoId: number
  proveedorId: number
  proveedorNombre: string
  estado: EstadoPedido
  enviadoEn: string | null
  cerradoEn: string | null
  compras: CompraDePedido[]
  renglones: RenglonComparacion[]
  resumen: ResumenComparacion
}

export interface FiltroPagos {
  estado?: EstadoPago
  proveedorId?: number | null
  limite?: number
}

export interface CuerpoPago {
  claveSolicitud: string
  proveedorId: number
  concepto: string
  montoCentavos: number
  vence: string
  aceptarRepetido?: boolean
  repite?: 'mensual' | null
}

export interface ClienteAgenda {
  pagos(f?: FiltroPagos): Promise<PagoPendiente[]>
  pago(id: number): Promise<PagoPendiente>
  /** `creado` = 201; false = 200 (la clave ya se había usado con los mismos datos). */
  crearPago(cuerpo: CuerpoPago): Promise<{ pago: PagoPendiente; creado: boolean }>
  pagado(id: number): Promise<PagoPendiente>
  anularPago(id: number): Promise<PagoPendiente>
  /** Deshace un pago marcado pagado: devuelve el pendiente que lo reemplaza (otro id). No toca la caja. */
  reabrir(id: number): Promise<PagoPendiente>
  avisos(): Promise<AvisoPago[]>
  comparacion(pedidoId: number): Promise<ComparacionPedido>
  recibido(pedidoId: number): Promise<Pedido>
  anularPedido(pedidoId: number): Promise<Pedido>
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

function enteroONulo(v: unknown): number | null {
  return v === null || v === undefined ? null : entero(v)
}

function texto(v: unknown): string {
  if (typeof v !== 'string') throw invalido()
  return v
}

function textoONulo(v: unknown): string | null {
  return v === null || v === undefined ? null : texto(v)
}

function lista(v: unknown): unknown[] {
  if (!Array.isArray(v)) throw invalido()
  return v
}

function uno<T extends string>(v: unknown, validos: readonly T[]): T {
  if (typeof v !== 'string' || !(validos as readonly string[]).includes(v)) throw invalido()
  return v as T
}

const ESTADOS_PAGO = ['PENDIENTE', 'PAGADO', 'ANULADO'] as const
const SITUACIONES_PAGO = ['VENCIDO', 'VENCE_HOY', 'VENCE_MANANA', 'AL_DIA'] as const
const ESTADOS_PEDIDO = ['BORRADOR', 'ENVIADO', 'RECIBIDO', 'ANULADO'] as const
const SITUACIONES_RENGLON = ['COMPLETO', 'FALTA', 'DE_MENOS', 'DE_MAS', 'NO_PEDIDO'] as const

export function mapearPago(v: unknown): PagoPendiente {
  const o = obj(v)
  return {
    id: entero(o.id),
    proveedorId: entero(o.proveedor_id),
    proveedorNombre: texto(o.proveedor_nombre),
    concepto: texto(o.concepto),
    montoCentavos: entero(o.monto_centavos),
    vence: texto(o.vence),
    estado: uno(o.estado, ESTADOS_PAGO),
    situacion: o.situacion === null || o.situacion === undefined ? null : uno(o.situacion, SITUACIONES_PAGO),
    diasParaVencer: enteroONulo(o.dias_para_vencer),
    usuarioId: entero(o.usuario_id),
    usuarioNombre: texto(o.usuario_nombre),
    cerradoPorUsuarioId: enteroONulo(o.cerrado_por_usuario_id),
    cerradoEn: textoONulo(o.cerrado_en),
    createdAt: texto(o.created_at),
    repite: o.repite === 'mensual' ? 'mensual' : null,
    compraId: enteroONulo(o.compra_id),
    reabrePagoId: enteroONulo(o.reabre_pago_id),
    reabiertoComoId: enteroONulo(o.reabierto_como_id),
    ...(typeof o.cerrado_por_nombre === 'string' && o.cerrado_por_nombre !== '' ? { cerradoPorNombre: o.cerrado_por_nombre } : {}),
    ...(o.siguiente === null || o.siguiente === undefined ? {} : { siguiente: mapearSiguiente(o.siguiente) }),
  }
}

function mapearSiguiente(v: unknown): { id: number; vence: string } {
  const o = obj(v)
  return { id: entero(o.id), vence: texto(o.vence) }
}

function mapearAviso(v: unknown): AvisoPago {
  const o = obj(v)
  const d = obj(o.datos)
  return {
    codigo: texto(o.codigo),
    nivel: uno(o.nivel, ['advertencia', 'grave'] as const),
    texto: texto(o.texto),
    datos: {
      pagoPendienteId: entero(d.pago_pendiente_id),
      proveedorId: entero(d.proveedor_id),
      proveedorNombre: texto(d.proveedor_nombre),
      concepto: texto(d.concepto),
      montoCentavos: entero(d.monto_centavos),
      vence: texto(d.vence),
      diasParaVencer: entero(d.dias_para_vencer),
    },
  }
}

function mapearComparacion(v: unknown): ComparacionPedido {
  const o = obj(v)
  const r = obj(o.resumen)
  return {
    pedidoId: entero(o.pedido_id),
    proveedorId: entero(o.proveedor_id),
    proveedorNombre: texto(o.proveedor_nombre),
    estado: uno(o.estado, ESTADOS_PEDIDO),
    enviadoEn: textoONulo(o.enviado_en),
    cerradoEn: textoONulo(o.cerrado_en),
    compras: lista(o.compras ?? []).map((c) => {
      const x = obj(c)
      return {
        id: entero(x.id),
        fecha: texto(x.fecha),
        numeroComprobante: textoONulo(x.numero_comprobante),
        origen: texto(x.origen),
        totalCentavos: entero(x.total_centavos),
      }
    }),
    renglones: lista(o.renglones ?? []).map((c) => {
      const x = obj(c)
      return {
        productoId: entero(x.producto_id),
        descripcion: texto(x.descripcion),
        pedidoMilesimas: entero(x.pedido_milesimas),
        recibidoMilesimas: entero(x.recibido_milesimas),
        faltanteMilesimas: entero(x.faltante_milesimas),
        sobranteMilesimas: entero(x.sobrante_milesimas),
        situacion: uno(x.situacion, SITUACIONES_RENGLON),
      }
    }),
    resumen: {
      completos: entero(r.completos),
      faltan: entero(r.faltan),
      deMenos: entero(r.de_menos),
      deMas: entero(r.de_mas),
      noPedidos: entero(r.no_pedidos),
    },
  }
}

export function crearClienteAgenda(api: Api): ClienteAgenda {
  return {
    async pagos(f) {
      const p = new URLSearchParams()
      if (f?.estado !== undefined) p.set('estado', f.estado)
      if (f?.proveedorId != null) p.set('proveedor_id', String(f.proveedorId))
      if (f?.limite !== undefined) p.set('limite', String(f.limite))
      const qs = p.toString()
      return lista(await api.pedir<unknown>('GET', qs === '' ? '/api/pagos-pendientes' : `/api/pagos-pendientes?${qs}`)).map(mapearPago)
    },
    async pago(id) {
      return mapearPago(await api.pedir<unknown>('GET', `/api/pagos-pendientes/${id}`))
    },
    async crearPago(c) {
      let estado = 0
      const cuerpo: Record<string, unknown> = {
        clave_solicitud: c.claveSolicitud,
        proveedor_id: c.proveedorId,
        concepto: c.concepto,
        monto_centavos: c.montoCentavos,
        vence: c.vence,
      }
      if (c.aceptarRepetido === true) cuerpo.aceptar_repetido = true
      if (c.repite != null) cuerpo.repite = c.repite
      const r = await api.pedir<unknown>('POST', '/api/pagos-pendientes', cuerpo, { alEstado: (e) => (estado = e) })
      return { pago: mapearPago(r), creado: estado === 201 }
    },
    async pagado(id) {
      return mapearPago(await api.pedir<unknown>('POST', `/api/pagos-pendientes/${id}/pagado`, {}))
    },
    async anularPago(id) {
      return mapearPago(await api.pedir<unknown>('POST', `/api/pagos-pendientes/${id}/anular`, {}))
    },
    async reabrir(id) {
      return mapearPago(await api.pedir<unknown>('POST', `/api/pagos-pendientes/${id}/reabrir`, {}))
    },
    async avisos() {
      const o = obj(await api.pedir<unknown>('GET', '/api/pagos-pendientes/avisos'))
      return lista(o.avisos ?? []).map(mapearAviso)
    },
    async comparacion(pedidoId) {
      return mapearComparacion(await api.pedir<unknown>('GET', `/api/pedidos/${pedidoId}/comparacion`))
    },
    async recibido(pedidoId) {
      return mapearPedido(await api.pedir<unknown>('POST', `/api/pedidos/${pedidoId}/recibido`, {}))
    },
    async anularPedido(pedidoId) {
      return mapearPedido(await api.pedir<unknown>('POST', `/api/pedidos/${pedidoId}/anular`, {}))
    },
  }
}
