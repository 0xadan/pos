// Cliente HTTP de la interfaz (RNF-04, ADR 0003). Siempre al mismo origen,
// con la cookie de sesión (HttpOnly) que pone el backend. Los errores traen
// el mensaje del backend, que ya está en castellano. T-PC1-08 (a). Un Blob va como cuerpo crudo (T-PC5-04).

export const MENSAJE_SIN_CONEXION = 'Sin conexión con el sistema.'

/** Al volver la conexión, el aviso de que no la había ya no es cierto (F-021): se saca. Cualquier otro texto queda. */
export function sinAvisoDeConexion(texto: string | null): string | null {
  return texto === MENSAJE_SIN_CONEXION ? null : texto
}
export const MENSAJE_GENERICO = 'Algo falló. Probá de nuevo.'

export class ErrorApi extends Error {
  readonly codigo: string
  readonly estado: number
  /** Campos extra del error (por ejemplo `arca` y `propio` en un conflicto fiscal); vacío si no hay. */
  readonly detalle: Readonly<Record<string, unknown>>
  /** Segundos del `Retry-After` de un 429 (bloqueo de PIN, RN-21); ausente si no vino. */
  readonly reintentarEnSeg?: number
  constructor(codigo: string, mensaje: string, estado: number, detalle: Record<string, unknown> = {}, reintentarEnSeg?: number) {
    super(mensaje)
    this.detalle = detalle
    this.name = 'ErrorApi'
    this.codigo = codigo
    this.estado = estado
    if (reintentarEnSeg !== undefined) this.reintentarEnSeg = reintentarEnSeg
  }
}

/**
 * El texto que se muestra para un error: sin conexión, el del backend o el genérico. `extra` contesta los casos
 * propios de una pantalla antes que los comunes (devolviendo `undefined` sigue el camino normal).
 */
export function mensajeError(e: unknown, extra?: (e: unknown) => string | undefined): string {
  const propio = extra?.(e)
  if (propio !== undefined) return propio
  if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
  return MENSAJE_GENERICO
}

export interface OpcionesPedido {
  /** Corte del pedido: al abortarse, rechaza con sin_conexion (estado 0). */
  signal?: AbortSignal
  /** Se llama con el status HTTP apenas llega la respuesta (también si es un error); no cambia el resultado. */
  alEstado?: (estado: number) => void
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

/** Campos del cuerpo de error que no son codigo/mensaje (propios del error y del cuerpo). */
function extrasDelError(v: unknown): Record<string, unknown> {
  const cuerpo = v as Record<string, unknown>
  const interno = cuerpo.error as Record<string, unknown>
  const extras: Record<string, unknown> = {}
  for (const [k, val] of Object.entries(cuerpo)) if (k !== 'error') extras[k] = val
  for (const [k, val] of Object.entries(interno)) if (k !== 'codigo' && k !== 'mensaje') extras[k] = val
  return extras
}

/** El pedido llevó un PIN escrito. */
/** Errores que hablan del PIN mismo: con uno de estos el Dueño no quedó verificado. */
const CODIGOS_DE_PIN = new Set(['pin_incorrecto', 'pin_requerido', 'pin_formato', 'pin_bloqueado'])

function llevaPin(cuerpo: unknown): boolean {
  const pin = typeof cuerpo === 'object' && cuerpo !== null ? (cuerpo as { pin?: unknown }).pin : undefined
  return typeof pin === 'string' && pin !== ''
}

/** `Retry-After` en segundos enteros (solo la forma numérica); undefined si falta o no sirve. */
function segundosDeEspera(res: Response): number | undefined {
  const v = res.headers.get('Retry-After')
  if (v === null || !/^\d+$/.test(v.trim())) return undefined
  return Number(v.trim())
}

export function crearApi(op: { fetch: typeof fetch; alSinSesion?: () => void; alBloqueoPin?: (segundos: number) => void; alSinPermiso?: () => void; alPinAceptado?: () => void; alErrorConPin?: () => void }): Api {
  return {
    async pedir<T>(metodo: string, ruta: string, cuerpo?: unknown, opciones?: OpcionesPedido): Promise<T> {
      if (!rutaPropia(ruta)) throw new Error(`ruta fuera del origen: ${ruta}`)
      const init: RequestInit = { method: metodo, credentials: 'same-origin', headers: { Accept: 'application/json' } }
      if (typeof FormData !== 'undefined' && cuerpo instanceof FormData) {
        // Multipart (el adjunto del asistente, RF-83): sin Content-Type, el navegador pone el boundary.
        init.body = cuerpo
      } else if (cuerpo instanceof Blob) {
        // Cuerpo crudo (la foto del producto, RF-56): va tal cual, con su propio tipo.
        init.headers = { Accept: 'application/json', 'Content-Type': cuerpo.type || 'application/octet-stream' }
        init.body = cuerpo
      } else if (cuerpo !== undefined) {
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
      opciones?.alEstado?.(res.status)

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
        if (llevaPin(cuerpo)) op.alPinAceptado?.()
        return datos as T
      }

      const e = jsonValido ? errorDelCuerpo(datos) : null
      if (e === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, res.status)
      if (res.status === 401 && e.codigo === 'sin_sesion') op.alSinSesion?.()
      if (res.status === 403 && e.codigo === 'sin_permiso') op.alSinPermiso?.()
      const espera = res.status === 429 ? segundosDeEspera(res) : undefined
      // Solo el PIN bloqueado bloquea el teclado de PIN; otro límite de pedidos no (F-047).
      if (espera !== undefined && e.codigo === 'pin_bloqueado') op.alBloqueoPin?.(espera)
      // El pedido falló por otra cosa (un 409 que pide confirmar, Mercado Pago que rechaza): el PIN pudo ser bueno y el
      // backend haber dejado verificado al Dueño (ADR 0133). No se da por hecho: se avisa para releer el operador.
      if (llevaPin(cuerpo) && !CODIGOS_DE_PIN.has(e.codigo)) op.alErrorConPin?.()
      throw new ErrorApi(e.codigo, e.mensaje, res.status, extrasDelError(datos), espera)
    },
  }
}

/**
 * Pedido de cuerpo crudo (PNG, PDF): manda `cuerpo` tal cual con `Content-Type: tipo` y devuelve la
 * respuesta como Blob; si la respuesta es JSON (cuerpo de éxito) también va como Blob. Los errores
 * se tratan igual que en `Api.pedir` (ErrorApi con codigo y mensaje del backend). T-PC5-03.
 */
export async function pedirCrudo(
  fetchFn: typeof fetch,
  metodo: string,
  ruta: string,
  cuerpo?: Blob | string,
  tipo?: string,
): Promise<Blob> {
  if (!rutaPropia(ruta)) throw new Error(`ruta fuera del origen: ${ruta}`)
  const headers: Record<string, string> = {}
  if (tipo !== undefined) headers['Content-Type'] = tipo
  const init: RequestInit = { method: metodo, credentials: 'same-origin', headers }
  if (cuerpo !== undefined) init.body = cuerpo

  let res: Response
  let blob: Blob
  try {
    res = await fetchFn(ruta, init)
    blob = await res.blob()
  } catch {
    throw new ErrorApi('sin_conexion', MENSAJE_SIN_CONEXION, 0)
  }
  if (res.ok) return blob

  let datos: unknown
  try {
    datos = JSON.parse(await blob.text())
  } catch {
    datos = undefined
  }
  const e = errorDelCuerpo(datos)
  if (e === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, res.status)
  const espera = res.status === 429 ? segundosDeEspera(res) : undefined
  throw new ErrorApi(e.codigo, e.mensaje, res.status, extrasDelError(datos), espera)
}
