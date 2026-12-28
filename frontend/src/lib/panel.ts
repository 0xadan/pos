// Cliente HTTP del panel lateral y consulta de códigos 01–09 / PLU 100–399
// (RF-28, RF-29, RF-59, RF-63, RN-20, RNF-12, HU-02). Plan T-PC1-12.
import { ErrorApi, type Api } from './api'
import { fotoUrlPropia } from './fotoUrl'
import { mapearPrecioOferta, type PrecioOferta, type PrecioOfertaJSON } from './precioOferta'

export type TipoProductoPanel = 'NORMAL' | 'PRECIO_LIBRE' | 'PESABLE'

export interface ProductoPanel extends PrecioOferta {
  posicion: number | null
  productoId: number
  nombre: string
  tipo: TipoProductoPanel
  codigoGenerico: string | null
  plu: number | null
  precioVentaCentavos: number | null
  precioKgCentavos: number | null
  categoriaId: number
  categoriaNombre: string
  rubroId: number
  rubroNombre: string
  activo: boolean
  /** Ruta propia de la foto (RF-56) o null si no tiene. */
  fotoUrl: string | null
}

export interface CategoriaPanel {
  categoriaId: number
  categoriaNombre: string
  rubroId: number
  rubroNombre: string
  atajo: string | null
  productos: ProductoPanel[]
}

export interface PanelLateral {
  /** null sin turno: los rápidos se ven apagados. */
  turnoId: number | null
  masUsados: ProductoPanel[]
  categorias: CategoriaPanel[]
}

export interface ProductoCodigoCaja extends PrecioOferta {
  productoId: number
  nombre: string
  tipo: TipoProductoPanel
  codigoGenerico: string | null
  plu: number | null
  precioVentaCentavos: number | null
  precioKgCentavos: number | null
  rubroId: number
  rubroNombre: string
  categoriaNombre: string
}

export interface ClientePanel {
  obtener(): Promise<PanelLateral>
  consultarCodigo(codigo: string): Promise<ProductoCodigoCaja>
}

interface ProductoPanelJSON extends PrecioOfertaJSON {
  posicion?: number | null
  producto_id: number
  nombre: string
  tipo: TipoProductoPanel
  codigo_generico: string | null
  plu: number | null
  precio_venta_centavos: number | null
  precio_kg_centavos: number | null
  categoria_id: number
  categoria_nombre: string
  rubro_id: number
  rubro_nombre: string
  activo: boolean
  foto_url?: unknown
}

interface CategoriaPanelJSON {
  categoria_id: number
  categoria_nombre: string
  rubro_id: number
  rubro_nombre: string
  atajo: string | null
  productos: ProductoPanelJSON[]
}

interface PanelJSON {
  turno_id: number | null
  mas_usados: ProductoPanelJSON[]
  categorias: CategoriaPanelJSON[]
}

interface CodigoCajaJSON extends PrecioOfertaJSON {
  producto_id: number
  nombre: string
  tipo: TipoProductoPanel
  codigo_generico: string | null
  plu: number | null
  precio_venta_centavos: number | null
  precio_kg_centavos: number | null
  rubro_id: number
  rubro_nombre: string
  categoria_nombre: string
}

interface RespuestaCodigoCajaJSON {
  producto: CodigoCajaJSON
}

const PATRON_CODIGO = /^[0-9]{1,20}$/

function mapearProductoPanel(p: ProductoPanelJSON): ProductoPanel {
  return {
    posicion: typeof p.posicion === 'number' && p.posicion > 0 ? p.posicion : null,
    productoId: p.producto_id,
    nombre: p.nombre,
    tipo: p.tipo,
    codigoGenerico: p.codigo_generico,
    plu: p.plu,
    precioVentaCentavos: p.precio_venta_centavos,
    precioKgCentavos: p.precio_kg_centavos,
    categoriaId: p.categoria_id,
    categoriaNombre: p.categoria_nombre,
    rubroId: p.rubro_id,
    rubroNombre: p.rubro_nombre,
    activo: p.activo,
    fotoUrl: fotoUrlPropia(p.foto_url),
    ...mapearPrecioOferta(p),
  }
}

export function crearClientePanel(api: Api): ClientePanel {
  return {
    async obtener() {
      const r = await api.pedir<PanelJSON>('GET', '/api/caja/panel')
      return {
        turnoId: r.turno_id,
        masUsados: r.mas_usados.map(mapearProductoPanel),
        categorias: r.categorias.map((c) => ({
          categoriaId: c.categoria_id,
          categoriaNombre: c.categoria_nombre,
          rubroId: c.rubro_id,
          rubroNombre: c.rubro_nombre,
          atajo: c.atajo,
          productos: c.productos.map(mapearProductoPanel),
        })),
      }
    },

    async consultarCodigo(codigo) {
      const limpio = codigo.trim()
      if (!PATRON_CODIGO.test(limpio)) {
        throw new ErrorApi('datos_invalidos', 'Ingresá un código válido.', 0)
      }
      const r = await api.pedir<RespuestaCodigoCajaJSON>('GET', `/api/caja/ticket/codigo/${limpio}`)
      const p = r.producto
      return {
        productoId: p.producto_id,
        nombre: p.nombre,
        tipo: p.tipo,
        codigoGenerico: p.codigo_generico,
        plu: p.plu,
        precioVentaCentavos: p.precio_venta_centavos,
        precioKgCentavos: p.precio_kg_centavos,
        rubroId: p.rubro_id,
        rubroNombre: p.rubro_nombre,
        categoriaNombre: p.categoria_nombre,
        ...mapearPrecioOferta(p),
      }
    },
  }
}
