// Consulta del EAN para el alta de producto y relleno sin pisar lo que el
// usuario ya escribió (RF-12, CP-13). El backend consulta Open Food Facts (o
// su caché); acá solo se decide qué campos se completan, si va la atribución
// (ODbL) y adónde va el foco. Plan T-PC1-20, tanda C.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export type EstadoEAN = 'encontrado' | 'no_encontrado' | 'sin_conexion' | 'no_consultable' | 'existe_producto'

export interface ResultadoEAN {
  estado: EstadoEAN
  nombre: string
  marca: string
  cantidad: string
  fuente: string
  desdeCache: boolean
  productoId: number | null
}

export const FUENTE_OFF = 'openfoodfacts'
export const ATRIBUCION_OFF = 'Datos de Open Food Facts'
export const URL_OFF = 'https://world.openfoodfacts.org'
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
  atribucionOFF: boolean
  aviso: string | null
  foco: 'nombre' | 'costo'
  productoExistenteId: number | null
}

export interface ClienteEAN {
  consultar(codigo: string): Promise<ResultadoEAN>
}

const ESTADOS: readonly EstadoEAN[] = ['encontrado', 'no_encontrado', 'sin_conexion', 'no_consultable', 'existe_producto']

function vacio(s: string): boolean {
  return s.trim() === ''
}

export function rellenarDesdeEAN(campos: CamposAltaEAN, r: ResultadoEAN): RellenoEAN {
  const salida: CamposAltaEAN = { nombre: campos.nombre, marca: campos.marca }
  const rellenados: Array<'nombre' | 'marca'> = []
  if (r.estado === 'encontrado') {
    if (vacio(salida.nombre) && !vacio(r.nombre)) {
      salida.nombre = r.nombre
      rellenados.push('nombre')
    }
    if (vacio(salida.marca) && !vacio(r.marca)) {
      salida.marca = r.marca
      rellenados.push('marca')
    }
  }
  return {
    campos: salida,
    rellenados,
    atribucionOFF: rellenados.length > 0 && r.fuente === FUENTE_OFF,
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
    desdeCache: o.desde_cache === true,
    productoId: typeof id === 'number' ? id : null,
  }
}

function sinConexion(): ResultadoEAN {
  return { estado: 'sin_conexion', nombre: '', marca: '', cantidad: '', fuente: '', desdeCache: false, productoId: null }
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
