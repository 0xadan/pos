/** Estado de la casilla «Elegir todas» de una tabla: cuenta solo las filas que se pueden marcar. */
export function casillaTodas(marcadas: number, marcables: number): { checked: boolean; indeterminate: boolean; disabled: boolean } {
  return { checked: marcables > 0 && marcadas >= marcables, indeterminate: marcadas > 0 && marcadas < marcables, disabled: marcables === 0 }
}
