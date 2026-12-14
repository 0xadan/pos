// Teclado numérico en pantalla del cobro en efectivo (T-DIS-05, tanda 4): qué hace cada tecla sobre la
// entrada en pesos. Puro, sin DOM. Las teclas 0–9 y «00» agregan dígitos (con el tope de montoEntrada);
// la flecha borra el último carácter. Los decimales se escriben con el teclado físico.
import { entradaDesdeTexto } from './montoEntrada'

/** Orden del lienzo: 3 columnas, de arriba hacia abajo. */
export const TECLAS_NUMERICAS = ['7', '8', '9', '4', '5', '6', '1', '2', '3', '00', '0', '⌫'] as const
export type TeclaNumerica = (typeof TECLAS_NUMERICAS)[number]

/** Entrada nueva después de apretar `tecla`. */
export function aplicarTeclaNumerica(entrada: string, tecla: TeclaNumerica): string {
  if (tecla === '⌫') return entradaDesdeTexto(entrada.slice(0, -1))
  return entradaDesdeTexto(entrada + tecla)
}

/** Teclado del PIN del Dueño (T-DIS-04 tanda 0, lienzo PIN): otro orden, sin «00» y con una tecla vacía. */
export const TECLAS_PIN = ['1', '2', '3', '4', '5', '6', '7', '8', '9', '', '0', '⌫'] as const
export type TeclaPin = (typeof TECLAS_PIN)[number]
