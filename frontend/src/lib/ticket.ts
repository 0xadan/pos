// Cliente HTTP del ticket de caja y categorías activas (RF-01, RF-05, RF-20,
// RF-68, RN-20, RN-21, CP-01, CP-02, RNF-12). Sin reintentos automáticos en POST.
// Plan T-PC1-10.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import type { EstadoDeuda } from './clientesApi'
import { receptorAJSON, type MedioPago, type PagoParcialCobro, type ReceptorCobro, type ReceptorJSON } from './cobro'
import { MAX_GRAMOS_PESABLE, MAX_IMPORTE_CENTAVOS, MAX_MULTIPLICADOR } from './dinero'

export type { MedioPago } from './cobro'

export type TipoItem = 'PRODUCTO' | 'GENERICO' | 'PESABLE' | 'AJUSTE' | 'SENA' | 'ENVASE'
export type OrigenCodigo = 'lector' | 'teclado'

export type TipoOfertaItem = 'PRECIO' | 'CANTIDAD' | 'ESCALERA' | 'COMBO' | 'CRUZADA' | 'CATEGORIA' | 'MONTO'

/** Descuento por monto puesto en el ticket (RF-14, RN-18). El importe es negativo; la base es el «sobre». */
export interface DescuentoMonto {
  ofertaId: number
  descuentoPb: number
  montoMinimoCentavos: number
  baseCentavos: number
  importeCentavos: number
}

/** Descuento a mano al total que hoy no suma porque vale más el de monto. */
export interface DescuentoEnPausa {
  itemId: number
  descripcion: string
  importeCentavos: number
}

export interface ItemTicket {
  /** Segunda línea propia del renglón («sobre $22.950», «−$500 sin aplicar»). */
  detalle?: string
  /** Descuento a mano en pausa: no suma. */
  enPausa?: boolean
  id: number
  productoId: number | null
  itemAjustadoId?: number | null
  /** Oferta que dio este ítem o su ajuste (RF-84); null sin oferta. */
  ofertaId?: number | null
  /** Tipo de esa oferta: las de precio llevan la palabra «Oferta» (propuesta 0130). */
  ofertaTipo?: TipoOfertaItem | null
  /** En el ajuste: cuántas veces entró la oferta en el ticket; ausente si no se sabe. */
  ofertaVeces?: number
  tipo: TipoItem
  descripcion: string
  cantidadMilesimas: number
  unidadesPorPack: number
  precioUnitarioCentavos: number
  importeCentavos: number
  /** Rubro del producto, para la insignia del ticket; ausente si el backend no lo manda. */
  rubroNombre?: string
  /** Vencimiento de la ficha, «AAAA-MM-DD»; ausente sin fecha (RF-36). */
  venceEl?: string
}

export interface ClienteVentaEnTicket {
  id: number
  nombre: string
  telefono: string | null
  limiteCentavos: number
  saldoCentavos: number
  estadoDeuda: EstadoDeuda
}

export interface VentaTicket {
  id: number
  numeroTicket: number
  turnoId: number
  estado: string
  fechaHora: string
  totalBrutoCentavos: number
  ajustesCentavos: number
  totalFinalCentavos: number
  unidades: number
  ultimoItemId: number | null
  clienteId?: number | null
  cliente?: ClienteVentaEnTicket | null
  items: ItemTicket[]
  descuentoMonto?: DescuentoMonto | null
  descuentosEnPausa?: DescuentoEnPausa[]
  pagosParciales?: PagoParcialCobro[]
  restanteCentavos?: number
  cobroAbierto?: boolean
  /** Marca de factura (tecla C, T-PC3-04). */
  facturarManual?: boolean
  /** Nota del ticket (N3); sale al pie del ticket impreso. */
  nota?: string
  /** Seña para reconocerlo en la lista de espera (RF-02); no sale impresa. */
  sena?: string
}

/** Si Cobrar está habilitado y por cuánto (total o restante tras pagos parciales). */
export function cobroHabilitado(venta: VentaTicket | null): { habilitado: boolean; montoCentavos: number } {
  const no = { habilitado: false, montoCentavos: 0 }
  if (venta === null || venta.items.length === 0) return no
  if (venta.estado === 'EnCurso') return { habilitado: true, montoCentavos: venta.totalFinalCentavos }
  if (venta.estado !== 'EsperandoPago') return no
  const restante = venta.restanteCentavos
  if (venta.cobroAbierto === false && restante !== undefined && restante > 0) {
    return { habilitado: true, montoCentavos: restante }
  }
  return no
}

/** Cobrar se puede abrir: sin pagos parciales alcanza con tener ítems; con parciales, el backend dice si hay un cobro abierto. */
export function puedeAbrirCobro(venta: VentaTicket | null): boolean {
  if (venta === null || venta.items.length === 0) return false
  if (!(venta.pagosParciales ?? []).some((p) => p.pasadoManual !== true)) return true
  return cobroHabilitado(venta).habilitado
}

export const AVISO_COBRO_EN_CURSO = 'Esta venta tiene un cobro en curso.'
export const AVISO_FALTA_COBRAR = 'Falta cobrar una parte de esta venta. Tocá Cobrar para seguir.'

/** Aviso cuando no se pudo reabrir el cobro tras un tramo parcial (T-PC2-07, H6). */
export function avisoReaperturaFallida(venta: VentaTicket | null): string {
  if (venta !== null && venta.items.length > 0 && (venta.pagosParciales ?? []).some((p) => p.pasadoManual !== true)) {
    return AVISO_COBRO_EN_CURSO
  }
  return AVISO_FALTA_COBRAR
}

export interface ProductoRapidoCreado {
  id: number
  nombre: string
  marca: string | null
  categoriaId: number
  precioVentaCentavos: number
  costoCentavos: number
  costoReal: boolean
  codigo: string
}

export interface CategoriaActiva {
  id: number
  rubroId: number
  nombre: string
  margenObjetivoPb: number
  /** Nombre del rubro (de GET /api/rubros); vacío si no se pudo leer. */
  rubroNombre?: string
}

export interface PedidoEscanear {
  codigo: string
  origen: OrigenCodigo
  multiplicador?: number
  importeCentavos?: number | null
}

export interface PedidoProductoRapido {
  codigo: string
  nombre: string
  precioVentaCentavos: number
  categoriaId: number
  marca?: string | null
  costoCentavos?: number
  multiplicador?: number
  /** IVA que se suma al costo, en puntos básicos; con él, `costoCentavos` es sin IVA (RF-92). Solo el Dueño. */
  ivaPb?: number
  /** Grupo de precio al que se suma (RF-93). Solo el Dueño. */
  grupoPrecioId?: number
  /** Toma el precio y el costo del grupo cuando difieren (409 `precio_distinto`). */
  confirmarDiferencia?: boolean
}

export interface PedidoAgregarPesable {
  productoId: number
  gramosMilesimas?: number
  importeCentavos?: number
}

export interface PedidoAgregarProducto {
  productoId: number
  multiplicador?: number
}

export interface PagoCobroTicket {
  id: number
  ventaId: number
  turnoId: number
  medio: MedioPago
  montoCentavos: number
  vueltoCentavos: number
  estado: string
  cuentaCobroId?: number | null
  autorizadoPor: number | null
  marcaTarjeta?: string | null
  ultimos4?: string | null
  cuotas?: number | null
  lote?: string | null
  cupon?: string | null
  createdAt: string
}

export interface TramoCobroPedido {
  medio: MedioPago
  montoCentavos: number
  efectivoRecibidoCentavos?: number | null
  cuentaCobroId?: number | null
  marcaTarjeta?: string | null
  ultimos4?: string | null
  cuotas?: number | null
  recargoPb?: number | null
  lote?: string | null
  cupon?: string | null
}

export interface PedidoCobrar {
  /** La venta que la pantalla estaba cobrando (N-31): si en la caja ya hay otro ticket, el backend no cobra nada. */
  ventaId?: number
  /** El total del ticket que se veía al confirmar (M6): si ya es otro, el backend no cobra (`ticket_modificado`). */
  totalCentavos?: number
  pagos: TramoCobroPedido[]
  imprimir?: boolean
  pin?: string
  /** CUIT de la factura de la parte efectivo/fiado con C (T-PC3-04, RN-16). Se manda como cuit_factura. */
  cuitFactura?: string
  /** T-PC3-05: receptor de la factura (obligatorio desde el tope, RN-09) y confirmación de rubro (RF-54). */
  receptor?: ReceptorCobro
  /** Cuentas (ids) de los tramos digitales cuyo rubro faltante se confirmó con «Cobrar igual». */
  rubrosConfirmados?: number[]
  /** CUIT de la C (efectivo/fiado) cuyo rubro faltante se confirmó. */
  rubrosConfirmadosC?: string[]
  /** Claves de los cobros iguales de los que se dijo «es otra» (RN-03). */
  transferenciasVistas?: string[]
}

export interface CuitFacturable {
  cuit: string
  razonSocial: string
}

export interface ResultadoAlternarFactura {
  venta: VentaTicket
  cuits: CuitFacturable[]
}

export interface ResultadoCobroTicket {
  venta: VentaTicket
  pagos: PagoCobroTicket[]
  vueltoCentavos: number
  efectivoRecibidoCentavos: number
  recargoTarjetaCentavos?: number
  imprimir: boolean
}

export type TipoAjuste = 'RECARGO' | 'DESCUENTO'
export type AlcanceAjuste = 'TOTAL' | 'ITEM'
export type ModoAjuste = 'IMPORTE' | 'PORCENTAJE'

export interface PedidoAgregarAjuste {
  tipo: TipoAjuste
  alcance: AlcanceAjuste
  itemId?: number | null
  modo: ModoAjuste
  valor: number
  descripcion?: string
  pin?: string
}

export interface PedidoAgregarSenaEnvase {
  tipo: 'SENA' | 'ENVASE'
  montoCentavos: number
  cantidad?: number
  descripcion?: string
}

export interface ClienteTicket {
  obtener(): Promise<VentaTicket | null>
  escanear(p: PedidoEscanear): Promise<VentaTicket>
  suprimirItem(itemId: number): Promise<VentaTicket>
  /** La X: quita el renglón entero en un solo paso, que «Deshacer» devuelve completo (RF-02). */
  quitarItem(itemId: number): Promise<VentaTicket>
  /** «+» de una línea: suma una unidad (o pack) como un re-escaneo (T-DIS-05 1.2). */
  sumarItem(itemId: number): Promise<VentaTicket>
  crearProductoRapido(p: PedidoProductoRapido): Promise<{ venta: VentaTicket; producto: ProductoRapidoCreado }>
  listarCategoriasActivas(): Promise<CategoriaActiva[]>
  agregarPesable(p: PedidoAgregarPesable): Promise<VentaTicket>
  agregarProducto(p: PedidoAgregarProducto): Promise<VentaTicket>
  asignarCliente?(clienteId: number | null): Promise<VentaTicket | null>
  cobrar?(p: PedidoCobrar): Promise<ResultadoCobroTicket>
  /** T-PC3-04 (RF-10): tecla C. PUT /api/caja/ticket/factura {facturar} → ticket y CUIT aptos. */
  alternarFactura?(facturar: boolean): Promise<ResultadoAlternarFactura>
  cancelar?(motivo?: string): Promise<VentaTicket>
  agregarAjuste?(p: PedidoAgregarAjuste): Promise<VentaTicket>
  agregarSenaEnvase?(p: PedidoAgregarSenaEnvase): Promise<VentaTicket>
}

export interface ClienteTicketCompleto extends ClienteTicket {
  asignarCliente(clienteId: number | null): Promise<VentaTicket | null>
  cobrar(p: PedidoCobrar): Promise<ResultadoCobroTicket>
  cancelar(motivo?: string): Promise<VentaTicket>
  agregarAjuste(p: PedidoAgregarAjuste): Promise<VentaTicket>
  agregarSenaEnvase(p: PedidoAgregarSenaEnvase): Promise<VentaTicket>
}

interface ItemVentaJSON {
  id: number
  producto_id: number | null
  item_ajustado_id?: number | null
  oferta_id?: number | null
  oferta_tipo?: TipoOfertaItem | null
  oferta_veces?: number
  tipo: TipoItem
  descripcion: string
  cantidad_milesimas: number
  unidades_por_pack: number
  precio_unitario_centavos: number
  importe_centavos: number
  rubro_nombre?: string
  vence_el?: string
}

interface ClienteVentaJSON {
  id: number
  nombre: string
  telefono: string | null
  limite_centavos: number
  saldo_centavos: number
  estado_deuda: EstadoDeuda
}

export interface VentaJSON {
  id: number
  numero_ticket: number
  turno_id: number
  estado: string
  fecha_hora: string
  total_bruto_centavos: number
  ajustes_centavos: number
  total_final_centavos: number
  unidades: number
  ultimo_item_id: number | null
  cliente_id?: number | null
  cliente?: ClienteVentaJSON | null
  items: ItemVentaJSON[]
  facturar_manual?: boolean
  nota?: string | null
  sena?: string | null
  descuento_monto?: {
    oferta_id: number
    descuento_pb: number
    monto_minimo_centavos: number
    base_centavos: number
    importe_centavos: number
  } | null
  descuentos_en_pausa?: { item_id: number; descripcion: string; importe_centavos: number }[] | null
}

interface RespuestaVentaJSON {
  venta: VentaJSON | null
  pagos_parciales?: { medio: MedioPago; cuenta_cobro_id: number | null; monto_centavos: number; pasado_manual?: boolean }[]
  restante_centavos?: number
  cobro_abierto?: boolean
}

interface ProductoRapidoJSON {
  id: number
  nombre: string
  marca: string | null
  categoria_id: number
  precio_venta_centavos: number
  costo_centavos: number
  costo_real: boolean
  codigo: string
}

interface RespuestaProductoRapidoJSON {
  venta: VentaJSON | null
  producto: ProductoRapidoJSON
}

interface CategoriaJSON {
  id: number
  rubro_id: number
  nombre: string
  margen_objetivo_pb: number
  activo?: boolean
}

interface PagoCobroJSON {
  id: number
  venta_id?: number
  turno_id?: number
  medio: MedioPago
  monto_centavos: number
  vuelto_centavos: number
  estado: string
  cuenta_cobro_id?: number | null
  autorizado_por: number | null
  marca_tarjeta?: string | null
  ultimos4?: string | null
  cuotas?: number | null
  lote?: string | null
  cupon?: string | null
  created_at: string
}

interface RespuestaCobrarJSON {
  venta: VentaJSON | null
  pagos: PagoCobroJSON[]
  vuelto_centavos: number
  efectivo_recibido_centavos: number
  recargo_tarjeta_centavos?: number
  imprimir: boolean
}

interface RespuestaCancelarJSON {
  venta: VentaJSON | null
  cancelada: VentaJSON | null
}

function mapearItem(it: ItemVentaJSON): ItemTicket {
  const item: ItemTicket = {
    id: it.id,
    productoId: it.producto_id,
    tipo: it.tipo,
    descripcion: it.descripcion,
    cantidadMilesimas: it.cantidad_milesimas,
    unidadesPorPack: it.unidades_por_pack,
    precioUnitarioCentavos: it.precio_unitario_centavos,
    importeCentavos: it.importe_centavos,
  }
  if (it.item_ajustado_id !== undefined) item.itemAjustadoId = it.item_ajustado_id
  if (it.oferta_id !== undefined) item.ofertaId = it.oferta_id
  if (it.oferta_tipo) item.ofertaTipo = it.oferta_tipo
  if (it.oferta_veces) item.ofertaVeces = it.oferta_veces
  if (it.rubro_nombre) item.rubroNombre = it.rubro_nombre
  if (it.vence_el) item.venceEl = it.vence_el
  return item
}

function mapearClienteVenta(c: ClienteVentaJSON): ClienteVentaEnTicket {
  return {
    id: c.id,
    nombre: c.nombre,
    telefono: c.telefono,
    limiteCentavos: c.limite_centavos,
    saldoCentavos: c.saldo_centavos,
    estadoDeuda: c.estado_deuda,
  }
}

export function mapearVenta(v: VentaJSON): VentaTicket {
  const venta: VentaTicket = {
    id: v.id,
    numeroTicket: v.numero_ticket,
    turnoId: v.turno_id,
    estado: v.estado,
    fechaHora: v.fecha_hora,
    totalBrutoCentavos: v.total_bruto_centavos,
    ajustesCentavos: v.ajustes_centavos,
    totalFinalCentavos: v.total_final_centavos,
    unidades: v.unidades,
    ultimoItemId: v.ultimo_item_id,
    items: v.items.map(mapearItem),
  }
  if (v.cliente_id !== undefined) venta.clienteId = v.cliente_id
  if (v.cliente !== undefined) venta.cliente = v.cliente === null ? null : mapearClienteVenta(v.cliente)
  if (v.facturar_manual !== undefined) venta.facturarManual = v.facturar_manual
  if (v.nota) venta.nota = v.nota
  if (v.sena) venta.sena = v.sena
  if (v.descuento_monto !== undefined) {
    const d = v.descuento_monto
    venta.descuentoMonto =
      d === null
        ? null
        : {
            ofertaId: d.oferta_id,
            descuentoPb: d.descuento_pb,
            montoMinimoCentavos: d.monto_minimo_centavos,
            baseCentavos: d.base_centavos,
            importeCentavos: d.importe_centavos,
          }
  }
  if (v.descuentos_en_pausa !== undefined) {
    venta.descuentosEnPausa = (v.descuentos_en_pausa ?? []).map((p) => ({ itemId: p.item_id, descripcion: p.descripcion, importeCentavos: p.importe_centavos }))
  }
  return venta
}

function mapearProductoRapido(p: ProductoRapidoJSON): ProductoRapidoCreado {
  return {
    id: p.id,
    nombre: p.nombre,
    marca: p.marca,
    categoriaId: p.categoria_id,
    precioVentaCentavos: p.precio_venta_centavos,
    costoCentavos: p.costo_centavos,
    costoReal: p.costo_real,
    codigo: p.codigo,
  }
}

function exigirEnteroEnRango(n: number, min: number, max: number, mensaje: string): void {
  if (!Number.isSafeInteger(n) || n < min || n > max) {
    throw new ErrorApi('datos_invalidos', mensaje, 0)
  }
}

export function crearClienteTicket(api: Api): ClienteTicketCompleto {
  return {
    async obtener() {
      const r = await api.pedir<RespuestaVentaJSON>('GET', '/api/caja/ticket')
      if (r.venta === null) return null
      const venta = mapearVenta(r.venta)
      if (r.pagos_parciales !== undefined) {
        venta.pagosParciales = r.pagos_parciales.map((p) => ({
          medio: p.medio,
          cuentaCobroId: p.cuenta_cobro_id,
          montoCentavos: p.monto_centavos,
          ...(p.pasado_manual === true ? { pasadoManual: true } : {}),
        }))
      }
      if (r.restante_centavos !== undefined) venta.restanteCentavos = r.restante_centavos
      if (r.cobro_abierto !== undefined) venta.cobroAbierto = r.cobro_abierto
      return venta
    },

    async escanear(p) {
      const codigo = p.codigo.trim()
      if (codigo === '') throw new ErrorApi('datos_invalidos', 'Ingresá un código válido.', 0)
      if (p.origen !== 'lector' && p.origen !== 'teclado') {
        throw new ErrorApi('datos_invalidos', 'El origen del código no es válido.', 0)
      }
      const multiplicador = p.multiplicador ?? 1
      exigirEnteroEnRango(multiplicador, 1, MAX_MULTIPLICADOR, 'El multiplicador tiene que ser un entero entre 1 y 1000.')
      const importe = p.importeCentavos ?? null
      if (importe !== null) {
        exigirEnteroEnRango(importe, 1, MAX_IMPORTE_CENTAVOS, 'Ingresá un importe mayor a $0.')
      }

      const r = await api.pedir<RespuestaVentaJSON>('POST', '/api/caja/ticket/escanear', {
        codigo,
        origen: p.origen,
        multiplicador,
        importe_centavos: importe,
      })
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return mapearVenta(r.venta)
    },

    async suprimirItem(itemId) {
      if (!Number.isSafeInteger(itemId) || itemId <= 0) {
        throw new ErrorApi('datos_invalidos', 'Ese ítem no es válido.', 0)
      }
      const r = await api.pedir<RespuestaVentaJSON>('POST', `/api/caja/ticket/items/${itemId}/supr`)
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return mapearVenta(r.venta)
    },

    async quitarItem(itemId) {
      if (!Number.isSafeInteger(itemId) || itemId <= 0) {
        throw new ErrorApi('datos_invalidos', 'Ese ítem no es válido.', 0)
      }
      const r = await api.pedir<RespuestaVentaJSON>('POST', `/api/caja/ticket/items/${itemId}/quitar`)
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return mapearVenta(r.venta)
    },

    async sumarItem(itemId) {
      if (!Number.isSafeInteger(itemId) || itemId <= 0) {
        throw new ErrorApi('datos_invalidos', 'Ese ítem no es válido.', 0)
      }
      const r = await api.pedir<RespuestaVentaJSON>('POST', `/api/caja/ticket/items/${itemId}/sumar`)
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return mapearVenta(r.venta)
    },

    async crearProductoRapido(p) {
      const codigo = p.codigo.trim()
      const nombre = p.nombre.trim()
      if (codigo === '') throw new ErrorApi('datos_invalidos', 'Ingresá un código válido.', 0)
      if (nombre === '') throw new ErrorApi('datos_invalidos', 'Ingresá el nombre del producto.', 0)
      exigirEnteroEnRango(p.precioVentaCentavos, 1, MAX_IMPORTE_CENTAVOS, 'Ingresá un precio mayor a $0.')
      if (!Number.isSafeInteger(p.categoriaId) || p.categoriaId <= 0) {
        throw new ErrorApi('datos_invalidos', 'Elegí una categoría válida.', 0)
      }
      const costo = p.costoCentavos ?? 0
      exigirEnteroEnRango(costo, 0, MAX_IMPORTE_CENTAVOS, 'Ingresá un costo válido.')
      const multiplicador = p.multiplicador ?? 1
      exigirEnteroEnRango(multiplicador, 1, MAX_MULTIPLICADOR, 'El multiplicador tiene que ser un entero entre 1 y 1000.')
      const marca = p.marca === undefined || p.marca === null ? null : p.marca.trim() || null

      const r = await api.pedir<RespuestaProductoRapidoJSON>('POST', '/api/caja/ticket/producto-rapido', {
        codigo,
        nombre,
        precio_venta_centavos: p.precioVentaCentavos,
        categoria_id: p.categoriaId,
        marca,
        costo_centavos: costo,
        multiplicador,
        ...(p.ivaPb ? { iva_pb: p.ivaPb } : {}),
        ...(p.grupoPrecioId !== undefined ? { grupo_precio_id: p.grupoPrecioId } : {}),
        ...(p.confirmarDiferencia ? { confirmar_diferencia: true } : {}),
      })
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return {
        venta: mapearVenta(r.venta),
        producto: mapearProductoRapido(r.producto),
      }
    },

    async listarCategoriasActivas() {
      const lista = await api.pedir<CategoriaJSON[]>('GET', '/api/categorias')
      // El nombre del rubro es solo un rótulo del alta rápida: si no se puede leer, no se muestra.
      const rubros = new Map<number, string>()
      try {
        const rs = await api.pedir<Array<{ id?: unknown; nombre?: unknown }>>('GET', '/api/rubros')
        if (Array.isArray(rs)) for (const r of rs) if (typeof r.id === 'number' && typeof r.nombre === 'string') rubros.set(r.id, r.nombre)
      } catch {
        // sin rubros
      }
      return lista
        .filter((c) => c.activo !== false)
        .map((c) => ({
          id: c.id,
          rubroId: c.rubro_id,
          nombre: c.nombre,
          margenObjetivoPb: c.margen_objetivo_pb,
          rubroNombre: rubros.get(c.rubro_id) ?? '',
        }))
    },

    async agregarPesable(p) {
      if (!Number.isSafeInteger(p.productoId) || p.productoId <= 0) {
        throw new ErrorApi('datos_invalidos', 'Ese producto no es válido.', 0)
      }
      const tieneGramos = p.gramosMilesimas !== undefined
      const tieneImporte = p.importeCentavos !== undefined
      if (tieneGramos === tieneImporte) {
        throw new ErrorApi('datos_invalidos', 'Indicá gramos o importe.', 0)
      }

      const cuerpo: { producto_id: number; gramos_milesimas?: number; importe_centavos?: number } = {
        producto_id: p.productoId,
      }
      if (tieneGramos) {
        exigirEnteroEnRango(
          p.gramosMilesimas!,
          1,
          MAX_GRAMOS_PESABLE,
          'Ingresá un peso entero entre 1 g y 1.000 kg.',
        )
        cuerpo.gramos_milesimas = p.gramosMilesimas
      } else {
        exigirEnteroEnRango(p.importeCentavos!, 1, MAX_IMPORTE_CENTAVOS, 'Ingresá un importe mayor a $0.')
        cuerpo.importe_centavos = p.importeCentavos
      }

      const r = await api.pedir<RespuestaVentaJSON>('POST', '/api/caja/ticket/pesables', cuerpo)
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return mapearVenta(r.venta)
    },

    async agregarProducto(p) {
      if (!Number.isSafeInteger(p.productoId) || p.productoId <= 0) {
        throw new ErrorApi('datos_invalidos', 'Ese producto no es válido.', 0)
      }
      const multiplicador = p.multiplicador ?? 1
      exigirEnteroEnRango(
        multiplicador,
        1,
        MAX_MULTIPLICADOR,
        'El multiplicador tiene que ser un entero entre 1 y 1000.',
      )
      const r = await api.pedir<RespuestaVentaJSON>('POST', '/api/caja/ticket/productos', {
        producto_id: p.productoId,
        multiplicador,
      })
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return mapearVenta(r.venta)
    },

    async asignarCliente(clienteId) {
      if (clienteId !== null && (!Number.isSafeInteger(clienteId) || clienteId <= 0)) {
        throw new ErrorApi('datos_invalidos', 'Ese cliente no es válido.', 0)
      }
      const r = await api.pedir<RespuestaVentaJSON>('POST', '/api/caja/ticket/cliente', {
        cliente_id: clienteId,
      })
      return r.venta === null ? null : mapearVenta(r.venta)
    },

    async alternarFactura(facturar) {
      const r = await api.pedir<{ venta: VentaJSON | null; cuits?: Array<{ cuit: string; razon_social: string }> }>(
        'PUT',
        '/api/caja/ticket/factura',
        { facturar },
      )
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return {
        venta: mapearVenta(r.venta),
        cuits: (r.cuits ?? []).map((c) => ({ cuit: c.cuit, razonSocial: c.razon_social })),
      }
    },

    async cobrar(p) {
      if (!Array.isArray(p.pagos) || p.pagos.length === 0) {
        throw new ErrorApi('datos_invalidos', 'Elegí al menos un medio de pago.', 0)
      }
      const vistos = new Set<MedioPago>()
      const pagosJSON: Array<{
        medio: MedioPago
        monto_centavos: number
        efectivo_recibido_centavos?: number
        cuenta_cobro_id?: number
        marca_tarjeta?: string
        ultimos4?: string
        cuotas?: number
        recargo_pb?: number
        lote?: string
        cupon?: string
      }> = []
      for (const tr of p.pagos) {
        if (
          tr.medio !== 'EFECTIVO' &&
          tr.medio !== 'TRANSFERENCIA' &&
          tr.medio !== 'QR' &&
          tr.medio !== 'TARJETA' &&
          tr.medio !== 'FIADO'
        ) {
          throw new ErrorApi('datos_invalidos', 'Ese medio de pago no está habilitado.', 0)
        }
        if (vistos.has(tr.medio)) {
          throw new ErrorApi('datos_invalidos', 'No podés repetir el mismo medio de pago.', 0)
        }
        vistos.add(tr.medio)
        exigirEnteroEnRango(tr.montoCentavos, 1, MAX_IMPORTE_CENTAVOS, 'Ingresá un monto mayor a $0.')
        if (tr.medio === 'EFECTIVO') {
          const rec = tr.efectivoRecibidoCentavos
          if (rec === undefined || rec === null) {
            throw new ErrorApi('datos_invalidos', 'Ingresá el efectivo recibido.', 0)
          }
          exigirEnteroEnRango(rec, 1, MAX_IMPORTE_CENTAVOS, 'Ingresá un efectivo recibido válido.')
          if (rec < tr.montoCentavos) {
            throw new ErrorApi('datos_invalidos', 'El efectivo recibido tiene que cubrir el monto a cobrar.', 0)
          }
          pagosJSON.push({
            medio: 'EFECTIVO',
            monto_centavos: tr.montoCentavos,
            efectivo_recibido_centavos: rec,
          })
        } else if (tr.medio === 'FIADO') {
          if (tr.efectivoRecibidoCentavos !== undefined && tr.efectivoRecibidoCentavos !== null) {
            throw new ErrorApi('datos_invalidos', 'El fiado no lleva efectivo recibido.', 0)
          }
          pagosJSON.push({
            medio: 'FIADO',
            monto_centavos: tr.montoCentavos,
          })
        } else if (tr.medio === 'TRANSFERENCIA' || tr.medio === 'QR') {
          if (tr.efectivoRecibidoCentavos !== undefined && tr.efectivoRecibidoCentavos !== null) {
            throw new ErrorApi('datos_invalidos', 'Este medio de pago no lleva efectivo recibido.', 0)
          }
          if (tr.cuentaCobroId === undefined || tr.cuentaCobroId === null) {
            throw new ErrorApi('datos_invalidos', 'Elegí una cuenta de cobro.', 0)
          }
          exigirEnteroEnRango(tr.cuentaCobroId, 1, Number.MAX_SAFE_INTEGER, 'Elegí una cuenta de cobro válida.')
          pagosJSON.push({
            medio: tr.medio,
            monto_centavos: tr.montoCentavos,
            cuenta_cobro_id: tr.cuentaCobroId,
          })
        } else {
          if (tr.efectivoRecibidoCentavos !== undefined && tr.efectivoRecibidoCentavos !== null) {
            throw new ErrorApi('datos_invalidos', 'La tarjeta no lleva efectivo recibido.', 0)
          }
          if (tr.cuentaCobroId === undefined || tr.cuentaCobroId === null) {
            throw new ErrorApi('datos_invalidos', 'Elegí una cuenta de cobro.', 0)
          }
          exigirEnteroEnRango(tr.cuentaCobroId, 1, Number.MAX_SAFE_INTEGER, 'Elegí una cuenta de cobro válida.')
          const marca = tr.marcaTarjeta?.trim() ?? ''
          if (marca === '') {
            throw new ErrorApi('datos_invalidos', 'Ingresá la marca de la tarjeta.', 0)
          }
          const cuotas = tr.cuotas ?? 0
          exigirEnteroEnRango(cuotas, 1, 999, 'Indicá la cantidad de cuotas (1 o más).')
          const recargoPb = tr.recargoPb ?? 0
          exigirEnteroEnRango(recargoPb, 0, 1_000_000, 'El recargo por cuotas no es válido.')
          const lote = tr.lote?.trim() ?? ''
          const cupon = tr.cupon?.trim() ?? ''
          // Los dos o ninguno: si hacen falta lo dice «Controlar lotes de tarjeta» (ADR 0132).
          if (lote === '' && cupon !== '') {
            throw new ErrorApi('datos_invalidos', 'Ingresá el número de lote.', 0)
          }
          if (cupon === '' && lote !== '') {
            throw new ErrorApi('datos_invalidos', 'Ingresá el número de cupón.', 0)
          }
          const itemPago: (typeof pagosJSON)[number] = {
            medio: 'TARJETA',
            monto_centavos: tr.montoCentavos,
            cuenta_cobro_id: tr.cuentaCobroId,
            marca_tarjeta: marca,
            cuotas,
            recargo_pb: recargoPb,
            ...(lote !== '' ? { lote, cupon } : {}),
          }
          const u4 = tr.ultimos4?.trim() ?? ''
          if (u4 !== '') {
            if (!/^[0-9]{4}$/.test(u4)) {
              throw new ErrorApi('datos_invalidos', 'Los últimos 4 dígitos de la tarjeta tienen que ser 4 números.', 0)
            }
            itemPago.ultimos4 = u4
          }
          pagosJSON.push(itemPago)
        }
      }
      const cuerpo: {
        venta_id?: number
        total_centavos?: number
        pagos: typeof pagosJSON
        imprimir?: boolean
        pin?: string
        cuit_factura?: string
        receptor?: ReceptorJSON
        rubros_confirmados?: number[]
        rubros_confirmados_c?: string[]
        transferencias_vistas?: string[]
      } = { pagos: pagosJSON }
      if (p.ventaId !== undefined) cuerpo.venta_id = p.ventaId
      if (p.totalCentavos !== undefined) cuerpo.total_centavos = p.totalCentavos
      if (p.receptor !== undefined) cuerpo.receptor = receptorAJSON(p.receptor)
      if (p.rubrosConfirmados !== undefined && p.rubrosConfirmados.length > 0) cuerpo.rubros_confirmados = p.rubrosConfirmados
      if (p.rubrosConfirmadosC !== undefined && p.rubrosConfirmadosC.length > 0) cuerpo.rubros_confirmados_c = p.rubrosConfirmadosC
      if (p.cuitFactura !== undefined && p.cuitFactura !== '') cuerpo.cuit_factura = p.cuitFactura
      if (p.transferenciasVistas !== undefined && p.transferenciasVistas.length > 0) cuerpo.transferencias_vistas = p.transferenciasVistas
      if (p.imprimir !== undefined) cuerpo.imprimir = p.imprimir
      if (p.pin !== undefined) cuerpo.pin = p.pin

      const r = await api.pedir<RespuestaCobrarJSON>('POST', '/api/caja/ticket/cobrar', cuerpo)
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      const venta = mapearVenta(r.venta)
      const salida: ResultadoCobroTicket = {
        venta,
        pagos: r.pagos.map((pg) => {
          const pago: PagoCobroTicket = {
            id: pg.id,
            ventaId: pg.venta_id ?? venta.id,
            turnoId: pg.turno_id ?? venta.turnoId,
            medio: pg.medio,
            montoCentavos: pg.monto_centavos,
            vueltoCentavos: pg.vuelto_centavos,
            estado: pg.estado,
            autorizadoPor: pg.autorizado_por,
            createdAt: pg.created_at,
          }
          if (pg.cuenta_cobro_id !== undefined) pago.cuentaCobroId = pg.cuenta_cobro_id
          if (pg.marca_tarjeta !== undefined) pago.marcaTarjeta = pg.marca_tarjeta
          if (pg.ultimos4 !== undefined) pago.ultimos4 = pg.ultimos4
          if (pg.cuotas !== undefined) pago.cuotas = pg.cuotas
          if (pg.lote !== undefined) pago.lote = pg.lote
          if (pg.cupon !== undefined) pago.cupon = pg.cupon
          return pago
        }),
        vueltoCentavos: r.vuelto_centavos,
        efectivoRecibidoCentavos: r.efectivo_recibido_centavos,
        imprimir: r.imprimir,
      }
      if (r.recargo_tarjeta_centavos !== undefined) salida.recargoTarjetaCentavos = r.recargo_tarjeta_centavos
      return salida
    },

    async cancelar(motivo) {
      const cuerpo: { motivo?: string } = {}
      if (motivo !== undefined) {
        const limpio = motivo.trim()
        if ([...limpio].length > 500) {
          throw new ErrorApi('datos_invalidos', 'El motivo no puede superar 500 caracteres.', 0)
        }
        if (limpio !== '') cuerpo.motivo = limpio
      }
      const r = await api.pedir<RespuestaCancelarJSON>('POST', '/api/caja/ticket/cancelar', cuerpo)
      if (r.cancelada === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return mapearVenta(r.cancelada)
    },

    async agregarAjuste(p) {
      if (p.tipo !== 'RECARGO' && p.tipo !== 'DESCUENTO') {
        throw new ErrorApi('datos_invalidos', 'El tipo de ajuste no es válido.', 0)
      }
      if (p.alcance !== 'TOTAL' && p.alcance !== 'ITEM') {
        throw new ErrorApi('datos_invalidos', 'El alcance tiene que ser total o ítem.', 0)
      }
      if (p.modo !== 'IMPORTE' && p.modo !== 'PORCENTAJE') {
        throw new ErrorApi('datos_invalidos', 'El modo de ajuste tiene que ser importe o porcentaje.', 0)
      }
      if (p.alcance === 'ITEM' && (p.itemId === undefined || p.itemId === null || !Number.isSafeInteger(p.itemId) || p.itemId <= 0)) {
        throw new ErrorApi('datos_invalidos', 'Elegí un ítem válido para ajustar.', 0)
      }
      const maxValor = p.modo === 'IMPORTE' ? MAX_IMPORTE_CENTAVOS : 1_000_000
      exigirEnteroEnRango(
        p.valor,
        1,
        maxValor,
        p.modo === 'IMPORTE' ? 'Ingresá un importe mayor a $0.' : 'Ingresá un porcentaje mayor a 0.',
      )
      const cuerpo: {
        tipo: TipoAjuste
        alcance: AlcanceAjuste
        item_id?: number
        modo: ModoAjuste
        valor: number
        descripcion?: string
        pin?: string
      } = {
        tipo: p.tipo,
        alcance: p.alcance,
        modo: p.modo,
        valor: p.valor,
      }
      if (p.alcance === 'ITEM' && p.itemId != null) cuerpo.item_id = p.itemId
      if (p.descripcion !== undefined && p.descripcion.trim() !== '') cuerpo.descripcion = p.descripcion.trim()
      if (p.pin !== undefined && p.pin.trim() !== '') cuerpo.pin = p.pin.trim()

      const r = await api.pedir<RespuestaVentaJSON>('POST', '/api/caja/ticket/ajustes', cuerpo)
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return mapearVenta(r.venta)
    },

    async agregarSenaEnvase(p) {
      if (p.tipo !== 'SENA' && p.tipo !== 'ENVASE') {
        throw new ErrorApi('datos_invalidos', 'El tipo tiene que ser seña o envase.', 0)
      }
      exigirEnteroEnRango(p.montoCentavos, 1, MAX_IMPORTE_CENTAVOS, 'Ingresá un monto mayor a $0.')
      const cantidad = p.cantidad ?? 1
      exigirEnteroEnRango(cantidad, 1, MAX_MULTIPLICADOR, 'La cantidad tiene que ser un entero entre 1 y 1000.')
      const cuerpo: {
        tipo: 'SENA' | 'ENVASE'
        monto_centavos: number
        cantidad: number
        descripcion?: string
      } = {
        tipo: p.tipo,
        monto_centavos: p.montoCentavos,
        cantidad,
      }
      if (p.descripcion !== undefined && p.descripcion.trim() !== '') cuerpo.descripcion = p.descripcion.trim()

      const r = await api.pedir<RespuestaVentaJSON>('POST', '/api/caja/ticket/senas-envases', cuerpo)
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return mapearVenta(r.venta)
    },
  }
}
