// Cliente de los carteles de ofertas (RF-16, ADR 0068, T-PC6-18; pantalla T-PC5-03). Los tipos son
// exactos al JSON del backend (snake_case). La pantalla no calcula plata: dibuja lo que dice `Partes`.
// Imprimir manda el PNG crudo (`pedirCrudo`); el PDF vuelve como Blob.
import { mapearApagada, type Apagada } from './ofertasApi'
import { ErrorApi, MENSAJE_GENERICO, pedirCrudo, type Api } from './api'

export interface ProductoCartel {
  producto_id: number
  nombre: string
  cantidad_milesimas: number
  pesable: boolean
  presentacion: string | null
  codigo_barras: string | null
  /** Precio normal vigente en centavos (por kilo si es pesable, por unidad si no). Tanda 2. */
  precio_normal_centavos: number
  /** Importe de la cantidad al precio normal, en centavos (`dinero.ImporteLinea`). Tanda 2. */
  importe_centavos: number
}

export interface PrecioUnidad {
  unidad: 'KG' | 'L'
  por_unidad_centavos: number
  por_100_centavos: number
  llevando: number | null
  /** Solo en una oferta por kilo (propuesta 0130): qué va en grande, el kilo o (fiambrería) los 100 g. */
  destacar?: 'KG' | '100' | null
  antes_por_100_centavos?: number | null
  ahorro_por_100_centavos?: number | null
}

export interface VigenciaCartel {
  desde: string
  hasta: string
  dias: number
  /** Días elegidos (1 = lunes … 7 = domingo); vacía = todos. */
  dias_semana: number[]
  solo_hoy: boolean
  texto: string
}

export interface ModelosCartel {
  vertical: string[]
  horizontal: string[]
  tira: string[]
  a4: string[]
}

export type TipoOfertaCartel = 'PRECIO' | 'CANTIDAD' | 'ESCALERA' | 'COMBO' | 'CRUZADA' | 'CATEGORIA' | 'MONTO'

export interface EscalonCartel {
  cantidad_desde: number
  precio_centavos: number
}

export interface Partes {
  oferta_id: number
  version: string
  tipo: TipoOfertaCartel
  estado: string
  vigente_ahora: boolean
  titulo: string
  banda: string
  comercio: string
  productos: ProductoCartel[]
  /** Solo en una oferta por escalera, de menor a mayor cantidad (RF-14). */
  escalones?: EscalonCartel[]
  /** Solo por categoría (RF-14): el cartel nombra la categoría y el porcentaje, sin precios. */
  categoria?: { id: number; nombre: string } | null
  /** Solo por monto: desde qué importe vale; el cartel no lleva otro precio. */
  monto_minimo_centavos?: number | null
  precio_centavos: number | null
  antes_centavos: number | null
  ahorro_centavos: number | null
  porcentaje: number | null
  cada_una_centavos: number | null
  condicion: string | null
  descuento_centavos: number | null
  descuento_pb: number | null
  precio_unidad: PrecioUnidad | null
  vigencia: VigenciaCartel
  modelos: ModelosCartel
  /** El modelo que se usa siempre (uno fijo o `subido:<id>`); null o ausente = el último usado (ADR 0082). */
  modelo_predeterminado?: string | null
}

export interface LoteCarteles {
  carteles: Partes[]
  total: number
  truncada: boolean
  salteadas: number
  /** Solo con `?vigentes=1`: la versión de la lista. */
  version?: string
}

export type EstadoCartel = 'PENDIENTE' | 'IMPRESA' | 'DESCARTADA'

/** Un cartel de la cola: nunca lleva la imagen. */
export interface Cartel {
  id: number
  oferta_id: number | null
  /** Modelo de cartel subido por el Dueño (T-DIS-14); null con los modelos fijos. */
  modelo_cartel_id?: number | null
  version: string
  descripcion: string
  copias: number
  alto_px: number
  estado: EstadoCartel
  puede_haber_salido: boolean
  impresa_en: string | null
  created_at: string
  mensaje?: string
}

/** Un cartel para sacar: de una oferta terminada (RF-16, ADR 0119) o de una apagada bajo el costo (RN-25). */
export interface AvisoCartel {
  oferta_id: number
  titulo: string
  tipo?: 'TERMINADA' | 'APAGADA' | 'SIN_PRODUCTOS'
  apagada?: Apagada | null
  /** null en una apagada sin cartel impreso. */
  impreso_en: string | null
  termino_en: string
  /** Último día de la oferta en Buenos Aires, AAAA-MM-DD. */
  termino_dia: string
}

export interface OpcionesImprimir {
  copias: number
  /** Ausente = la «Lista de ofertas» (la version es la de `vigentes()`). */
  ofertaId?: number
  version: string
  /** Modelo de cartel subido por el Dueño (T-DIS-14, ADR 0078): solo con una oferta. */
  modeloId?: number
}

export interface ImagenPdf {
  png: Blob
  ofertaId: number | null
  version: string
}

export interface ClienteCarteles {
  partes(ofertaId: number): Promise<Partes>
  lote(ids: number[]): Promise<LoteCarteles>
  vigentes(): Promise<LoteCarteles>
  imprimir(png: Blob, opciones: OpcionesImprimir): Promise<Cartel>
  pdf(porHoja: 1 | 2 | 4, imagenes: ImagenPdf[]): Promise<Blob>
  /** La cola de carteles por estado (solo el Dueño; el Cajero recibe 403). */
  cola(estado?: EstadoCartel): Promise<Cartel[]>
  /** Reintenta un cartel pendiente: recalcula la versión; 409 `cartel_desactualizado` o `oferta_no_imprimible` solo se descartan. */
  reintentar(id: number): Promise<Cartel>
  descartar(id: number): Promise<void>
  /** Avisos «Sacá el cartel de…» (solo el Dueño). */
  colgados(): Promise<AvisoCartel[]>
  /** «Ya lo saqué»: devuelve los avisos que quedan. Repetirlo no cambia nada. */
  sacados(ofertaIds: number[]): Promise<AvisoCartel[]>
}

export const MENSAJE_CARTEL_DESACTUALIZADO = 'La oferta cambió. Revisá el cartel.'

/** Mensaje del pie del modal: el del backend tal cual, salvo `cartel_desactualizado` (por código). */
export function textoErrorCartel(e: unknown): string {
  if (e instanceof ErrorApi) return e.codigo === 'cartel_desactualizado' ? MENSAJE_CARTEL_DESACTUALIZADO : e.message
  return MENSAJE_GENERICO
}

/** PNG (o cualquier Blob) en base64 estándar, sin saltos. */
export async function aBase64(b: Blob): Promise<string> {
  const bytes = new Uint8Array(await b.arrayBuffer())
  let s = ''
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  return btoa(s)
}

function mapearAvisos(r: { avisos: (Omit<AvisoCartel, 'apagada'> & { apagada?: unknown })[] }): AvisoCartel[] {
  return r.avisos.map(({ apagada, ...a }) => ({ ...a, ...(apagada === undefined ? {} : { apagada: apagada === null ? null : mapearApagada(apagada) }) }))
}

export function crearClienteCarteles(api: Api, fetchFn: typeof fetch): ClienteCarteles {
  return {
    partes: (id) => api.pedir<Partes>('GET', `/api/ofertas/${id}/cartel`),
    lote: (ids) => api.pedir<LoteCarteles>('GET', `/api/ofertas/carteles?ids=${ids.join(',')}`),
    vigentes: () => api.pedir<LoteCarteles>('GET', '/api/ofertas/carteles?vigentes=1'),
    async imprimir(png, o) {
      const q = new URLSearchParams({ copias: String(o.copias) })
      if (o.ofertaId !== undefined) q.set('oferta_id', String(o.ofertaId))
      q.set('version', o.version)
      if (o.modeloId !== undefined) q.set('modelo_id', String(o.modeloId))
      const b = await pedirCrudo(fetchFn, 'POST', `/api/carteles/imprimir?${q.toString()}`, png, 'image/png')
      return JSON.parse(await b.text()) as Cartel
    },
    cola: (estado = 'PENDIENTE') => api.pedir<Cartel[]>('GET', `/api/carteles?estado=${estado}`),
    reintentar: (id) => api.pedir<Cartel>('POST', `/api/carteles/${id}/imprimir`),
    async descartar(id) {
      await api.pedir<unknown>('POST', `/api/carteles/${id}/descartar`)
    },
    colgados: async () => mapearAvisos(await api.pedir('GET', '/api/ofertas/carteles/colgados')),
    sacados: async (ids) => mapearAvisos(await api.pedir('POST', '/api/ofertas/carteles/sacados', { oferta_ids: ids })),
    async pdf(porHoja, imagenes) {
      const cuerpo = {
        por_hoja: porHoja,
        imagenes: await Promise.all(
          imagenes.map(async (i) => ({ png: await aBase64(i.png), oferta_id: i.ofertaId, version: i.version })),
        ),
      }
      const b = await pedirCrudo(fetchFn, 'POST', '/api/carteles/pdf', JSON.stringify(cuerpo), 'application/json')
      return b.slice(0, b.size, 'application/pdf')
    },
  }
}
