// Funciones que el lienzo 64be dibuja en la zona Gestión y que el backend todavía no tiene (decisión del Dueño,
// 2026-12-20): el frontend está completo y cada llamada devuelve el error «Todavía no está disponible.» sin tocar la
// red. Cada una está explicada (artboard, endpoint propuesto) en docs/tareas/BACKEND-PENDIENTE.md.
import { ErrorApi } from './api'
import { MENSAJE_PENDIENTE_BACKEND } from './pendienteBackend'

function noDisponible(): never {
  throw new ErrorApi('no_disponible', MENSAJE_PENDIENTE_BACKEND, 501)
}

/** Texto de un error de estas llamadas (el aviso ámbar de la pantalla). */
export function mensajeNoDisponible(e: unknown): string {
  return e instanceof ErrorApi ? e.message : MENSAJE_PENDIENTE_BACKEND
}

export interface HoraPico {
  /** Hora de inicio y de fin, 0 a 24 (18 y 20 = «de 18 a 20 h»). */
  desdeHora: number
  hastaHora: number
  /** Parte de las ventas del período en esa franja, en puntos básicos (3100 = 31 %). */
  porcentajePb: number
}

/** «Hora pico: de 18 a 20 h · 31 % de las ventas» (GestInformesVentas). */
export async function horaPicoVentas(periodo: { desde: string; hasta: string }): Promise<HoraPico | null> {
  // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md): GET /api/informes/ventas/hora-pico
  void periodo
  return noDisponible()
}
