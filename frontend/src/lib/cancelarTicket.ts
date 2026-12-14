// Motivo de «¿Cancelar el ticket?» (T-DIS-04, carril A; lienzo Cancelar, decisión 9; HU-17, RN-21). Puro.
// Píldoras sin ninguna elegida al abrir; «Otro» pide escribir el motivo (obligatorio, 1–500 caracteres). Lo que
// se manda al backend es el texto de la píldora o lo escrito: `motivo_cancelacion` sigue siendo texto.
import { formatearPantalla } from './dinero'

export const MOTIVOS_CANCELAR = [
  { id: 'no_lo_lleva', nombre: 'El cliente no lo lleva' },
  { id: 'error_carga', nombre: 'Error de carga' },
  { id: 'otro', nombre: 'Otro' },
] as const
export type MotivoCancelar = (typeof MOTIVOS_CANCELAR)[number]['id']

export const MAX_MOTIVO_CANCELAR = 500

/** Motivo a mandar, o el error para mostrar. */
export function motivoCancelacion(elegido: MotivoCancelar | null, texto: string): { motivo: string } | { error: string } {
  if (elegido === null) return { error: 'Elegí por qué se cancela.' }
  if (elegido !== 'otro') return { motivo: MOTIVOS_CANCELAR.find((m) => m.id === elegido)!.nombre }
  const limpio = texto.trim()
  if (limpio === '') return { error: 'Escribí el motivo.' }
  if ([...limpio].length > MAX_MOTIVO_CANCELAR) return { error: 'El motivo no puede superar 500 caracteres.' }
  return { motivo: limpio }
}

/** «Se borran los 9 artículos ($23.200).» / «Se borra el artículo ($1.500).» */
export function fraseCancelar(articulos: number, totalCentavos: number): string {
  const total = formatearPantalla(totalCentavos)
  return articulos === 1 ? `Se borra el artículo (${total}).` : `Se borran los ${articulos} artículos (${total}).`
}
