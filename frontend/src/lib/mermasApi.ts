// Cliente HTTP de Mermas y consumo interno (RF-51, CP-15, T-PC5-07). Solo el Dueño (la ruta la veda el backend
// al Cajero). Los importes vienen en centavos enteros y las cantidades en milésimas (unidades enteras en los
// productos por unidad; gramos en los pesables): acá no se recalcula nada, solo se exige que sean enteros.
import type { Api } from './api'

export type TipoMerma = 'MERMA' | 'CONSUMO_INTERNO'

export interface BajaMerma {
  id: number
  productoId: number
  producto: string
  /** Tipo actual del producto: define si la cantidad son gramos (milésimas de kg) o unidades. */
  pesable: boolean
  tipo: TipoMerma
  cantidadMilesimas: number
  /** Los importes van en null cuando el backend no los manda (Cajero, RN-24). */
  costoUnitarioCentavos: number | null
  costoCentavos: number | null
  /** false: el costo del momento era un estimado (RN-17). */
  costoReal: boolean
  motivo: string
  usuario: string
  /** Instante en UTC (lo convierte `fechaHoraCorta` de clientesVista). */
  fechaHora: string
}

export interface MermaProducto {
  productoId: number
  producto: string
  pesable: boolean
  tipo: TipoMerma
  cantidadMilesimas: number
  costoCentavos: number | null
}

export interface ResumenMermas {
  desde: string
  hasta: string
  /** Más nueva primero, como viene. */
  mermas: BajaMerma[]
  costoMermaCentavos: number | null
  costoConsumoCentavos: number | null
  costoTotalCentavos: number | null
  costoEstimado: boolean
  /** Por costo descendente, como viene. */
  porProducto: MermaProducto[]
}

export interface PedidoBaja {
  productoId: number
  tipo: TipoMerma
  cantidadMilesimas: number
  motivo: string
}

interface BajaJSON {
  id: number
  producto_id: number
  producto: string
  pesable?: boolean
  tipo: TipoMerma
  cantidad_milesimas: number
  costo_unitario_centavos: number
  costo_centavos: number
  costo_real: boolean
  motivo: string
  usuario: string
  fecha_hora: string
}

interface ProductoJSON {
  producto_id: number
  producto: string
  pesable?: boolean
  tipo: TipoMerma
  cantidad_milesimas: number
  costo_centavos: number
}

interface ResumenJSON {
  desde: string
  hasta: string
  mermas: BajaJSON[] | null
  costo_merma_centavos: number
  costo_consumo_centavos: number
  costo_total_centavos: number
  costo_estimado: boolean
  por_producto: ProductoJSON[] | null
}

interface ConsultadoJSON {
  producto_id: number
  nombre: string
  tipo: ProductoPorCodigo['tipo']
  codigo?: string | null
  gramos_etiqueta_milesimas?: number | null
}

function entero(v: unknown, campo: string): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) throw new Error(`mermas: «${campo}» no es un entero`)
  return v
}

/** Un importe que puede no venir; si viene, entero. */
function importe(v: unknown, campo: string): number | null {
  return v === undefined || v === null ? null : entero(v, campo)
}

function mapearBaja(b: BajaJSON): BajaMerma {
  return {
    id: entero(b.id, 'id'),
    productoId: entero(b.producto_id, 'producto_id'),
    producto: b.producto,
    pesable: b.pesable === true,
    tipo: b.tipo,
    cantidadMilesimas: entero(b.cantidad_milesimas, 'cantidad_milesimas'),
    costoUnitarioCentavos: importe(b.costo_unitario_centavos, 'costo_unitario_centavos'),
    costoCentavos: importe(b.costo_centavos, 'costo_centavos'),
    costoReal: b.costo_real,
    motivo: b.motivo,
    usuario: b.usuario,
    fechaHora: b.fecha_hora,
  }
}

function mapearProducto(p: ProductoJSON): MermaProducto {
  return {
    productoId: entero(p.producto_id, 'producto_id'),
    producto: p.producto,
    pesable: p.pesable === true,
    tipo: p.tipo,
    cantidadMilesimas: entero(p.cantidad_milesimas, 'cantidad_milesimas'),
    costoCentavos: importe(p.costo_centavos, 'costo_centavos'),
  }
}

/** Producto leído por código (lector o teclado) para elegirlo en «Dar de baja». */
export interface ProductoPorCodigo {
  productoId: number
  nombre: string
  tipo: 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'
  codigo: string | null
  /** Gramos que trae una etiqueta de balanza (milésimas de kg); null si el código no es de etiqueta. */
  gramosEtiquetaMilesimas: number | null
}

export interface ClienteMermas {
  /** GET /api/mermas?desde=&hasta= (siempre explícitos, AAAA-MM-DD en hora de Buenos Aires). */
  listar(periodo: { desde: string; hasta: string }): Promise<ResumenMermas>
  /** POST /api/mermas. Repetir la misma clave devuelve la baja ya anotada. Los errores del contrato llegan como ErrorApi. */
  darDeBaja(p: PedidoBaja, claveSolicitud: string): Promise<BajaMerma>
  /** GET /api/caja/consultor/{codigo}?origen=lector (sin turno): el producto y, si era una etiqueta, sus gramos. */
  consultarCodigo(codigo: string): Promise<ProductoPorCodigo>
  /** Stock antes y después y lo que se pierde al costo (contrato pendiente en el backend: 404 mientras no exista). */
  vistaPrevia?(productoId: number, cantidadMilesimas: number | null): Promise<VistaPreviaBaja>
}

export interface VistaPreviaBaja {
  stockMilesimas: number | null
  quedaMilesimas: number | null
  perdidaCentavos: number | null
}

export function crearClienteMermas(api: Api): ClienteMermas {
  return {
    async listar({ desde, hasta }) {
      const q = new URLSearchParams({ desde, hasta })
      const r = await api.pedir<ResumenJSON>('GET', `/api/mermas?${q.toString()}`)
      return {
        desde: r.desde,
        hasta: r.hasta,
        mermas: (r.mermas ?? []).map(mapearBaja),
        costoMermaCentavos: importe(r.costo_merma_centavos, 'costo_merma_centavos'),
        costoConsumoCentavos: importe(r.costo_consumo_centavos, 'costo_consumo_centavos'),
        costoTotalCentavos: importe(r.costo_total_centavos, 'costo_total_centavos'),
        costoEstimado: r.costo_estimado === true,
        porProducto: (r.por_producto ?? []).map(mapearProducto),
      }
    },

    async darDeBaja(p, claveSolicitud) {
      const r = await api.pedir<BajaJSON>('POST', '/api/mermas', {
        producto_id: p.productoId,
        tipo: p.tipo,
        cantidad_milesimas: p.cantidadMilesimas,
        motivo: p.motivo,
        clave_solicitud: claveSolicitud,
      })
      return mapearBaja(r)
    },

    async vistaPrevia(productoId, cantidadMilesimas) {
      const q = new URLSearchParams({ producto_id: String(productoId) })
      if (cantidadMilesimas !== null) q.set('cantidad_milesimas', String(cantidadMilesimas))
      const r = await api.pedir<{ stock_milesimas?: number | null; queda_milesimas?: number | null; perdida_centavos?: number | null }>('GET', `/api/mermas/vista-previa?${q.toString()}`)
      return { stockMilesimas: r.stock_milesimas ?? null, quedaMilesimas: r.queda_milesimas ?? null, perdidaCentavos: r.perdida_centavos ?? null }
    },
    async consultarCodigo(codigo) {
      const limpio = codigo.trim()
      const r = await api.pedir<{ producto: ConsultadoJSON }>('GET', `/api/caja/consultor/${encodeURIComponent(limpio)}?origen=lector`)
      const p = r.producto
      const g = p.gramos_etiqueta_milesimas
      return {
        productoId: entero(p.producto_id, 'producto_id'),
        nombre: p.nombre,
        tipo: p.tipo,
        codigo: p.codigo ?? null,
        gramosEtiquetaMilesimas: g === undefined || g === null ? null : entero(g, 'gramos_etiqueta_milesimas'),
      }
    },
  }
}
