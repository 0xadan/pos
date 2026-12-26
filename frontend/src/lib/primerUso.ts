// Primer arranque (H-Primer-PIN, H-Primeros-pasos; ADR 0087): el primer PIN del Dueño, los cuatro pasos que se ofrecen
// la primera vez y lo que cada uno le pide al backend.
import type { Api } from './api'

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
  /** La última importación de StarPOS que trajo productos. */
  starpos: { importados: number; paraRevisar: number } | null
  /** Los pasos que se saltaron (se avisan en «Hoy»). */
  saltados: ClavePaso[]
}

export function crearClientePrimerUso(api: Api) {
  return {
    async estado(): Promise<EstadoPrimerUso> {
      const r = await api.pedir<{ terminado: boolean; starpos?: { importados: number; para_revisar: number } | null; saltados?: string[] | null }>('GET', '/api/primer-uso')
      return {
        terminado: r.terminado === true,
        starpos: r.starpos ? { importados: r.starpos.importados, paraRevisar: r.starpos.para_revisar } : null,
        saltados: PASOS.map((p) => p.clave).filter((c) => r.saltados?.includes(c)),
      }
    },
    async terminar(saltados: readonly ClavePaso[]): Promise<void> {
      await api.pedir<void>('POST', '/api/primer-uso/terminado', { saltados })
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

/** Crea el primer PIN; sin nombre, el Dueño queda como «Dueño». */
export async function crearPinDueno(api: Api, pin: string, nombre: string): Promise<void> {
  await api.pedir<void>('POST', '/api/dueno/pin', nombre === '' ? { pin } : { pin, nombre })
}
