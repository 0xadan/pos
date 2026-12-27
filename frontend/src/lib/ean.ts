// Consulta del EAN para el alta de producto y relleno sin pisar lo que el
// usuario ya escribió (RF-12, CP-13). El backend consulta las fuentes de
// códigos (la familia Open Food Facts y Precios Claros, o su caché; ADR 0080);
// acá solo se decide qué campos se completan, de qué fuente vino cada uno, si
// hay una foto sugerida y adónde va el foco. Plan T-PC1-20, tanda C; T-DIS-22.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export type EstadoEAN = 'encontrado' | 'no_encontrado' | 'sin_conexion' | 'no_consultable' | 'existe_producto'

export interface ResultadoEAN {
  estado: EstadoEAN
  nombre: string
  marca: string
  cantidad: string
  fuente: string
  /** De qué fuente vino cada dato ('' = sin dato). */
  fuentes: FuentesEAN
  /** Foto que ofrece una fuente; null si no hay. Nada se descarga solo. */
  fotoSugerida: FotoSugerida | null
  desdeCache: boolean
  productoId: number | null
}

export interface FuentesEAN {
  nombre: string
  marca: string
  cantidad: string
}

/** De dónde salió una foto (fuente, licencia y enlace a la ficha). */
export interface AtribucionFoto {
  fuente: string
  licencia: string
  /** Enlace https a la ficha pública; '' si no hay. */
  enlace: string
}

/** Foto sugerida: `url` es una ruta de este sistema (la imagen la baja el backend, nunca el navegador a un tercero). */
export interface FotoSugerida extends AtribucionFoto {
  url: string
  /** Código de barras al que pertenece: con él se pide «Usar esta foto». */
  codigo: string
}

export const FUENTE_OFF = 'openfoodfacts'
export const FUENTE_PRECIOS_CLAROS = 'preciosclaros'

const NOMBRES_FUENTE: Record<string, string> = {
  [FUENTE_OFF]: 'Open Food Facts',
  [FUENTE_PRECIOS_CLAROS]: 'Precios Claros',
  carrefour: 'Carrefour',
  jumbo: 'Jumbo',
  falso: 'Datos de prueba',
}

/** Nombre para mostrar de una fuente de códigos. */
export function nombreFuente(fuente: string): string {
  return NOMBRES_FUENTE[fuente] ?? fuente
}

/** «Open Food Facts · CC BY-SA 3.0» (sin la licencia si no hay). */
export function textoAtribucion(a: AtribucionFoto): string {
  return a.licencia === '' ? nombreFuente(a.fuente) : `${nombreFuente(a.fuente)} · ${a.licencia}`
}
export const AVISO_EAN_SIN_CONEXION = 'No pudimos buscar los datos del código. Cargalos a mano.'
export const AVISO_EAN_EXISTE = 'Ese código ya existe.'
/** Corte propio de la consulta: después, sin_conexion y se carga a mano (04-revision #1). */
export const TIEMPO_MAX_EAN_MS = 4000

/** Una respuesta tardía solo pasa el foco a Costo si el cajero sigue en Nombre o Marca. */
export function puedeMoverFocoACosto(activo: Element | null, nombre?: Element, marca?: Element): boolean {
  return activo === null || activo.tagName === 'BODY' || activo === nombre || activo === marca
}

export interface CamposAltaEAN {
  nombre: string
  marca: string
}

export interface RellenoEAN {
  campos: CamposAltaEAN
  rellenados: Array<'nombre' | 'marca'>
  /** Fuente de cada campo que se completó recién (solo los rellenados), con el valor que se puso. */
  origen: OrigenEAN
  aviso: string | null
  foco: 'nombre' | 'costo'
  productoExistenteId: number | null
}

/** Qué fuente completó cada campo y con qué valor: si el usuario lo cambia, el indicador se va. */
export type OrigenEAN = Partial<Record<'nombre' | 'marca' | 'contenido', { valor: string; fuente: string }>>

export interface IndicadorFuente {
  campo: 'nombre' | 'marca' | 'contenido'
  etiqueta: string
  fuente: string
}

const ETIQUETAS_CAMPO = { nombre: 'Nombre', marca: 'Marca', contenido: 'Contenido neto' } as const

/** Indicadores «Nombre · Precios Claros» de los campos que siguen como los dejó el autocompletado. */
export function indicadoresFuente(origen: OrigenEAN, campos: CamposAltaEAN & { contenido?: string }): IndicadorFuente[] {
  const salida: IndicadorFuente[] = []
  for (const campo of ['nombre', 'marca', 'contenido'] as const) {
    const o = origen[campo]
    if (o !== undefined && o.fuente !== '' && campos[campo] === o.valor) {
      salida.push({ campo, etiqueta: ETIQUETAS_CAMPO[campo], fuente: nombreFuente(o.fuente) })
    }
  }
  return salida
}

export interface ClienteEAN {
  consultar(codigo: string): Promise<ResultadoEAN>
}

const ESTADOS: readonly EstadoEAN[] = ['encontrado', 'no_encontrado', 'sin_conexion', 'no_consultable', 'existe_producto']

function vacio(s: string): boolean {
  return s.trim() === ''
}

/**
 * La presentación de la fuente («300 g», «2,25 L») como «Contenido neto» (RF-16): gramos o mililitros enteros, sin float.
 * null si no se entiende con seguridad («6 x 200 ml», «12 u»).
 */
export function contenidoDeCantidad(cantidad: string): { contenido: string; unidadContenido: 'G' | 'ML' } | null {
  const m = /^\s*(\d{1,3}(?:\.\d{3})+|\d+)(?:[.,](\d{1,3}))?\s*(g|gr|grs|kg|ml|cc|cm3|l|lt|lts)\.?\s*$/i.exec(cantidad)
  if (m === null) return null
  const [, entero, decimales = '', unidad] = m
  const u = unidad.toLowerCase()
  const grande = u === 'kg' || u === 'l' || u === 'lt' || u === 'lts'
  let n: number
  if (grande) {
    // En kilos y litros el punto es decimal: «1.500 kg» es un kilo y medio.
    // «1.500,5 kg» mezcla miles y decimales: no se adivina.
    if (decimales !== '' && entero.includes('.')) return null
    const partes = decimales === '' ? entero.split('.') : [entero, decimales]
    if (partes.length > 2) return null
    n = Number(partes[0]) * 1000 + Number((partes[1] ?? '').padEnd(3, '0'))
  } else {
    // En gramos y mililitros no hay decimales («300.0 gr» vale); «1,000 ml» puede ser un litro con coma de miles: no se adivina.
    if (/[1-9]/.test(decimales) || decimales.length >= 3) return null
    n = Number(entero.replaceAll('.', ''))
  }
  if (n <= 0 || n > 999_999) return null
  return { contenido: String(n).replace(/\B(?=(\d{3})+(?!\d))/g, '.'), unidadContenido: u === 'g' || u === 'gr' || u === 'grs' || u === 'kg' ? 'G' : 'ML' }
}

export function rellenarDesdeEAN(campos: CamposAltaEAN, r: ResultadoEAN): RellenoEAN {
  const salida: CamposAltaEAN = { nombre: campos.nombre, marca: campos.marca }
  const rellenados: Array<'nombre' | 'marca'> = []
  const origen: OrigenEAN = {}
  if (r.estado === 'encontrado') {
    if (vacio(salida.nombre) && !vacio(r.nombre)) {
      salida.nombre = r.nombre
      rellenados.push('nombre')
      origen.nombre = { valor: r.nombre, fuente: r.fuentes.nombre || r.fuente }
    }
    if (vacio(salida.marca) && !vacio(r.marca)) {
      salida.marca = r.marca
      rellenados.push('marca')
      origen.marca = { valor: r.marca, fuente: r.fuentes.marca || r.fuente }
    }
  }
  return {
    campos: salida,
    rellenados,
    origen,
    aviso: r.estado === 'sin_conexion' ? AVISO_EAN_SIN_CONEXION : null,
    foco: vacio(salida.nombre) ? 'nombre' : 'costo',
    productoExistenteId: r.estado === 'existe_producto' ? r.productoId : null,
  }
}

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function texto(v: unknown): string {
  if (typeof v !== 'string') throw invalido()
  return v
}

/** Solo la ruta propia de la miniatura: `/api/catalogo/ean/<código>/foto-sugerida`. */
const RUTA_FOTO_SUGERIDA = /^\/api\/catalogo\/ean\/([0-9]{8,14})\/foto-sugerida$/

function textoOpcional(v: unknown): string {
  return typeof v === 'string' ? v : ''
}

function mapearFuentes(v: unknown, fuente: string, o: Record<string, unknown>): FuentesEAN {
  if (typeof v !== 'object' || v === null) {
    // Respuesta sin el detalle: todo lo que vino es de la única fuente.
    const de = (campo: unknown) => (typeof campo === 'string' && campo.trim() !== '' ? fuente : '')
    return { nombre: de(o.nombre), marca: de(o.marca), cantidad: de(o.cantidad) }
  }
  const f = v as Record<string, unknown>
  return { nombre: textoOpcional(f.nombre), marca: textoOpcional(f.marca), cantidad: textoOpcional(f.cantidad) }
}

/** Una foto sugerida con otra forma (o con una dirección de afuera) se descarta: el alta sigue sin sugerencia. */
function mapearFotoSugerida(v: unknown): FotoSugerida | null {
  if (typeof v !== 'object' || v === null) return null
  const f = v as Record<string, unknown>
  const ruta = typeof f.url === 'string' ? RUTA_FOTO_SUGERIDA.exec(f.url) : null
  if (ruta === null || typeof f.fuente !== 'string' || f.fuente === '') return null
  const enlace = textoOpcional(f.enlace)
  return {
    url: ruta[0],
    codigo: ruta[1],
    fuente: f.fuente,
    licencia: textoOpcional(f.licencia),
    enlace: enlaceSeguro(enlace),
  }
}

/** Atribución de una foto guardada (`foto_atribucion` del producto, `atribucion` de «Usar esta foto»); null si no hay. */
export function mapearAtribucion(v: unknown): AtribucionFoto | null {
  if (typeof v !== 'object' || v === null) return null
  const a = v as Record<string, unknown>
  if (typeof a.fuente !== 'string' || a.fuente === '') return null
  return { fuente: a.fuente, licencia: textoOpcional(a.licencia), enlace: enlaceSeguro(a.enlace) }
}

/** Un enlace se muestra solo si es https; cualquier otra cosa queda en ''. */
export function enlaceSeguro(v: unknown): string {
  if (typeof v !== 'string' || !v.startsWith('https://')) return ''
  try {
    return new URL(v).protocol === 'https:' ? v : ''
  } catch {
    return ''
  }
}

function mapear(v: unknown): ResultadoEAN {
  if (typeof v !== 'object' || v === null) throw invalido()
  const o = v as Record<string, unknown>
  const estado = o.estado
  if (typeof estado !== 'string' || !ESTADOS.includes(estado as EstadoEAN)) throw invalido()
  const id = o.producto_id
  if (id !== null && id !== undefined && (typeof id !== 'number' || !Number.isSafeInteger(id) || id <= 0)) throw invalido()
  return {
    estado: estado as EstadoEAN,
    nombre: texto(o.nombre),
    marca: texto(o.marca),
    cantidad: texto(o.cantidad),
    fuente: texto(o.fuente),
    fuentes: mapearFuentes(o.fuentes, texto(o.fuente), o),
    fotoSugerida: estado === 'encontrado' ? mapearFotoSugerida(o.foto_sugerida) : null,
    desdeCache: o.desde_cache === true,
    productoId: typeof id === 'number' ? id : null,
  }
}

function sinConexion(): ResultadoEAN {
  return {
    estado: 'sin_conexion',
    nombre: '',
    marca: '',
    cantidad: '',
    fuente: '',
    fuentes: { nombre: '', marca: '', cantidad: '' },
    fotoSugerida: null,
    desdeCache: false,
    productoId: null,
  }
}

export function crearClienteEAN(api: Api): ClienteEAN {
  return {
    async consultar(codigo) {
      const corte = new AbortController()
      let temporizador: ReturnType<typeof setTimeout> | undefined
      const vencido = new Promise<null>((resolver) => {
        temporizador = setTimeout(() => {
          corte.abort()
          resolver(null)
        }, TIEMPO_MAX_EAN_MS)
      })
      try {
        const pedido = api.pedir<unknown>('GET', `/api/catalogo/ean/${encodeURIComponent(codigo)}`, undefined, { signal: corte.signal })
        const r = await Promise.race([pedido, vencido])
        if (corte.signal.aborted) return sinConexion()
        return mapear(r)
      } catch (e) {
        if (corte.signal.aborted || (e instanceof ErrorApi && e.estado === 0)) return sinConexion()
        throw e
      } finally {
        clearTimeout(temporizador)
      }
    },
  }
}
