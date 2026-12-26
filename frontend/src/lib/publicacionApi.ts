// Cliente de la publicación de una oferta (RF-57, RF-73; T-PC5-02). Solo mapea snake_case → camelCase y valida la forma:
// los importes llegan en centavos enteros y no se tocan. Nunca reintenta. Contrato: backend/cmd/server/ofertas_publicacion_test.go.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export type TipoOferta = 'PRECIO' | 'CANTIDAD' | 'COMBO' | 'CRUZADA'
export type EstadoOferta = 'BORRADOR' | 'ACTIVA' | 'FINALIZADA'

export interface ItemPublicacion {
  productoId: number
  nombre: string
  tipoProducto: 'NORMAL' | 'PESABLE'
  cantidadMilesimas: number
  rol: 'ITEM' | 'DISPARADOR' | 'COMPLEMENTO'
  fotoUrl: string | null
}

export interface Publicacion {
  ofertaId: number
  titulo: string
  tipo: TipoOferta
  estado: EstadoOferta
  vigente: boolean
  precioCentavos: number | null
  cantidadMinima: number | null
  descuentoCentavos: number | null
  descuentoPb: number | null
  precioNormalCentavos: number
  precioOfertaCentavos: number
  /** Los 100 g de una oferta por kilo de fiambrería, con y sin oferta (propuesta 0130); ausentes en las demás. */
  precio100gCentavos?: number
  normal100gCentavos?: number
  vigenciaDesde: string
  vigenciaHasta: string
  vigenciaTexto: string
  publicadaEn: string | null
  items: ItemPublicacion[]
  textoPropuesto: string
}

type Objeto = Record<string, unknown>

function invalida(): never {
  throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}
function objeto(v: unknown): Objeto {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) invalida()
  return v as Objeto
}
function texto(v: unknown): string {
  if (typeof v !== 'string') invalida()
  return v
}
function textoONulo(v: unknown): string | null {
  return v === null || v === undefined ? null : texto(v)
}
function booleano(v: unknown): boolean {
  if (typeof v !== 'boolean') invalida()
  return v
}
function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) invalida()
  return v
}
function enteroONulo(v: unknown): number | null {
  return v === null || v === undefined ? null : entero(v)
}
function uno<T extends string>(v: unknown, validos: readonly T[]): T {
  const t = texto(v)
  if (!(validos as readonly string[]).includes(t)) invalida()
  return t as T
}

/** Solo rutas del mismo origen («/…», no «//…»): una foto ajena contaminaría el canvas; se trata como sin foto. */
function urlRelativaONula(u: string | null): string | null {
  return u !== null && u.startsWith('/') && !u.startsWith('//') ? u : null
}

function item(v: unknown): ItemPublicacion {
  const o = objeto(v)
  return {
    productoId: entero(o.producto_id),
    nombre: texto(o.nombre),
    tipoProducto: uno(o.tipo_producto, ['NORMAL', 'PESABLE'] as const),
    cantidadMilesimas: entero(o.cantidad_milesimas),
    rol: uno(o.rol, ['ITEM', 'DISPARADOR', 'COMPLEMENTO'] as const),
    fotoUrl: urlRelativaONula(textoONulo(o.foto_url)),
  }
}

export function mapearPublicacion(v: unknown): Publicacion {
  const o = objeto(v)
  if (!Array.isArray(o.items)) invalida()
  return {
    ofertaId: entero(o.oferta_id),
    titulo: texto(o.titulo),
    tipo: uno(o.tipo, ['PRECIO', 'CANTIDAD', 'COMBO', 'CRUZADA'] as const),
    estado: uno(o.estado, ['BORRADOR', 'ACTIVA', 'FINALIZADA'] as const),
    vigente: booleano(o.vigente),
    precioCentavos: enteroONulo(o.precio_centavos),
    cantidadMinima: enteroONulo(o.cantidad_minima),
    descuentoCentavos: enteroONulo(o.descuento_centavos),
    descuentoPb: enteroONulo(o.descuento_pb),
    precioNormalCentavos: entero(o.precio_normal_centavos),
    precioOfertaCentavos: entero(o.precio_oferta_centavos),
    ...(o.precio_100g_centavos === undefined ? {} : { precio100gCentavos: entero(o.precio_100g_centavos), normal100gCentavos: entero(o.normal_100g_centavos) }),
    vigenciaDesde: texto(o.vigencia_desde),
    vigenciaHasta: texto(o.vigencia_hasta),
    vigenciaTexto: texto(o.vigencia_texto),
    publicadaEn: textoONulo(o.publicada_en),
    items: o.items.map(item),
    textoPropuesto: texto(o.texto_propuesto),
  }
}

export function crearClientePublicacion(api: Api) {
  return {
    async obtener(id: number): Promise<Publicacion> {
      return mapearPublicacion(await api.pedir<unknown>('GET', `/api/ofertas/${id}/publicacion`))
    },
    async marcarPublicada(id: number): Promise<{ ofertaId: number; publicadaEn: string }> {
      const o = objeto(await api.pedir<unknown>('POST', `/api/ofertas/${id}/publicada`))
      return { ofertaId: entero(o.oferta_id), publicadaEn: texto(o.publicada_en) }
    },
  }
}

export type ClientePublicacion = ReturnType<typeof crearClientePublicacion>
