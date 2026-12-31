// Lo que se anota sin conexión con el local (RN-29): qué es, cómo se muestra y cómo viaja. Nada mueve plata ni precios.
import type { NivelFaltante } from '../../lib/faltantesApi'
import type { NombreIcono } from '../iconos'
import type { Rol } from './apiCelular'
import type { Resultado } from './compra'
import { momento } from './textoCopia'

export type TipoAnotacion =
  | 'FALTANTE'
  | 'ETIQUETA'
  | 'COSTO_VISTO'
  | 'NOTA'
  // Control de góndola (RF-96).
  | 'CONTROL'
  // La foto rápida de un producto (RF-56), por su propia ruta.
  | 'FOTO'
  // De una compra encargada (RF-78). La foto de la boleta va sola, por su propia ruta.
  | 'COMPRA_RESPUESTA'
  | 'COMPRA_TERMINADA'
  | 'COMPRA_FOTO'
/** Van con una foto: de a una y por su ruta. */
export const llevaFoto = (tipo: TipoAnotacion): boolean => tipo === 'FOTO' || tipo === 'COMPRA_FOTO'
export const deCompra = (tipo: TipoAnotacion): boolean => tipo.startsWith('COMPRA_')

export interface DatosAnotacion {
  producto_id?: number
  proveedor_id?: number
  unidades_por_pack?: number
  precio_pack_centavos?: number
  texto?: string
  /** De un faltante; sin él, «Se acabó». */
  nivel?: NivelFaltante
  /** De un control de góndola: si el cartel decía ese precio. */
  coincide?: boolean
  precio_centavos?: number
  pedido_id?: number
  item_id?: number
  resultado?: Resultado
  cantidad_milesimas?: number
  unidades_por_bulto?: number
  precio_bulto_centavos?: number
  reemplazo_producto_id?: number
  gastado_centavos?: number
}

export interface Anotacion {
  clave: string
  tipo: TipoAnotacion
  /** ISO, con el reloj del celular. */
  hora: string
  /** null: no había nadie adentro; queda a nombre de quien entre cuando suba. */
  quien: { id: number; nombre: string } | null
  /** El producto, o el texto de la nota. */
  nombre: string
  datos: DatosAnotacion
  /** El nombre de lo que se llevó en su lugar: no viaja. */
  reemplazo?: string
  /** La hoja de la boleta o la foto del producto. */
  foto?: Blob
  /** Por qué no la aceptó la PC (CP-115). No se vuelve a mandar sola. */
  motivo?: string
}

export interface AlmacenAnotaciones {
  leer(): Promise<Anotacion[]>
  /** Vuelve recién cuando quedó escrita. */
  guardar(a: Anotacion): Promise<void>
  sacar(claves: readonly string[]): Promise<void>
}

/** Lo mismo que MaxAnotaciones del servidor. */
export const POR_ENVIO = 50

export const paraEnviar = (a: Anotacion) => ({ clave: a.clave, tipo: a.tipo, hora: a.hora, ...(a.quien ? { usuario_id: a.quien.id } : {}), ...a.datos })

const DEL_DUENO: readonly TipoAnotacion[] = ['COSTO_VISTO', 'FOTO']
/** El costo visto (RN-24) y la foto (RF-56) los sube el Dueño; las notas del turno no son del Encargado (RN-30). */
export function puedeSubir(tipo: TipoAnotacion, rol: Rol): boolean {
  if (DEL_DUENO.includes(tipo)) return rol === 'DUENO'
  return tipo !== 'NOTA' || rol !== 'ENCARGADO'
}
const quienes = (tipo: TipoAnotacion): string => (DEL_DUENO.includes(tipo) ? 'el Dueño' : tipo === 'NOTA' ? 'el Dueño o un Cajero' : 'alguien')
/** Quién la sube y la resuelve. Lo de una compra encargada, solo quien la hace (CP-107). */
export const leToca = (a: Pick<Anotacion, 'tipo' | 'quien'>, yo: { usuarioId: number; rol: Rol } | null): boolean =>
  yo !== null && (deCompra(a.tipo) ? a.quien?.id === yo.usuarioId : puedeSubir(a.tipo, yo.rol))

const quienesDe = (a: Pick<Anotacion, 'tipo' | 'quien'>): string => (deCompra(a.tipo) && a.quien ? a.quien.nombre : quienes(a.tipo))
export const aQuienEspera = (a: Pick<Anotacion, 'tipo' | 'quien'>): string => `Sube cuando entre ${quienesDe(a)}`
export const quienLaResuelve = (a: Pick<Anotacion, 'tipo' | 'quien'>): string => `Para reintentar o descartar tiene que entrar ${quienesDe(a)}`

export const ICONO: Record<TipoAnotacion, NombreIcono> = { FALTANTE: 'falta', ETIQUETA: 'etiqueta', COSTO_VISTO: 'camion', NOTA: 'lapiz', CONTROL: 'etiqueta', FOTO: 'camara', COMPRA_RESPUESTA: 'carro', COMPRA_TERMINADA: 'carro', COMPRA_FOTO: 'camara' }

/** Sin importes: lo puede mirar cualquiera. El texto de una nota, solo quien ve las notas del turno. */
export function titulo(a: Anotacion, rol: Rol | null): string {
  switch (a.tipo) {
    case 'FALTANTE':
      return `${a.datos.nivel === 'POCO' ? 'Queda poco' : 'Se acabó'} ${a.nombre}`
    case 'ETIQUETA':
      return `Etiqueta de ${a.nombre}`
    case 'COSTO_VISTO':
      return `Costo visto de ${a.nombre}`
    case 'NOTA':
      return rol !== null && puedeSubir('NOTA', rol) ? `Nota: ${a.nombre}` : 'Nota del turno'
    case 'CONTROL':
      return `Control de ${a.nombre}`
    case 'FOTO':
      return `Foto de ${a.nombre}`
    case 'COMPRA_RESPUESTA':
      return `Compra: ${a.nombre}`
    case 'COMPRA_TERMINADA':
      return `Compra terminada en ${a.nombre}`
    case 'COMPRA_FOTO':
      return `Foto de la boleta de ${a.nombre}`
  }
}
export const detalle = (a: Anotacion, ahora: Date): string => [a.quien?.nombre, momento(new Date(a.hora), ahora)].filter(Boolean).join(' · ')
