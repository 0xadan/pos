// Textos del arqueo (F2) y del Cierre Z en la pantalla (RF-20, RN-22, CP-45).
// Diferencia = contado − esperado: positivo «Sobrante», negativo «Faltante».
// La calcula el backend; acá solo se nombra. Puro, sin DOM ni red.
// Plan T-PC1-18, tanda 3.
import { formatearPantalla } from './dinero'

export type TipoDiferencia = 'sobrante' | 'faltante' | 'sin_diferencia'

export const TXT_CERRAR_CAJA = '¿Cerrar la caja? Después hay que abrirla con F.'
export const TXT_Z_CON_TICKET = 'Cobrá, cancelá o poné en espera el ticket antes de cerrar.'

function exigirCentavos(c: number): void {
  if (!Number.isSafeInteger(c)) throw new RangeError(`centavos no enteros: ${c}`)
}

export function tipoDiferencia(diferenciaCentavos: number): TipoDiferencia {
  exigirCentavos(diferenciaCentavos)
  if (diferenciaCentavos > 0) return 'sobrante'
  if (diferenciaCentavos < 0) return 'faltante'
  return 'sin_diferencia'
}

/** 'Faltante $200' | 'Sobrante $100' | 'Sin diferencia' (sin signo: lo dice la palabra). */
export function textoDiferencia(diferenciaCentavos: number): string {
  const tipo = tipoDiferencia(diferenciaCentavos)
  if (tipo === 'sin_diferencia') return 'Sin diferencia'
  const importe = formatearPantalla(Math.abs(diferenciaCentavos))
  return tipo === 'sobrante' ? `Sobrante ${importe}` : `Faltante ${importe}`
}

/** Aviso al cerrar con tickets en espera (CP-45); null si no hay. */
export function textoTicketsEnEspera(n: number): string | null {
  if (!Number.isSafeInteger(n) || n <= 0) return null
  if (n === 1) return 'Hay 1 ticket en espera. Pasa al turno siguiente.'
  return `Hay ${n} tickets en espera. Pasan al turno siguiente.`
}

/** Aviso del paso 2 del Z: los tickets en espera se cancelan al cerrar (T-NUE-20); null si no hay. */
export function textoTicketsACancelar(n: number): [string, string] | null {
  if (!Number.isSafeInteger(n) || n <= 0) return null
  return n === 1 ? ['Hay 1 ticket en espera.', 'Al cerrar se cancela.'] : [`Hay ${n} tickets en espera.`, 'Al cerrar se cancelan.']
}

/** Diferencia como el lienzo del Cierre del turno: 'Faltan $300' | 'Sobran $100' | 'Sin diferencia' (T-DIS-04). */
export function textoDiferenciaLienzo(diferenciaCentavos: number): string {
  const tipo = tipoDiferencia(diferenciaCentavos)
  if (tipo === 'sin_diferencia') return 'Sin diferencia'
  const importe = formatearPantalla(Math.abs(diferenciaCentavos))
  return tipo === 'sobrante' ? `Sobran ${importe}` : `Faltan ${importe}`
}

/** Egreso del cajón (retiros, pagos, gastos, devoluciones) como el lienzo: '−$5.000'; '$0' sin signo. */
export function importeEgreso(centavos: number): string {
  return centavos > 0 ? `−${formatearPantalla(centavos)}` : formatearPantalla(centavos)
}
