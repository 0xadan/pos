// Salir de un cobro mixto devolviendo lo ya cobrado (T-NUE-17, ADR 0094, RF-06, RF-33, RN-21). El backend decide
// qué se devuelve por Mercado Pago y qué queda a mano; acá solo se pide y se muestra.
import type { Api } from './api'

export type EstadoDevolucionParte = 'DEVUELTA' | 'PENDIENTE' | 'A_MANO' | 'HECHA_A_MANO'

export interface DevolucionParte {
  id: number
  ventaNumeroTicket: number
  medio: string
  cuentaNombre: string
  montoCentavos: number
  estado: EstadoDevolucionParte
}

interface DevolucionJSON {
  id: number
  venta_numero_ticket: number
  medio: string
  cuenta_nombre: string
  monto_centavos: number
  estado: EstadoDevolucionParte
}

const RUTA = '/api/caja/devoluciones-tramo'

const deJSON = (d: DevolucionJSON): DevolucionParte => ({
  id: d.id,
  ventaNumeroTicket: d.venta_numero_ticket,
  medio: d.medio,
  cuentaNombre: d.cuenta_nombre,
  montoCentavos: d.monto_centavos,
  estado: d.estado,
})

/** Las que todavía esperan algo (la plata no volvió del todo). */
export const sinResolver = (l: readonly DevolucionParte[]): DevolucionParte[] => l.filter((d) => d.estado === 'PENDIENTE' || d.estado === 'A_MANO')

export function crearClienteDevolucionPartes(api: Api) {
  return {
    /** `pin` vacío solo con el Dueño verificado. Repetirlo no devuelve dos veces. */
    async devolver(ventaId: number, pin: string): Promise<DevolucionParte[]> {
      const r = await api.pedir<{ devoluciones: DevolucionJSON[] }>('POST', '/api/caja/ticket/cobro-partes/devolver', { venta_id: ventaId, pin })
      return r.devoluciones.map(deJSON)
    },
    async pendientes(): Promise<DevolucionParte[]> {
      const r = await api.pedir<{ devoluciones: DevolucionJSON[] | null }>('GET', RUTA)
      return (r.devoluciones ?? []).map(deJSON)
    },
    async reintentar(id: number): Promise<DevolucionParte> {
      return deJSON(await api.pedir<DevolucionJSON>('POST', `${RUTA}/${id}/reintentar`))
    },
    /** «Confirmé en Mercado Pago que no salió»: el backend consulta antes; queda devuelta o a mano (PIN del Dueño). */
    async noSalio(id: number, pin: string): Promise<DevolucionParte> {
      return deJSON(await api.pedir<DevolucionJSON>('POST', `${RUTA}/${id}/no-salio`, { pin }))
    },
    async hecha(id: number): Promise<DevolucionParte> {
      return deJSON(await api.pedir<DevolucionJSON>('POST', `${RUTA}/${id}/hecha`))
    },
  }
}
