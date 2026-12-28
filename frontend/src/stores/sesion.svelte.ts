// Sesión de esta pantalla (RNF-04, RN-21): emparejada o no. El token vive
// en una cookie HttpOnly que pone el backend; acá solo se sabe el estado.
// T-PC1-08 (a).
import { crearApi, ErrorApi } from '../lib/api'
import { crearEspera } from '../lib/reconexion'

export interface Dispositivo {
  id: number
  nombre: string
  tipo: string
}

export interface RespuestaSesion {
  emparejado: boolean
  dispositivo?: Dispositivo
  /** Solo sin emparejar: el nombre de fantasía del local, si está cargado. */
  nombre_local?: string
  /** Solo sin emparejar y mientras el Dueño no tiene PIN. */
  falta_pin_dueno?: boolean
}

export type EstadoSesion = 'cargando' | 'no_emparejado' | 'emparejado'

export const sesion = $state<{ estado: EstadoSesion; dispositivo: Dispositivo | null; sinConexion: boolean }>({
  estado: 'cargando',
  dispositivo: null,
  sinConexion: false,
})

export function marcarNoEmparejado(): void {
  sesion.estado = 'no_emparejado'
  sesion.dispositivo = null
}

function aplicar(r: RespuestaSesion): void {
  sesion.sinConexion = false
  if (r.emparejado && r.dispositivo) {
    sesion.dispositivo = r.dispositivo
    sesion.estado = 'emparejado'
  } else {
    marcarNoEmparejado()
  }
}

/** Enganche del 429 con `Retry-After` (RN-21): lo conecta stores/operador.svelte.ts sin ciclo de imports. */
export const enganches: { alBloqueoPin?: (segundos: number) => void; alSinPermiso?: () => void; alPinAceptado?: () => void; alErrorConPin?: () => void } = {}

export const api = crearApi({
  fetch: globalThis.fetch.bind(globalThis),
  alSinSesion: marcarNoEmparejado,
  alBloqueoPin: (seg) => enganches.alBloqueoPin?.(seg),
  alSinPermiso: () => enganches.alSinPermiso?.(),
  alPinAceptado: () => enganches.alPinAceptado?.(),
  alErrorConPin: () => enganches.alErrorConPin?.(),
})

export function pedirSesion(): Promise<RespuestaSesion> {
  return api.pedir<RespuestaSesion>('GET', '/api/sesion')
}

const esperaCarga = crearEspera()
let reintentoCarga: ReturnType<typeof setTimeout> | null = null

/** Pregunta al backend si esta pantalla está emparejada; sin conexión, reintenta. */
export async function cargarSesion(): Promise<void> {
  if (reintentoCarga !== null) clearTimeout(reintentoCarga)
  reintentoCarga = null
  try {
    aplicar(await pedirSesion())
    esperaCarga.reiniciar()
  } catch (e) {
    if (e instanceof ErrorApi && e.codigo === 'sin_sesion') return
    sesion.sinConexion = true
    reintentoCarga = setTimeout(() => void cargarSesion(), esperaCarga.siguiente())
  }
}

/** Empareja esta pantalla con el PIN del Dueño. Tira ErrorApi con el mensaje del backend. */
export async function emparejar(pin: string): Promise<void> {
  aplicar(await api.pedir<RespuestaSesion>('POST', '/api/sesion/emparejar', { pin }))
}
