// Cliente HTTP de devoluciones, consulta de ventas, cajón sin venta (G) y
// devolución de señas/envases sin ticket (RF-33, RF-35, RF-39, RN-08, RN-21,
// RN-22, HU-17, CP-41, RNF-12). Importes en centavos enteros; sin float.
// Plan T-PC1-19, tanda 3.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { MAX_IMPORTE_CENTAVOS } from './dinero'
import { exigirId, validadores } from './respuesta'
import { mapearVenta, type TipoItem, type VentaJSON, type VentaTicket } from './ticket'

export type EstadoVentaListado = 'Confirmada' | 'DevueltaParcial' | 'Anulada' | string

export interface VentaResumen {
  id: number
  numeroTicket: number
  turnoId: number
  dispositivoId: number
  clienteId: number | null
  clienteNombre: string | null
  fechaHora: string
  totalFinalCentavos: number
  devueltoCentavos: number
  remanenteCentavos: number
  estado: EstadoVentaListado
  /** Medios aprobados, sin repetir, en orden EFECTIVO, TRANSFERENCIA, QR, TARJETA, FIADO (T-DIS-04). */
  medios?: string[]
  /** Facturación resumida de sus comprobantes (T-DIS-04). */
  factura?: FacturaVentaListado
  /** Algún pago quedó sin factura a propósito (omitido_receptor); solo viene cuando es true (revisión F4). */
  facturaOmitida?: boolean
}

/** Peor estado fiscal de las facturas de la venta (T-DIS-04): SIN, FACTURADA, EN_TRAMITE, REINTENTANDO, CON_ERROR o RECHAZADA. */
export type FacturaVentaListado = 'SIN' | 'FACTURADA' | 'EN_TRAMITE' | 'REINTENTANDO' | 'CON_ERROR' | 'RECHAZADA'

export interface PagoVenta {
  id: number
  medio: string
  montoCentavos: number
  vueltoCentavos: number
  estado: string
  autorizadoPor: number | null
  createdAt: string
}

export interface DevolucionRegistrada {
  id: number
  ventaId: number | null
  tipo: 'VENTA' | 'SENA' | 'ENVASE'
  usuarioId: number
  autorizadoPor: number | null
  motivo: string
  total: boolean
  montoCentavos: number
  fechaHora: string
  createdAt: string
}

export interface ItemDevolvible {
  itemId: number
  tipo: TipoItem
  descripcion: string
  cantidadMilesimas: number
  devueltoMilesimas: number
  disponibleMilesimas: number
  netoPropioCentavos: number
  ajusteGlobalCentavos: number
  valorTotalCentavos: number
}

export interface DetalleVenta {
  venta: VentaTicket
  pagos: PagoVenta[]
  devoluciones: DevolucionRegistrada[]
  remanenteCentavos: number
  mediosRemanentes: Record<string, number>
  itemsDevolvibles: ItemDevolvible[]
  /** Lo que queda para volver a facturar (RF-38); ausente si el servidor no lo mandó. */
  refacturableCentavos?: number
}

/** Tramo por medio; comprobanteId elige la factura que anula, sinNotaCredito dice que ese pago no se facturó (T-PC3-07). */
export interface TramoDevolucion {
  medio: string
  montoCentavos: number
  comprobanteId?: number
  sinNotaCredito?: boolean
}

export interface NotaCreditoPedida {
  id: number
  comprobanteId: number
  montoCentavos: number
  estado: string
}

export interface PedidoDevolucionVenta {
  motivo: string
  total: boolean
  items: Array<{ itemId: number; cantidadMilesimas: number }>
  tramos?: TramoDevolucion[]
  pin: string
}

export interface PedidoDevolverSenaEnvase {
  tipo: 'SENA' | 'ENVASE'
  montoCentavos: number
  motivo: string
  pin: string
}

export interface ResultadoDevolucion {
  devolucion: DevolucionRegistrada
  venta: VentaTicket | null
  abrirCajon: boolean
  notasCredito: NotaCreditoPedida[]
  aviso: string | null
  /** Ese envío ya estaba registrado: no se devolvió de nuevo (ADR 0084). */
  repetida: boolean
}

/** Lo que saldría de una devolución de una venta con descuento por monto (RN-18): lo calcula el backend y no guarda. */
export interface PreviaDevolucion {
  montoCentavos: number
  pagadoCentavos: number
  descuentoPerdidoCentavos: number
  medios: Array<{ medio: string; montoCentavos: number }>
  notaCredito: boolean
}

export interface PedidoPreviaDevolucion {
  total: boolean
  items: Array<{ itemId: number; cantidadMilesimas: number }>
}

export interface ClienteDevolucionesApi {
  previaDevolucion(ventaId: number, p: PedidoPreviaDevolucion): Promise<PreviaDevolucion>
  abrirCajon(pin: string): Promise<{ abierto: boolean }>
  listarVentas(op?: {
    desde?: string
    hasta?: string
    numeroTicket?: number | null
    /** Total exacto en centavos (AND con los demás filtros). T-DIS-04. */
    totalCentavos?: number | null
    /** Medio de pago de la venta (N2). */
    medio?: 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado' | null
    /** Cliente de la venta (N2). */
    clienteId?: number | null
    limite?: number
  }): Promise<VentaResumen[]>
  reimprimirVenta(id: number): Promise<{ numero_ticket: number }>
  detalleVenta(id: number): Promise<DetalleVenta>
  registrarDevolucion(ventaId: number, p: PedidoDevolucionVenta): Promise<ResultadoDevolucion>
  devolverSenaEnvase(p: PedidoDevolverSenaEnvase): Promise<ResultadoDevolucion>
}

interface VentaResumenJSON {
  id: number
  numero_ticket: number
  turno_id: number
  dispositivo_id: number
  cliente_id: number | null
  cliente_nombre: string | null
  fecha_hora: string
  total_final_centavos: number
  devuelto_centavos: number
  remanente_centavos: number
  estado: string
  medios?: string[]
  factura?: FacturaVentaListado
  factura_omitida?: boolean
}

interface PagoSalidaJSON {
  id: number
  medio: string
  monto_centavos: number
  vuelto_centavos: number
  estado: string
  autorizado_por: number | null
  created_at: string
}

interface DevolucionSalidaJSON {
  id: number
  venta_id: number | null
  tipo: 'VENTA' | 'SENA' | 'ENVASE'
  usuario_id: number
  autorizado_por: number | null
  motivo: string
  total: boolean
  monto_centavos: number
  fecha_hora: string
  created_at: string
}

interface ItemDevolvibleJSON {
  item_id: number
  tipo: TipoItem
  descripcion: string
  cantidad_milesimas: number
  devuelto_milesimas: number
  disponible_milesimas: number
  neto_propio_centavos: number
  ajuste_global_centavos: number
  valor_total_centavos: number
}

interface RespuestaListarVentasJSON {
  ventas: VentaResumenJSON[]
}

interface RespuestaDetalleVentaJSON {
  venta: VentaJSON
  pagos: PagoSalidaJSON[]
  devoluciones: DevolucionSalidaJSON[]
  remanente_centavos: number
  medios_remanentes: Record<string, number>
  items_devolvibles: ItemDevolvibleJSON[]
  refacturable_centavos?: number
}

interface RespuestaDevolucionJSON {
  repetida?: boolean
  devolucion: DevolucionSalidaJSON
  venta?: VentaJSON | null
  abrir_cajon: boolean
  notas_credito?: Array<{ id: number; comprobante_id: number; monto_centavos: number; estado: string }> | null
  aviso?: string | null
}

function mapearResultado(r: RespuestaDevolucionJSON): ResultadoDevolucion {
  return {
    devolucion: mapearDevolucion(r.devolucion),
    venta: r.venta ? mapearVenta(r.venta) : null,
    abrirCajon: r.abrir_cajon,
    notasCredito: (r.notas_credito ?? []).map((n) => ({
      id: n.id,
      comprobanteId: n.comprobante_id,
      montoCentavos: n.monto_centavos,
      estado: n.estado,
    })),
    aviso: r.aviso ?? null,
    repetida: r.repetida === true,
  }
}

export const AVISO_DEVOLUCION_REPETIDA = 'Esa devolución ya estaba registrada: no se devolvió de nuevo. Si es otra, cargala otra vez.'

/** Clave del envío sin resolver de cada venta y de «seña o envase» (ADR 0084). Vive fuera de los modales: si la
 * respuesta se perdió y se vuelve a intentar, aun reabriendo la ventana, viaja la misma y no se devuelve dos veces. */
const claves = new Map<string, string>()

async function conClave<T>(destino: string, enviar: (clave: string) => Promise<T>): Promise<T> {
  const clave = claves.get(destino) ?? crypto.randomUUID()
  claves.set(destino, clave)
  try {
    const r = await enviar(clave)
    claves.delete(destino)
    return r
  } catch (e) {
    if (e instanceof ErrorApi && e.codigo === 'clave_repetida') claves.delete(destino)
    throw e
  }
}

function cuerpoTramo(tr: TramoDevolucion): Record<string, unknown> {
  const t: Record<string, unknown> = { medio: tr.medio, monto_centavos: tr.montoCentavos }
  if (tr.comprobanteId !== undefined && tr.comprobanteId !== null) {
    if (!Number.isSafeInteger(tr.comprobanteId) || tr.comprobanteId <= 0) {
      throw new ErrorApi('datos_invalidos', 'Esa factura no es válida.', 0)
    }
    if (tr.sinNotaCredito) {
      throw new ErrorApi('datos_invalidos', 'Elegí una factura o "Sin nota de crédito", no las dos.', 0)
    }
    t.comprobante_id = tr.comprobanteId
  }
  if (tr.sinNotaCredito) t.sin_nota_credito = true
  return t
}

export function textoEstadoVenta(estado: string): string {
  if (estado === 'Confirmada') return 'Confirmada'
  if (estado === 'DevueltaParcial') return 'Devuelta parcial'
  if (estado === 'Anulada') return 'Anulada'
  return estado
}

function mapearDevolucion(d: DevolucionSalidaJSON): DevolucionRegistrada {
  return {
    id: d.id,
    ventaId: d.venta_id,
    tipo: d.tipo,
    usuarioId: d.usuario_id,
    autorizadoPor: d.autorizado_por,
    motivo: d.motivo,
    total: d.total,
    montoCentavos: d.monto_centavos,
    fechaHora: d.fecha_hora,
    createdAt: d.created_at,
  }
}

export function crearClienteDevoluciones(api: Api): ClienteDevolucionesApi {
  const { entero, objeto, lista } = validadores({ estado: 200 })
  return {
    async previaDevolucion(ventaId, p) {
      exigirId(ventaId, 'Esa venta no es válida.')
      const r = objeto(
        await api.pedir<unknown>('POST', `/api/ventas/${ventaId}/devoluciones/previa`, {
          total: p.total,
          items: p.items.map((it) => ({ item_id: it.itemId, cantidad_milesimas: it.cantidadMilesimas })),
        }),
      )
      return {
        montoCentavos: entero(r.monto_centavos),
        pagadoCentavos: entero(r.pagado_centavos),
        descuentoPerdidoCentavos: entero(r.descuento_perdido_centavos),
        medios: lista(r.medios ?? []).map((m) => {
          const o = objeto(m)
          return { medio: String(o.medio), montoCentavos: entero(o.monto_centavos) }
        }),
        notaCredito: r.nota_credito === true,
      }
    },

    async abrirCajon(pin) {
      const limpio = pin.trim()
      // T-PC4-02: vacío = Dueño verificado; si el backend lo exige contesta 409 pin_requerido.
      return api.pedir<{ abierto: boolean }>('POST', '/api/caja/cajon/abrir', { pin: limpio })
    },

    async listarVentas(op = {}) {
      const params = new URLSearchParams()
      if (op.desde) params.set('desde', op.desde)
      if (op.hasta) params.set('hasta', op.hasta)
      if (op.numeroTicket !== undefined && op.numeroTicket !== null) {
        if (!Number.isSafeInteger(op.numeroTicket) || op.numeroTicket <= 0) {
          throw new ErrorApi('datos_invalidos', 'El número de ticket no es válido.', 0)
        }
        params.set('numero_ticket', String(op.numeroTicket))
      }
      if (op.totalCentavos !== undefined && op.totalCentavos !== null) {
        if (!Number.isSafeInteger(op.totalCentavos) || op.totalCentavos <= 0) {
          throw new ErrorApi('datos_invalidos', 'El importe no es válido.', 0)
        }
        params.set('total_centavos', String(op.totalCentavos))
      }
      if (op.medio) params.set('medio', op.medio)
      if (op.clienteId !== undefined && op.clienteId !== null) params.set('cliente_id', String(op.clienteId))
      if (op.limite !== undefined) {
        if (!Number.isSafeInteger(op.limite) || op.limite <= 0) {
          throw new ErrorApi('datos_invalidos', 'El límite de consulta no es válido.', 0)
        }
        params.set('limite', String(op.limite))
      }
      const q = params.toString()
      const r = await api.pedir<RespuestaListarVentasJSON>('GET', q === '' ? '/api/ventas' : `/api/ventas?${q}`)
      return r.ventas.map((v) => ({
        id: v.id,
        numeroTicket: v.numero_ticket,
        turnoId: v.turno_id,
        dispositivoId: v.dispositivo_id,
        clienteId: v.cliente_id,
        clienteNombre: v.cliente_nombre,
        fechaHora: v.fecha_hora,
        totalFinalCentavos: v.total_final_centavos,
        devueltoCentavos: v.devuelto_centavos,
        remanenteCentavos: v.remanente_centavos,
        estado: v.estado,
        ...(v.medios !== undefined ? { medios: v.medios } : {}),
        ...(v.factura !== undefined ? { factura: v.factura } : {}),
        ...(v.factura_omitida ? { facturaOmitida: true } : {}),
      }))
    },

    async reimprimirVenta(id) {
      if (!Number.isSafeInteger(id) || id <= 0) {
        throw new ErrorApi('datos_invalidos', 'Esa venta no es válida.', 0)
      }
      return api.pedir<{ numero_ticket: number }>('POST', `/api/ventas/${id}/reimprimir`)
    },

    async detalleVenta(id) {
      if (!Number.isSafeInteger(id) || id <= 0) {
        throw new ErrorApi('datos_invalidos', 'Esa venta no es válida.', 0)
      }
      const r = await api.pedir<RespuestaDetalleVentaJSON>('GET', `/api/ventas/${id}`)
      if (!r.venta) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return {
        venta: mapearVenta(r.venta),
        pagos: r.pagos.map((p) => ({
          id: p.id,
          medio: p.medio,
          montoCentavos: p.monto_centavos,
          vueltoCentavos: p.vuelto_centavos,
          estado: p.estado,
          autorizadoPor: p.autorizado_por,
          createdAt: p.created_at,
        })),
        devoluciones: r.devoluciones.map(mapearDevolucion),
        remanenteCentavos: r.remanente_centavos,
        mediosRemanentes: r.medios_remanentes,
        itemsDevolvibles: r.items_devolvibles.map((it) => ({
          itemId: it.item_id,
          tipo: it.tipo,
          descripcion: it.descripcion,
          cantidadMilesimas: it.cantidad_milesimas,
          devueltoMilesimas: it.devuelto_milesimas,
          disponibleMilesimas: it.disponible_milesimas,
          netoPropioCentavos: it.neto_propio_centavos,
          ajusteGlobalCentavos: it.ajuste_global_centavos,
          valorTotalCentavos: it.valor_total_centavos,
        })),
        ...(typeof r.refacturable_centavos === 'number' ? { refacturableCentavos: r.refacturable_centavos } : {}),
      }
    },

    async registrarDevolucion(ventaId, p) {
      if (!Number.isSafeInteger(ventaId) || ventaId <= 0) {
        throw new ErrorApi('datos_invalidos', 'Esa venta no es válida.', 0)
      }
      const motivo = p.motivo.trim()
      if (motivo === '' || [...motivo].length > 500) {
        throw new ErrorApi('datos_invalidos', 'Ingresá un motivo de hasta 500 caracteres para registrar la devolución.', 0)
      }
      const pin = p.pin.trim()
      // T-PC4-02: pin vacío = Dueño verificado; si el backend lo exige contesta 409 pin_requerido.
      if (!p.total && p.items.length === 0) {
        throw new ErrorApi('datos_invalidos', 'Elegí al menos un ítem para devolver.', 0)
      }
      const cuerpo = {
        motivo,
        total: p.total,
        items: p.items.map((it) => ({
          item_id: it.itemId,
          cantidad_milesimas: it.cantidadMilesimas,
        })),
        tramos: (p.tramos ?? []).map(cuerpoTramo),
        pin,
      }
      const r = await conClave(`venta:${ventaId}`, (clave) =>
        api.pedir<RespuestaDevolucionJSON>('POST', `/api/ventas/${ventaId}/devoluciones`, { ...cuerpo, clave_solicitud: clave }),
      )
      return mapearResultado(r)
    },

    async devolverSenaEnvase(p) {
      if (p.tipo !== 'SENA' && p.tipo !== 'ENVASE') {
        throw new ErrorApi('datos_invalidos', 'El tipo tiene que ser seña o envase.', 0)
      }
      if (!Number.isSafeInteger(p.montoCentavos) || p.montoCentavos <= 0 || p.montoCentavos > MAX_IMPORTE_CENTAVOS) {
        throw new ErrorApi('datos_invalidos', 'Ingresá un monto mayor a $0.', 0)
      }
      const motivo = p.motivo.trim()
      if (motivo === '' || [...motivo].length > 500) {
        throw new ErrorApi('datos_invalidos', 'Ingresá un motivo de hasta 500 caracteres.', 0)
      }
      const pin = p.pin.trim()
      // T-PC4-02: pin vacío = Dueño verificado; si el backend lo exige contesta 409 pin_requerido.
      const r = await conClave('sena-envase', (clave) =>
        api.pedir<RespuestaDevolucionJSON>('POST', '/api/caja/senas-envases/devolucion', {
          tipo: p.tipo,
          monto_centavos: p.montoCentavos,
          motivo,
          pin,
          clave_solicitud: clave,
        }),
      )
      return mapearResultado(r)
    },
  }
}
