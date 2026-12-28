// Cliente HTTP de la búsqueda A/M/B y del consultor V (RF-01, RF-30, RN-20,
// RF-34, RF-63, RNF-03, RNF-09, RNF-12). Importes en centavos enteros, tal
// como los manda el backend. Sin reintentos: sin conexión se informa y listo.
// Plan T-PC1-13 ("API").
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION, type Api } from './api'
import { formatearPantalla, precioPack } from './dinero'
import type { TipoProductoPanel } from './panel'
import { mapearPrecioOferta, type PrecioOferta, type PrecioOfertaJSON } from './precioOferta'

export type TipoBusqueda = 'articulo' | 'nombre' | 'referencia'
export type OrigenConsulta = 'teclado' | 'lector'

export const MAX_TEXTO_BUSQUEDA = 100
export const TXT_CODIGO_NO_ENCONTRADO = 'No encontramos ese código.'
const TXT_CODIGO_INVALIDO = 'Ingresá un código válido.'
const TXT_TEXTO_INVALIDO = 'Escribí entre 1 y 100 caracteres.'

export interface FilaBusqueda extends PrecioOferta {
  productoId: number
  nombre: string
  marca: string | null
  tipo: TipoProductoPanel
  precioVentaCentavos: number | null
  precioKgCentavos: number | null
  codigoGenerico: string | null
  plu: number | null
  referencia: string | null
  codigo: string | null
  codigoExacto: boolean
  unidadesPorPack: number
  precioPackCentavos: number | null
  rubroNombre: string
  categoriaNombre: string
  /** RF-19, RN-05: ¿se controla el stock de este artículo? (Alt+S). Sin la clave = false. */
  controlaStockEfectivo: boolean
  /** Saldo en milésimas (negativo posible); null si no se controla. */
  stockMilesimas: number | null
}

export interface ResultadoBusqueda {
  resultados: FilaBusqueda[]
  hayMas: boolean
}

export interface ProductoConsultado extends PrecioOferta {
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
  codigo: string
  unidadesPorPack: number
  precioPackCentavos: number | null
}

export interface ClienteBusqueda {
  buscar(tipo: TipoBusqueda, texto: string): Promise<ResultadoBusqueda>
  consultarPrecio(codigo: string, origen: OrigenConsulta): Promise<ProductoConsultado>
  /** Consultor por nombre, marca o código (GET /api/caja/consultor?q=; sin turno). T-DIS-04. */
  consultarNombre(texto: string): Promise<ResultadoBusqueda>
}

interface FilaBusquedaJSON extends PrecioOfertaJSON {
  producto_id: number
  nombre: string
  marca: string | null
  tipo: TipoProductoPanel
  precio_venta_centavos: number | null
  precio_kg_centavos: number | null
  codigo_generico: string | null
  plu: number | null
  referencia: string | null
  codigo: string | null
  codigo_exacto: boolean
  unidades_por_pack: number
  precio_pack_centavos: number | null
  rubro_nombre: string
  categoria_nombre: string
  controla_stock_efectivo?: boolean
  stock_milesimas?: number | null
}

interface BusquedaJSON {
  resultados: FilaBusquedaJSON[]
  hay_mas: boolean
}

interface ConsultadoJSON extends PrecioOfertaJSON {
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
  codigo: string
  unidades_por_pack: number
  precio_pack_centavos: number | null
}

const PATRON_CODIGO = /^[0-9]{1,20}$/

/** RF-19: el stock viene solo con control efectivo; entero o nada (dato hostil = sin stock). */
function stockDe(f: { controla_stock_efectivo?: unknown; stock_milesimas?: unknown }): { controlaStockEfectivo: boolean; stockMilesimas: number | null } {
  const ok = f.controla_stock_efectivo === true && typeof f.stock_milesimas === 'number' && Number.isSafeInteger(f.stock_milesimas)
  return { controlaStockEfectivo: ok, stockMilesimas: ok ? (f.stock_milesimas as number) : null }
}

function mapearFila(f: FilaBusquedaJSON): FilaBusqueda {
  return {
    productoId: f.producto_id,
    nombre: f.nombre,
    marca: f.marca,
    tipo: f.tipo,
    precioVentaCentavos: f.precio_venta_centavos,
    precioKgCentavos: f.precio_kg_centavos,
    codigoGenerico: f.codigo_generico,
    plu: f.plu,
    referencia: f.referencia,
    codigo: f.codigo,
    codigoExacto: f.codigo_exacto,
    unidadesPorPack: f.unidades_por_pack,
    precioPackCentavos: f.precio_pack_centavos,
    rubroNombre: f.rubro_nombre,
    categoriaNombre: f.categoria_nombre,
    ...stockDe(f),
    ...mapearPrecioOferta(f),
  }
}

export function crearClienteBusqueda(api: Api): ClienteBusqueda {
  return {
    async buscar(tipo, texto) {
      const limpio = texto.trim()
      // Largo en caracteres (no en unidades UTF-16), como el backend.
      const largo = [...limpio].length
      if (largo === 0 || largo > MAX_TEXTO_BUSQUEDA) {
        throw new ErrorApi('datos_invalidos', TXT_TEXTO_INVALIDO, 0)
      }
      const q = new URLSearchParams({ tipo, texto: limpio })
      const r = await api.pedir<BusquedaJSON>('GET', `/api/caja/busqueda?${q.toString()}`)
      return { resultados: r.resultados.map(mapearFila), hayMas: r.hay_mas }
    },

    async consultarNombre(texto) {
      const limpio = texto.trim()
      const largo = [...limpio].length
      if (largo === 0 || largo > MAX_TEXTO_BUSQUEDA) {
        throw new ErrorApi('datos_invalidos', TXT_TEXTO_INVALIDO, 0)
      }
      const q = new URLSearchParams({ q: limpio })
      const r = await api.pedir<BusquedaJSON>('GET', `/api/caja/consultor?${q.toString()}`)
      return { resultados: r.resultados.map(mapearFila), hayMas: r.hay_mas }
    },

    async consultarPrecio(codigo, origen) {
      const limpio = codigo.trim()
      if (!PATRON_CODIGO.test(limpio)) {
        throw new ErrorApi('datos_invalidos', TXT_CODIGO_INVALIDO, 0)
      }
      const q = new URLSearchParams({ origen })
      const r = await api.pedir<{ producto: ConsultadoJSON }>('GET', `/api/caja/consultor/${limpio}?${q.toString()}`)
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
        codigo: p.codigo,
        unidadesPorPack: p.unidades_por_pack,
        precioPackCentavos: p.precio_pack_centavos,
        ...mapearPrecioOferta(p),
      }
    },
  }
}

/** Mensaje para la ficha del consultor (RF-30): sin ofrecer alta. */
export function mensajeConsultor(e: unknown): string {
  if (!(e instanceof ErrorApi)) return MENSAJE_GENERICO
  if (e.codigo === 'codigo_inexistente') return TXT_CODIGO_NO_ENCONTRADO
  if (e.codigo === 'sin_conexion') return MENSAJE_SIN_CONEXION
  return e.message
}

/**
 * Texto del pack para la ficha de V y la fila con código exacto (RF-34):
 * "Pack x 6: $5.000". Sin precio propio, N × unitario, igual que lo que cobra
 * el ticket. null si no es un pack de un NORMAL con precio.
 */
export function textoPack(p: {
  tipo: TipoProductoPanel
  unidadesPorPack: number
  precioVentaCentavos: number | null
  precioPackCentavos: number | null
}): string | null {
  if (p.tipo !== 'NORMAL' || p.unidadesPorPack <= 1 || p.precioVentaCentavos === null) return null
  const total = precioPack(p.unidadesPorPack, p.precioVentaCentavos, p.precioPackCentavos)
  return `Pack x ${p.unidadesPorPack}: ${formatearPantalla(total)}`
}

/** ¿El consultor busca por código (solo dígitos) o por nombre? T-DIS-04. */
export function esCodigoConsultor(texto: string): boolean {
  return PATRON_CODIGO.test(texto.trim())
}

/** Ficha del consultor desde una fila de la búsqueda por nombre (mismos datos, sin otra consulta). T-DIS-04. */
export function productoDeFila(f: FilaBusqueda): ProductoConsultado {
  return {
    productoId: f.productoId,
    nombre: f.nombre,
    tipo: f.tipo,
    codigoGenerico: f.codigoGenerico,
    plu: f.plu,
    precioVentaCentavos: f.precioVentaCentavos,
    precioKgCentavos: f.precioKgCentavos,
    rubroId: 0,
    rubroNombre: f.rubroNombre,
    categoriaNombre: f.categoriaNombre,
    codigo: f.codigo ?? '',
    unidadesPorPack: f.unidadesPorPack,
    precioPackCentavos: f.precioPackCentavos,
    precioOfertaCentavos: f.precioOfertaCentavos,
    ofertaId: f.ofertaId,
  }
}

/**
 * Adónde va lo tipeado al abrir el alta desde «No hay resultados» (U-084): solo números, 4 o más, es un
 * código; cualquier otra cosa, el nombre («7» de «7 Up» sigue siendo nombre).
 */
export function altaDesdeTexto(texto: string): { codigo: string; nombre: string } {
  const t = texto.trim()
  return /^\d{4,}$/.test(t) ? { codigo: t, nombre: '' } : { codigo: '', nombre: t }
}
