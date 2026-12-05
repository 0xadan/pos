// Cliente HTTP del ticket de caja y categorías activas (RF-01, RF-05, RF-20,
// RF-68, RN-20, RN-21, CP-01, CP-02, RNF-12). Sin reintentos automáticos en POST.
// Plan T-PC1-10.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import type { EstadoDeuda } from './clientesApi'
import { MAX_GRAMOS_PESABLE, MAX_IMPORTE_CENTAVOS, MAX_MULTIPLICADOR } from './dinero'

export type TipoItem = 'PRODUCTO' | 'GENERICO' | 'PESABLE' | 'AJUSTE' | 'SENA' | 'ENVASE'
export type OrigenCodigo = 'lector' | 'teclado'

export interface ItemTicket {
  id: number
  productoId: number | null
  tipo: TipoItem
  descripcion: string
  cantidadMilesimas: number
  unidadesPorPack: number
  precioUnitarioCentavos: number
  importeCentavos: number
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

export interface ClienteTicket {
  obtener(): Promise<VentaTicket | null>
  escanear(p: PedidoEscanear): Promise<VentaTicket>
  suprimirItem(itemId: number): Promise<VentaTicket>
  crearProductoRapido(p: PedidoProductoRapido): Promise<{ venta: VentaTicket; producto: ProductoRapidoCreado }>
  listarCategoriasActivas(): Promise<CategoriaActiva[]>
  agregarPesable(p: PedidoAgregarPesable): Promise<VentaTicket>
  agregarProducto(p: PedidoAgregarProducto): Promise<VentaTicket>
  asignarCliente?(clienteId: number | null): Promise<VentaTicket | null>
}

export interface ClienteTicketCompleto extends ClienteTicket {
  asignarCliente(clienteId: number | null): Promise<VentaTicket | null>
}

interface ItemVentaJSON {
  id: number
  producto_id: number | null
  tipo: TipoItem
  descripcion: string
  cantidad_milesimas: number
  unidades_por_pack: number
  precio_unitario_centavos: number
  importe_centavos: number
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
}

interface RespuestaVentaJSON {
  venta: VentaJSON | null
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

function mapearItem(it: ItemVentaJSON): ItemTicket {
  return {
    id: it.id,
    productoId: it.producto_id,
    tipo: it.tipo,
    descripcion: it.descripcion,
    cantidadMilesimas: it.cantidad_milesimas,
    unidadesPorPack: it.unidades_por_pack,
    precioUnitarioCentavos: it.precio_unitario_centavos,
    importeCentavos: it.importe_centavos,
  }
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
      return r.venta === null ? null : mapearVenta(r.venta)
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
      })
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return {
        venta: mapearVenta(r.venta),
        producto: mapearProductoRapido(r.producto),
      }
    },

    async listarCategoriasActivas() {
      const lista = await api.pedir<CategoriaJSON[]>('GET', '/api/categorias')
      return lista
        .filter((c) => c.activo !== false)
        .map((c) => ({
          id: c.id,
          rubroId: c.rubro_id,
          nombre: c.nombre,
          margenObjetivoPb: c.margen_objetivo_pb,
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
  }
}
