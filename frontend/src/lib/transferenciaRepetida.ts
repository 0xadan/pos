// «¿Es la misma transferencia?» (RN-03, T-NUE-154): el backend frenó porque hay otro cobro por transferencia del mismo
// importe en la misma cuenta. Puro: lo usan la caja y el celular.
import { ErrorApi } from './api'
import { miles } from './dinero'

export const TRANSFERENCIA_REPETIDA = 'transferencia_repetida'

export interface TransferenciaParecida {
  /** Se manda de vuelta en `transferencias_vistas` si se dice que es otra. */
  clave: string
  /** null: el pago de una cuenta corriente. */
  numeroTicket: number | null
  creado: string
  aMano: boolean
}

/** Los cobros que muestra el aviso; null si el error es otro (o no dice cuáles: ahí no hay nada que elegir). */
export function parecidasDe(e: unknown): TransferenciaParecida[] | null {
  if (!(e instanceof ErrorApi) || e.codigo !== TRANSFERENCIA_REPETIDA || !Array.isArray(e.detalle.parecidas)) return null
  const lista = (e.detalle.parecidas as Record<string, unknown>[]).map((p) => ({
    clave: String(p.clave),
    numeroTicket: typeof p.numero_ticket === 'number' ? p.numero_ticket : null,
    creado: String(p.creado),
    aMano: p.a_mano === true,
  }))
  return lista.length === 0 ? null : lista
}

export const deQueEs = (p: TransferenciaParecida): string => (p.numeroTicket === null ? 'Pago de una cuenta' : `Venta ${miles(p.numeroTicket)}`)

/** «Ya hay un cobro por transferencia de» / «Ya hay 2 cobros por transferencia de»; sigue el importe. */
export const cuantasHay = (n: number): string => (n === 1 ? 'Ya hay un cobro por transferencia de' : `Ya hay ${n} cobros por transferencia de`)
