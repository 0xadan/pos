// Cliente HTTP de la reimpresión (P, RF-47) y lectura de los avisos de la
// impresora que llegan por /ws (RF-39, RF-47). Objeto 'caja' (ticket interno
// y cierres, T-PC1-18) con numero_ticket 0. El backend imprime por el
// outbox: acá solo se pide y se muestra. Plan T-PC1-17, tanda 3.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import type { MensajeWS } from './ws'

export const RUTA_REIMPRIMIR_ULTIMO = '/api/caja/ticket/reimprimir-ultimo'

export interface ResultadoReimpresion {
  numeroTicket: number
}

/** Un aviso de falla que sigue vigente y hace cuánto se dio. */
export interface AvisoVigente {
  aviso: AvisoImpresora
  haceSegundos: number
}

export interface ClienteImpresora {
  reimprimirUltimo(): Promise<ResultadoReimpresion>
  /** Los avisos de falla de esta caja que siguen vigentes, para releerlos al volver la conexión. */
  avisos(): Promise<AvisoVigente[]>
}

export function crearClienteImpresora(api: Api): ClienteImpresora {
  return {
    async reimprimirUltimo() {
      const r = await api.pedir<{ numero_ticket?: unknown } | null>('POST', RUTA_REIMPRIMIR_ULTIMO)
      const n = typeof r === 'object' && r !== null ? r.numero_ticket : undefined
      if (typeof n !== 'number' || !Number.isSafeInteger(n) || n <= 0) {
        throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      }
      return { numeroTicket: n }
    },
    async avisos() {
      const r = await api.pedir<{ avisos?: unknown } | null>('GET', '/api/impresora/avisos')
      if (!Array.isArray(r?.avisos)) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return (r.avisos as unknown[]).flatMap((datos) => {
        const aviso = leerAvisoImpresora({ tipo: 'impresora', datos })
        const hace = (datos as { hace_segundos?: unknown } | null)?.hace_segundos
        return aviso !== null && esEntero(hace, 0) ? [{ aviso, haceSegundos: hace }] : []
      })
    },
  }
}

export function mensajeReimprimiendo(numeroTicket: number): string {
  return `Reimprimiendo ticket Nº ${numeroTicket}`
}

export type EstadoAvisoImpresora = 'reintentando' | 'descartado' | 'ok'
export type ObjetoImpresora = 'ticket' | 'cajon' | 'caja'

export interface AvisoImpresora {
  estado: EstadoAvisoImpresora
  objeto: ObjetoImpresora
  numeroTicket: number
  dispositivoId: number
  mensaje: string
}

function esEntero(v: unknown, minimo: number): v is number {
  return typeof v === 'number' && Number.isSafeInteger(v) && v >= minimo
}

/** Mensaje WS `impresora` → aviso; otro tipo o datos inválidos → null. */
export function leerAvisoImpresora(m: MensajeWS): AvisoImpresora | null {
  if (m.tipo !== 'impresora') return null
  const d = m.datos
  if (typeof d !== 'object' || d === null) return null
  const { estado, objeto, numero_ticket, dispositivo_id, mensaje } = d as Record<string, unknown>
  if (estado !== 'reintentando' && estado !== 'descartado' && estado !== 'ok') return null
  if (objeto !== 'ticket' && objeto !== 'cajon' && objeto !== 'caja') return null
  if (!esEntero(numero_ticket, 0) || !esEntero(dispositivo_id, 1)) return null
  if (typeof mensaje !== 'string' || mensaje === '') return null
  return { estado, objeto, numeroTicket: numero_ticket, dispositivoId: dispositivo_id, mensaje }
}
