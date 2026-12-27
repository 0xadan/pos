// Teclas de una lista de resultados bajo un buscador (U-066, RN-15): ↑ y ↓ recorren, Enter elige el marcado. La lectura
// del lector no llega acá: su oyente corta el Enter antes (teclado/lectorDom).
export type AccionLista = { tipo: 'mover'; indice: number } | { tipo: 'elegir'; indice: number } | null

export function teclaEnLista(ev: { key: string; repeat: boolean }, activo: number, cantidad: number): AccionLista {
  if (cantidad <= 0) return null
  if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') return { tipo: 'mover', indice: (activo + (ev.key === 'ArrowDown' ? 1 : cantidad - 1)) % cantidad }
  if (ev.key === 'Enter' && !ev.repeat) return { tipo: 'elegir', indice: Math.min(activo, cantidad - 1) }
  return null
}
