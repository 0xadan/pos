// Prioridad de la banda única de avisos de la caja (T-DIS-02, tanda 3). Función pura: sin DOM ni stores.
// De mayor a menor: error de código > impresora > QR > tope > reimpresión > informativos.
export type TipoAviso = 'codigo' | 'impresora' | 'qr' | 'tope' | 'reimpresion' | 'informativo'

export const PRIORIDAD_AVISOS: readonly TipoAviso[] = ['codigo', 'impresora', 'qr', 'tope', 'reimpresion', 'informativo']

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
