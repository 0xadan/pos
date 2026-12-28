import type { Resumen } from '../../../lib/importadorApi'

export interface ResumenGuardado {
  resultado: Resumen
  saltear: boolean
}

/** El resumen de la importación, mientras el programa siga abierto. */
export const memoria: {
  /** Lo que el importador muestra al abrirse: se usa una vez (al volver de una ficha o desde los primeros pasos). */
  resumen: ResumenGuardado | null
  /** La última que trajo productos: la misma que cuentan los primeros pasos. */
  ultima: ResumenGuardado | null
} = { resumen: null, ultima: null }
