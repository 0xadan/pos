// Tabla de recargos por cuotas del Dueño (T-NUE-15, RF-53). Con tabla cargada el recargo sale de acá y el backend
// rechaza otro (`recargo_distinto`); sin tabla se escribe a mano. Puntos básicos enteros.
import type { Api } from './api'

export interface RecargoCuotas {
  cuotas: number
  recargoPb: number
}

export async function cargarRecargosCuotas(api: Api): Promise<RecargoCuotas[]> {
  const r = await api.pedir<{ configurado?: boolean; cuotas?: Array<{ cuotas: number; recargo_pb: number }> }>(
    'GET',
    '/api/caja/recargos-cuotas',
  )
  return r.configurado === true ? (r.cuotas ?? []).map((c) => ({ cuotas: c.cuotas, recargoPb: c.recargo_pb })) : []
}

/** Puntos básicos como se escriben en el campo «Recargo (%)»: 1200 es «12», 1250 es «12,5». */
export function porcentajeDePb(pb: number): string {
  const resto = pb % 100
  const entero = String((pb - resto) / 100)
  return resto === 0 ? entero : `${entero},${String(resto).padStart(2, '0').replace(/0$/, '')}`
}
