// Lo que se anota sin conexión con el local (RN-29): qué es, cómo se muestra y cómo viaja. Nada mueve plata ni precios.
import type { NombreIcono } from '../iconos'
import type { Rol } from './apiCelular'
import { momento } from './textoCopia'

export type TipoAnotacion = 'FALTANTE' | 'ETIQUETA' | 'COSTO_VISTO' | 'NOTA'

export interface DatosAnotacion {
  producto_id?: number
  proveedor_id?: number
  unidades_por_pack?: number
  precio_pack_centavos?: number
  texto?: string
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

/** El costo visto lo sube el Dueño (RN-24); las notas del turno no son del Encargado (RN-30). */
export function puedeSubir(tipo: TipoAnotacion, rol: Rol): boolean {
  if (tipo === 'COSTO_VISTO') return rol === 'DUENO'
  return tipo !== 'NOTA' || rol !== 'ENCARGADO'
}
const quienes = (tipo: TipoAnotacion): string => (tipo === 'COSTO_VISTO' ? 'el Dueño' : tipo === 'NOTA' ? 'el Dueño o un Cajero' : 'alguien')
export const aQuienEspera = (tipo: TipoAnotacion): string => `Sube cuando entre ${quienes(tipo)}`
export const quienLaResuelve = (tipo: TipoAnotacion): string => `Para reintentar o descartar tiene que entrar ${quienes(tipo)}`

export const ICONO: Record<TipoAnotacion, NombreIcono> = { FALTANTE: 'falta', ETIQUETA: 'etiqueta', COSTO_VISTO: 'camion', NOTA: 'lapiz' }

/** Sin importes: lo puede mirar cualquiera. El texto de una nota, solo quien ve las notas del turno. */
export function titulo(a: Anotacion, rol: Rol | null): string {
  switch (a.tipo) {
    case 'FALTANTE':
      return `Se acabó ${a.nombre}`
    case 'ETIQUETA':
      return `Etiqueta de ${a.nombre}`
    case 'COSTO_VISTO':
      return `Costo visto de ${a.nombre}`
    case 'NOTA':
      return rol !== null && puedeSubir('NOTA', rol) ? `Nota: ${a.nombre}` : 'Nota del turno'
  }
}
export const detalle = (a: Anotacion, ahora: Date): string => [a.quien?.nombre, momento(new Date(a.hora), ahora)].filter(Boolean).join(' · ')
