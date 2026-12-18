// Selección de ofertas para imprimir carteles juntos (RF-16, T-PC5-03 tanda 3; lienzo OfertasSeleccion).
// Puro, sin DOM ni plata. El lote del backend admite de 1 a 20 ofertas (`GET /api/ofertas/carteles?ids=`).

export const TOPE_ELEGIDAS = 20

/** Agrega o saca un id; con el tope lleno no agrega (devuelve la misma lista). */
export function alternar(elegidas: readonly number[], id: number): number[] {
  if (elegidas.includes(id)) return elegidas.filter((x) => x !== id)
  if (elegidas.length >= TOPE_ELEGIDAS) return [...elegidas]
  return [...elegidas, id]
}

/** Deja solo las que siguen en la lista (después de recargar). */
export function conservar(elegidas: readonly number[], existentes: readonly number[]): number[] {
  return elegidas.filter((id) => existentes.includes(id))
}

export function textoElegidas(n: number): string {
  return n === 1 ? '1 elegida' : `${n} elegidas`
}

/** Los mismos ids en el orden en que se ven en la lista. */
export function enOrdenDeLista(elegidas: readonly number[], visibles: readonly number[]): number[] {
  return visibles.filter((id) => elegidas.includes(id))
}
