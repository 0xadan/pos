// Lo que miran «Esperando…» y «Se cortó la conexión»: lo cumplen la venta y el cobro de una deuda.
import type { CobroQR } from '../../lib/cobroQR'
import type { Cuenta } from './cuentasCelular'
import type { Medio } from './ventaPendiente'

export interface Intento {
  medio: Medio
  totalCentavos: number
  /** Milisegundos; solo si el cobro salió de esta pantalla. */
  hora: number | null
  cuentaId?: number
}

export interface Cortado {
  readonly fase: string
  readonly tarde: boolean
  readonly intento: Intento | null
  readonly ocupado: boolean
  comprobar(): Promise<void>
  seguir(): void
}

export interface Esperado {
  readonly fase: string
  readonly cobro: CobroQR | null
  readonly intento: Intento | null
  readonly cuentas: Cuenta[]
  elegida: number | null
  readonly ocupado: boolean
  readonly error: string | null
  revisar(): Promise<void>
  cancelarCobro(): Promise<void>
  confirmar(): Promise<unknown>
  abrirAMano(cuentaId: number): void
}
