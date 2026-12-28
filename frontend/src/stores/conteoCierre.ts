// Lo escrito en el Cierre Z sin cerrar (RF-20): conteo, nota y lotes, para salir a ver los tickets en espera o los cobros
// recibidos y volver sin contar otra vez. Vale solo para su turno y vive en memoria. No guarda la previa: al volver se
// arranca en el conteo y «Seguir» la pide de nuevo, porque el efectivo esperado puede haber cambiado (RN-22).
import type { EstadoLote } from '../lib/cierre'
import type { TextosConteo } from '../lib/conteoBilletes'

export interface BorradorCierre {
  soloTotal: boolean
  textos: TextosConteo
  textoTotal: string
  nota: string
  lotes: Record<string, EstadoLote>
  lotesAbiertos: Record<string, boolean>
}

export function crearConteoCierre() {
  let guardado: { turnoId: number; borrador: BorradorCierre } | null = null
  return {
    guardar(turnoId: number, borrador: BorradorCierre): void {
      guardado = { turnoId, borrador }
    },
    /** Lo guardado de ese turno; lo de otro turno se descarta. */
    recuperar(turnoId: number): BorradorCierre | null {
      if (guardado?.turnoId !== turnoId) guardado = null
      return guardado?.borrador ?? null
    },
    limpiar(): void {
      guardado = null
    },
  }
}

export const conteoCierre = crearConteoCierre()
