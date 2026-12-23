// Datos del alta rápida que el lienzo CajaProductoNuevo (00f4) muestra y el backend todavía no recibe:
// el IVA del costo y el grupo de precio. El margen es solo una cuenta en pantalla.
import { ErrorPendienteBackend } from './pendienteBackend'

export interface ExtrasProductoRapido {
  /** IVA que se suma al costo, en puntos básicos (0 = incluido). */
  ivaPb: number
  /** Grupo de precio al que se suma el producto nuevo (RF-93); null = sin grupo. */
  grupoId: number | null
}

// PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md): POST /api/caja/ticket/producto-rapido con `iva_pb` y `grupo_precio_id`.
// Hasta que el endpoint los reciba, crear con IVA o grupo avisa y no manda nada.
export async function enviarExtrasProductoRapido(_extras: ExtrasProductoRapido): Promise<void> {
  throw new ErrorPendienteBackend()
}
