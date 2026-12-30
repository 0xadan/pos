// Cliente HTTP de la app del celular (RF-23, RF-26). Usa crearApi de la caja y suma lo propio del celular: corte a
// los 8 s, «Sin conexión con el local.» (también con el 502 de tailscale serve), la llave del Dueño y el aviso de baja.
// La llave vive solo en la variable de abajo: nunca en el almacenamiento, la URL ni la consola.
import { ErrorApi, crearApi } from '../../lib/api'

export const ESPERA_MS = 8000
export const SIN_CONEXION_LOCAL = 'Sin conexión con el local.'

export type Rol = 'DUENO' | 'CAJERO' | 'ENCARGADO'

export interface Persona {
  id: number
  nombre: string
  rol: Rol
}

export interface Operador {
  usuarioId: number
  nombre: string
  rol: Rol
  /** RF-99: solo viene cuando está prendida. */
  vistaSimple?: boolean
  /** RF-94: puede recibir una compra encargada. Solo viene cuando es así. */
  compras?: boolean
}

export interface Sesion {
  nombre: string
  operador: Operador | null
}

interface OperadorCrudo {
  usuario_id: number
  nombre: string
  rol: Rol
  vista_simple?: boolean
  compras?: boolean
}

export interface OpcionesCelular {
  /** Plazo propio; sin él, ESPERA_MS. */
  esperaMs?: number
  /** Para cortar el pedido antes. */
  signal?: AbortSignal
  alEstado?: (estado: number) => void
}

const operador = (o: OperadorCrudo): Operador => ({
  usuarioId: o.usuario_id,
  nombre: o.nombre,
  rol: o.rol,
  ...(o.vista_simple === true ? { vistaSimple: true } : {}),
  ...(o.compras === true ? { compras: true } : {}),
})

export function crearApiCelular(op: { fetch: typeof fetch; alNoVinculado: () => void }) {
  let llave: string | null = null

  const conLlave = async (url: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    const headers: Record<string, string> = { ...(init?.headers as Record<string, string>) }
    if (llave !== null) headers['X-Pos-Llave'] = llave
    const res = await op.fetch(url, { ...init, headers })
    // tailscale serve contesta esto con el servicio detenido: es lo mismo que no llegar.
    if (res.status >= 502 && res.status <= 504) throw new TypeError('sin conexión')
    return res
  }
  const api = crearApi({ fetch: conLlave })

  async function pedir<T>(metodo: string, ruta: string, cuerpo?: unknown, opciones?: OpcionesCelular): Promise<T> {
    const corte = new AbortController()
    const temporizador = setTimeout(() => corte.abort(), opciones?.esperaMs ?? ESPERA_MS)
    const signal = opciones?.signal ? AbortSignal.any([corte.signal, opciones.signal]) : corte.signal
    try {
      return await api.pedir<T>(metodo, ruta, cuerpo, { signal, alEstado: opciones?.alEstado })
    } catch (e) {
      if (!(e instanceof ErrorApi)) throw e
      if (e.codigo === 'sin_conexion') throw new ErrorApi('sin_conexion', SIN_CONEXION_LOCAL, 0)
      if (e.estado === 401 && e.codigo === 'celular_no_vinculado') {
        llave = null
        op.alNoVinculado()
      }
      throw e
    } finally {
      clearTimeout(temporizador)
    }
  }

  return {
    pedir,
    /** Para lo que no es JSON (los carteles): con la llave del Dueño. */
    fetch: conLlave,
    async sesion(): Promise<Sesion> {
      const r = await pedir<{ nombre: string; operador: OperadorCrudo | null }>('GET', '/api/celular/sesion')
      return { nombre: r.nombre, operador: r.operador ? operador(r.operador) : null }
    },
    async personas(): Promise<Persona[]> {
      return (await pedir<{ personas: Persona[] }>('GET', '/api/celular/personas')).personas
    },
    vincular(codigo: string, nombre: string): Promise<{ nombre: string }> {
      return pedir('POST', '/api/celular/vincular', { codigo, nombre })
    },
    async entrar(usuarioId: number, pin: string): Promise<Operador> {
      const r = await pedir<{ operador: OperadorCrudo; llave?: string }>('POST', '/api/celular/operador', { usuario_id: usuarioId, pin })
      llave = r.llave ?? null
      return operador(r.operador)
    },
    async salir(): Promise<void> {
      // El pedido sale con la llave; se olvida aunque falle.
      const pedido = pedir<void>('POST', '/api/celular/operador/salir')
      try {
        await pedido
      } finally {
        llave = null
      }
    },
    olvidarLlave(): void {
      llave = null
    },
  }
}

export type ApiCelular = ReturnType<typeof crearApiCelular>
