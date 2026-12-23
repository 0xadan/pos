// Primer arranque (H-Primer-PIN, H-Primeros-pasos; ADR 0087): el primer PIN del Dueño, los cuatro pasos que se ofrecen
// la primera vez y lo que cada uno le pide al backend.
import { ErrorApi, type Api } from './api'

export type ClavePaso = 'local' | 'cobros' | 'usuarios' | 'productos'
export interface DefPaso {
  clave: ClavePaso
  nombre: string
  titulo: string
  bajada: string
}

const PASOS: readonly DefPaso[] = [
  { clave: 'local', nombre: 'Tu local', titulo: 'Tu local', bajada: 'Es lo que sale arriba del ticket.' },
  { clave: 'cobros', nombre: 'Cobros', titulo: 'Cómo vas a cobrar', bajada: 'El efectivo ya está listo. Lo demás se puede sumar ahora o después, desde Configuración.' },
  { clave: 'usuarios', nombre: 'Usuarios', titulo: 'Quién usa la caja', bajada: 'Vos entrás con tu PIN. Los cajeros no ven costos ni ganancias.' },
  { clave: 'productos', nombre: 'Productos', titulo: 'Tus productos', bajada: 'Elegí cómo empezar. Se pueden combinar.' },
]

export const pasosPrimerUso = (): readonly DefPaso[] => PASOS

/** `#/primer-uso/3` → 3; sin número o fuera de 1 a `total`, el primero. */
export function pasoDe(partes: readonly string[], total: number = PASOS.length): number {
  const n = Number(partes[0])
  return Number.isInteger(n) && n >= 1 && n <= total ? n : 1
}

export const hrefPaso = (n: number): string => `#/primer-uso/${n}`

export interface ResultadoLista {
  productos: number
  conError: number
  errores: { fila: number; mensaje: string }[]
}

export interface EstadoPrimerUso {
  terminado: boolean
  /** Lo último traído de StarPOS (todavía sin backend; BACKEND-PENDIENTE «Primeros pasos»). */
  starpos: { importados: number; paraRevisar: number } | null
}

export function crearClientePrimerUso(api: Api) {
  return {
    async estado(): Promise<EstadoPrimerUso> {
      const r = await api.pedir<{ terminado: boolean; starpos?: { importados: number; para_revisar: number } | null }>('GET', '/api/primer-uso')
      return { terminado: r.terminado === true, starpos: r.starpos ? { importados: r.starpos.importados, paraRevisar: r.starpos.para_revisar } : null }
    },
    async terminar(): Promise<void> {
      await api.pedir<void>('POST', '/api/primer-uso/terminado')
    },
    async buscarImpresora(): Promise<boolean> {
      return (await api.pedir<{ encontrada: boolean }>('GET', '/api/impresora/estado')).encontrada === true
    },
    async imprimirPrueba(): Promise<void> {
      await api.pedir<unknown>('POST', '/api/impresora/prueba')
    },
    async subirLista(archivo: File): Promise<ResultadoLista> {
      const f = new FormData()
      f.append('archivo', archivo, archivo.name)
      const r = await api.pedir<{ productos: number; con_error: number; errores?: { fila: number; mensaje: string }[] }>('POST', '/api/productos/importar', f)
      return { productos: r.productos, conError: r.con_error, errores: r.errores ?? [] }
    },
  }
}

/**
 * ¿Todavía no hay PIN del Dueño? Se pregunta con un PIN vacío, que no crea nada: con PIN ya puesto responde 409 sin
 * mirar lo que llegó y, sin PIN, 400 `pin_formato`. Si no se puede saber, se sigue con «Emparejar».
 */
export async function faltaPinDueno(api: Api): Promise<boolean> {
  try {
    await api.pedir<void>('POST', '/api/dueno/pin', { pin: '' })
  } catch (e) {
    return e instanceof ErrorApi && e.codigo === 'pin_formato'
  }
  return false
}

export const AVISO_NOMBRE = 'Guardar tu nombre todavía no está disponible.'
/** Algo que quedó del primer PIN y se avisa una vez en los primeros pasos. */
export const pendienteDeAvisar = { texto: '' }

/** Crea el primer PIN. El nombre todavía no lo acepta el backend: se reintenta sin él y se avisa después. */
export async function crearPinDueno(api: Api, pin: string, nombre: string): Promise<void> {
  if (nombre !== '') {
    try {
      return await api.pedir<void>('POST', '/api/dueno/pin', { pin, nombre })
    } catch (e) {
      if (!(e instanceof ErrorApi && e.codigo === 'datos_invalidos')) throw e
      pendienteDeAvisar.texto = AVISO_NOMBRE
    }
  }
  await api.pedir<void>('POST', '/api/dueno/pin', { pin })
}
