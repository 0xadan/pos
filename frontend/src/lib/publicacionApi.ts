// Cliente de la publicación de una oferta (RF-57, RF-73; T-PC5-02). Solo mapea snake_case → camelCase y valida la forma:
// los importes llegan en centavos enteros y no se tocan. Nunca reintenta. Contrato: backend/cmd/server/ofertas_publicacion_test.go.
import { type Api } from './api'
import { fallarRespuesta as invalida, validadores } from './respuesta'

const { objeto, texto, textoONulo, booleano, entero, enteroONulo } = validadores({ ausenteEsNulo: true })

export type TipoOferta = 'PRECIO' | 'CANTIDAD' | 'ESCALERA' | 'COMBO' | 'CRUZADA' | 'CATEGORIA' | 'MONTO'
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
  /** Solo en una oferta por categoría; en las demás no viene. */
  categoria?: { id: number; nombre: string }
  /** Solo en una oferta por monto: desde qué importe vale. */
  montoMinimoCentavos?: number
  precioNormalCentavos: number
  precioOfertaCentavos: number
  /** Solo en una oferta por escalera; en las demás no viene. */
  escalones?: { cantidadDesde: number; precioCentavos: number }[]
  /** Venta cruzada: qué hay que llevar, cuánto menos y en qué producto. Los totales no se publican. */
  cruzada?: { lleva: string; menos: string; en: string }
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

function escalones(v: unknown): Pick<Publicacion, 'escalones'> {
  if (v === undefined || v === null) return {}
  if (!Array.isArray(v)) invalida()
  if (v.length === 0) return {}
  return {
    escalones: v.map((x) => {
      const o = objeto(x)
      return { cantidadDesde: entero(o.cantidad_desde), precioCentavos: entero(o.precio_centavos) }
    }),
  }
}

function categoria(v: unknown): Pick<Publicacion, 'categoria'> {
  if (v === undefined || v === null) return {}
  const o = objeto(v)
  return { categoria: { id: entero(o.id), nombre: texto(o.nombre) } }
}

function cruzada(v: unknown): { lleva: string; menos: string; en: string } {
  const o = objeto(v)
  return { lleva: texto(o.lleva), menos: texto(o.menos), en: texto(o.en) }
}

export function mapearPublicacion(v: unknown): Publicacion {
  const o = objeto(v)
  if (!Array.isArray(o.items)) invalida()
  return {
    ofertaId: entero(o.oferta_id),
    titulo: texto(o.titulo),
    tipo: uno(o.tipo, ['PRECIO', 'CANTIDAD', 'ESCALERA', 'COMBO', 'CRUZADA', 'CATEGORIA', 'MONTO'] as const),
    ...(o.tipo === 'MONTO' ? { montoMinimoCentavos: entero(o.monto_minimo_centavos) } : {}),
    ...escalones(o.escalones),
    ...categoria(o.categoria),
    estado: uno(o.estado, ['BORRADOR', 'ACTIVA', 'FINALIZADA'] as const),
    vigente: booleano(o.vigente),
    precioCentavos: enteroONulo(o.precio_centavos),
    cantidadMinima: enteroONulo(o.cantidad_minima),
    descuentoCentavos: enteroONulo(o.descuento_centavos),
    descuentoPb: enteroONulo(o.descuento_pb),
    precioNormalCentavos: entero(o.precio_normal_centavos),
    precioOfertaCentavos: entero(o.precio_oferta_centavos),
    ...(o.precio_100g_centavos === undefined ? {} : { precio100gCentavos: entero(o.precio_100g_centavos), normal100gCentavos: entero(o.normal_100g_centavos) }),
    ...(o.cruzada === undefined ? {} : { cruzada: cruzada(o.cruzada) }),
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
