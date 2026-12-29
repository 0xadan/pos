// Cliente HTTP de Configuración › Dispositivos (RF-23, RN-21; T-AND1-01) y la cuenta del código. El backend decide todo:
// acá se arman los pedidos y se pasa a camelCase. El PIN, el código y el enlace no se guardan ni van a la consola.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export type EstadoAcceso = 'listo' | 'sin_configurar' | 'con_problema'

export interface Celular {
  id: number
  nombre: string
  vinculadoEn: string
  ultimoUso: string | null
}

export interface ListaDispositivos {
  acceso: { estado: EstadoAcceso; direccion: string }
  codigoVenceEn: string | null
  dispositivos: Celular[]
  caja?: { vinculadoEn: string }
  /** El código vigente se anuló porque lo escribieron mal. */
  codigoAnuladoPorErrores?: boolean
}

export interface CodigoVinculacion {
  codigo: string
  enlace: string
  venceEn: string
  /** Un renglón por fila, '1' en los cuadros negros, sin margen. */
  qr: string[]
}

export interface ClienteDispositivos {
  listar(): Promise<ListaDispositivos>
  pedirCodigo(pin: string): Promise<CodigoVinculacion>
  anularCodigo(): Promise<void>
  baja(id: number, pin: string): Promise<void>
}

interface ListaDto {
  acceso: { estado: EstadoAcceso; direccion: string }
  codigo_vence_en: string | null
  dispositivos: Array<{ id: number; nombre: string; vinculado_en: string; ultimo_uso: string | null }>
  caja?: { vinculado_en: string } | null
  codigo_anulado_por_errores?: boolean
}

interface CodigoDto {
  codigo?: unknown
  enlace?: unknown
  vence_en?: unknown
  qr?: unknown
}

export function crearClienteDispositivos(api: Api): ClienteDispositivos {
  return {
    async listar() {
      const r = await api.pedir<ListaDto>('GET', '/api/dispositivos')
      return {
        acceso: { estado: r.acceso.estado, direccion: r.acceso.direccion },
        codigoVenceEn: r.codigo_vence_en,
        dispositivos: r.dispositivos.map((d) => ({ id: d.id, nombre: d.nombre, vinculadoEn: d.vinculado_en, ultimoUso: d.ultimo_uso })),
        ...(r.caja ? { caja: { vinculadoEn: r.caja.vinculado_en } } : {}),
        ...(r.codigo_anulado_por_errores === undefined ? {} : { codigoAnuladoPorErrores: r.codigo_anulado_por_errores }),
      }
    },
    async pedirCodigo(pin) {
      const r = await api.pedir<CodigoDto>('POST', '/api/dispositivos/codigo', { pin })
      const { codigo, enlace, vence_en: venceEn, qr } = r ?? {}
      if (typeof codigo !== 'string' || typeof enlace !== 'string' || typeof venceEn !== 'string' || !Array.isArray(qr) || qr.length === 0 || !qr.every((f) => typeof f === 'string')) {
        throw new ErrorApi('error_interno', MENSAJE_GENERICO, 201)
      }
      return { codigo, enlace, venceEn, qr: qr as string[] }
    },
    async anularCodigo() {
      await api.pedir<void>('POST', '/api/dispositivos/codigo/anular')
    },
    async baja(id, pin) {
      await api.pedir<void>('POST', `/api/dispositivos/${id}/baja`, { pin })
    },
  }
}

/** Con `intentos_restantes`, el PIN equivocado dice cuántos quedan; cualquier otro error pasa igual. */
export function conIntentos(e: unknown): unknown {
  if (!(e instanceof ErrorApi) || e.codigo !== 'pin_incorrecto') return e
  const n = e.detalle.intentos_restantes
  if (typeof n !== 'number' || n < 1) return e
  const quedan = n === 1 ? 'Te queda 1 intento.' : `Te quedan ${n} intentos.`
  return new ErrorApi(e.codigo, `Ese PIN no es el del Dueño. ${quedan}`, e.estado, { ...e.detalle })
}

/** Segundos que faltan, redondeando hacia arriba; nunca negativo. */
export function segundosQueFaltan(venceEn: string, ahoraMs: number): number {
  return Math.max(0, Math.ceil((Date.parse(venceEn) - ahoraMs) / 1000))
}

/** «9:42». */
export function textoCuenta(segundos: number): string {
  return `${Math.floor(segundos / 60)}:${String(segundos % 60).padStart(2, '0')}`
}

/** «482 913». */
export function codigoAgrupado(codigo: string): string {
  return `${codigo.slice(0, 3)} ${codigo.slice(3)}`
}
