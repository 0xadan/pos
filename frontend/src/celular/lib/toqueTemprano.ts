// El segundo toque de un doble toque no puede caer en «Cobrar», que aparece donde estaba el botón anterior.
export const ESPERA_TOQUE_MS = 400

/** `use:sinToqueTemprano`: el botón no recibe toques apenas aparece; se ve igual. */
export function sinToqueTemprano(nodo: { style: { pointerEvents: string } }): { destroy(): void } {
  nodo.style.pointerEvents = 'none'
  const reloj = setTimeout(() => (nodo.style.pointerEvents = ''), ESPERA_TOQUE_MS)
  return { destroy: () => clearTimeout(reloj) }
}
