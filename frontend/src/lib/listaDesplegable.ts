// Teclado de la lista desplegable (T-PC6-06): a qué opción va el cursor con cada tecla. Puro.
export type AccionLista =
  | { tipo: 'mover'; indice: number }
  | { tipo: 'elegir' }
  | { tipo: 'cerrar' }
  | { tipo: 'abrir' }
  | null

/**
 * `abierta`: la lista está desplegada. `activo`: opción resaltada (−1 = ninguna). `total`: cantidad de opciones.
 * Cerrada, las flechas, Enter y Espacio la abren; abierta, las flechas recorren (sin dar la vuelta), Inicio y Fin
 * saltan, Enter y Espacio eligen y Escape cierra.
 */
export function teclaLista(tecla: string, abierta: boolean, activo: number, total: number): AccionLista {
  if (total <= 0) return null
  if (!abierta) {
    return tecla === 'ArrowDown' || tecla === 'ArrowUp' || tecla === 'Enter' || tecla === ' ' ? { tipo: 'abrir' } : null
  }
  switch (tecla) {
    case 'ArrowDown':
      return { tipo: 'mover', indice: Math.min(total - 1, activo + 1) }
    case 'ArrowUp':
      return { tipo: 'mover', indice: Math.max(0, activo - 1) }
    case 'Home':
      return { tipo: 'mover', indice: 0 }
    case 'End':
      return { tipo: 'mover', indice: total - 1 }
    case 'Enter':
    case ' ':
      return activo >= 0 ? { tipo: 'elegir' } : { tipo: 'cerrar' }
    case 'Escape':
      return { tipo: 'cerrar' }
    default:
      return null
  }
}
