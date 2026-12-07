// Cliente HTTP de la interfaz (RNF-04, ADR 0003). Siempre al mismo origen,
// con la cookie de sesión (HttpOnly) que pone el backend. Los errores traen
// el mensaje del backend, que ya está en castellano. T-PC1-08 (a).

export const MENSAJE_SIN_CONEXION = 'Sin conexión con el sistema.'
export const MENSAJE_GENERICO = 'Algo falló. Probá de nuevo.'

export class ErrorApi extends Error {
  readonly codigo: string
  readonly estado: number
  constructor(codigo: string, mensaje: string, estado: number) {
    super(mensaje)
    this.name = 'ErrorApi'
    this.codigo = codigo
    this.estado = estado
  }
}

export interface OpcionesPedido {
  /** Corte del pedido: al abortarse, rechaza con sin_conexion (estado 0). */
  signal?: AbortSignal
}

export interface Api {
  pedir<T>(metodo: string, ruta: string, cuerpo?: unknown, opciones?: OpcionesPedido): Promise<T>
}

function rutaPropia(ruta: string): boolean {
  return ruta.startsWith('/') && !ruta.startsWith('//') && !ruta.includes('\\')
}

function errorDelCuerpo(v: unknown): { codigo: string; mensaje: string } | null {
  if (typeof v !== 'object' || v === null) return null
  const e = (v as { error?: unknown }).error
  if (typeof e !== 'object' || e === null) return null
  const { codigo, mensaje } = e as { codigo?: unknown; mensaje?: unknown }
  if (typeof codigo !== 'string' || typeof mensaje !== 'string' || codigo === '' || mensaje === '') return null
  return { codigo, mensaje }
}

export function crearApi(op: { fetch: typeof fetch; alSinSesion?: () => void }): Api {
  return {
    async pedir<T>(metodo: string, ruta: string, cuerpo?: unknown, opciones?: OpcionesPedido): Promise<T> {
      if (!rutaPropia(ruta)) throw new Error(`ruta fuera del origen: ${ruta}`)
      const init: RequestInit = { method: metodo, credentials: 'same-origin', headers: { Accept: 'application/json' } }
      if (cuerpo !== undefined) {
        init.headers = { Accept: 'application/json', 'Content-Type': 'application/json' }
        init.body = JSON.stringify(cuerpo)
      }
      if (opciones?.signal) init.signal = opciones.signal

      let res: Response
      let texto: string
      try {
        res = await op.fetch(ruta, init)
        texto = await res.text()
      } catch {
        throw new ErrorApi('sin_conexion', MENSAJE_SIN_CONEXION, 0)
      }

      let datos: unknown = undefined
      let jsonValido = true
      if (texto !== '') {
        try {
          datos = JSON.parse(texto)
        } catch {
          jsonValido = false
        }
      }

      if (res.ok) {
        if (!jsonValido) throw new ErrorApi('error_interno', MENSAJE_GENERICO, res.status)
        return datos as T
      }

      const e = jsonValido ? errorDelCuerpo(datos) : null
      if (e === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, res.status)
      if (res.status === 401 && e.codigo === 'sin_sesion') op.alSinSesion?.()
      throw new ErrorApi(e.codigo, e.mensaje, res.status)
    },
  }
}
