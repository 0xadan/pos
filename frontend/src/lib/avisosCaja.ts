// Prioridad de la banda única de avisos de la caja (T-DIS-02, tanda 3). Función pura: sin DOM ni stores.
// Un aviso de QR es plata cobrada sin ticket: nunca queda tapado. De mayor a menor: QR > pago QR de una deuda > error de código > transferencia de un ticket sin cobrar > impresora > transferencia de una cuenta > cuotas distintas con el Point > tope > reimpresión > informativos > nota del turno (T-PC4-08, RF-91) > conviene un retiro (RF-20).
export type TipoAviso = 'qr' | 'cuentaQR' | 'codigo' | 'ticket' | 'impresora' | 'cuenta' | 'cuotas' | 'tope' | 'reimpresion' | 'informativo' | 'nota' | 'retiro'

export const PRIORIDAD_AVISOS: readonly TipoAviso[] = ['qr', 'cuentaQR', 'codigo', 'ticket', 'impresora', 'cuenta', 'cuotas', 'tope', 'reimpresion', 'informativo', 'nota', 'retiro']

/** 0 es la prioridad más alta. */
export function prioridadAviso(tipo: TipoAviso): number {
  return PRIORIDAD_AVISOS.indexOf(tipo)
}

/** Ordena por prioridad; estable y sin mutar la entrada. */
export function ordenarAvisos<T extends { tipo: TipoAviso }>(avisos: readonly T[]): T[] {
  return avisos
    .map((a, i) => ({ a, i }))
    .sort((x, y) => prioridadAviso(x.a.tipo) - prioridadAviso(y.a.tipo) || x.i - y.i)
    .map((x) => x.a)
}

/** El aviso que muestra la banda, o null si no hay ninguno. */
export function avisoPrioritario<T extends { tipo: TipoAviso }>(avisos: readonly T[]): T | null {
  return ordenarAvisos(avisos)[0] ?? null
}

/** Cuántos avisos quedan ocultos por prioridad (todos menos el que muestra la banda). */
export function avisosOcultos(avisos: readonly { tipo: TipoAviso }[]): number {
  return Math.max(0, avisos.length - 1)
}
