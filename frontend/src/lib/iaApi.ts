// Cliente de la clave de la IA (T-DIS-16, ADR 0079; RF-82, RN-21, RNF-04). Contrato en
// backend/internal/compras_ia/adaptadores/http/rutas.go (T-PC1-07): GET /api/ia/estado, PUT /api/ia/clave (204) y
// POST /api/ia/clave/borrar (204). La clave y el PIN viajan solo en el cuerpo del pedido: no se guardan acá, ni en un
// store, ni en localStorage, y el backend nunca devuelve la clave (solo si está cargada).
import type { Api } from './api'

/** `rechazada`: está guardada pero Google no la aceptó en la última llamada. */
export type EstadoClaveIA = 'configurada' | 'falta' | 'danada' | 'rechazada'

export interface EstadoIAJSON {
  habilitada: boolean
  clave: EstadoClaveIA
  clave_cargada_en?: string | null
  modelo: string
  lote: number
}

export interface FichaClaveIA {
  clave: EstadoClaveIA
  cargadaEn: string | null
}

export interface ClienteIA {
  estado(): Promise<EstadoClaveIA>
  /** El estado y cuándo se cargó la clave (null sin clave o sin fecha). */
  ficha(): Promise<FichaClaveIA>
  guardarClave(clave: string, pin: string): Promise<void>
  borrarClave(pin: string): Promise<void>
}

export function crearClienteIA(api: Api): ClienteIA {
  return {
    async estado() {
      const r = await api.pedir<EstadoIAJSON>('GET', '/api/ia/estado')
      return r.clave
    },
    async ficha() {
      const r = await api.pedir<EstadoIAJSON>('GET', '/api/ia/estado')
      return { clave: r.clave, cargadaEn: r.clave_cargada_en ?? null }
    },
    async guardarClave(clave, pin) {
      await api.pedir<void>('PUT', '/api/ia/clave', { clave, pin })
    },
    async borrarClave(pin) {
      await api.pedir<void>('POST', '/api/ia/clave/borrar', { pin })
    },
  }
}

export interface TarjetaClaveIA {
  insignia: { tono: 'exito' | 'error' | 'neutra'; texto: string }
  detalle: string
  boton: 'Cargar clave' | 'Cambiar clave'
  puedeBorrar: boolean
}

/** Lo que muestra la tarjeta «Clave de la IA» según el estado (nunca el valor, ni parcial). */
export function tarjetaClaveIA(estado: EstadoClaveIA): TarjetaClaveIA {
  switch (estado) {
    case 'configurada':
      return { insignia: { tono: 'exito', texto: '✓ Clave cargada' }, detalle: 'Guardada cifrada en esta PC. No se muestra nunca.', boton: 'Cambiar clave', puedeBorrar: true }
    case 'danada':
      return { insignia: { tono: 'error', texto: '! No se puede leer' }, detalle: 'La clave guardada no se puede leer: cargala de nuevo.', boton: 'Cambiar clave', puedeBorrar: true }
    default:
      return { insignia: { tono: 'neutra', texto: '✕ Sin clave' }, detalle: 'Sin la clave, el asistente no funciona. La carga el técnico.', boton: 'Cargar clave', puedeBorrar: false }
  }
}

export const MOTIVO_CARGAR_CLAVE = { para: 'Para guardar', que: 'la clave de la IA' } as const
export const MOTIVO_BORRAR_CLAVE = { para: 'Para borrar', que: 'la clave de la IA' } as const
export const CLAVE_GUARDADA = 'Clave guardada.'
export const CLAVE_BORRADA = 'Clave borrada.'
export const FALTA_CLAVE = 'Pegá la clave.'
