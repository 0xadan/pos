// Quitar una fila entera del ticket repitiendo «suprimir» (una unidad por vez). T-DIS-02, F4 ronda 1.
// Lógica pura: espera que termine cada envío en vuelo (con tope) antes de cada vuelta y avisa si la fila sigue.

export const MAX_SUPR_POR_FILA = 200
export const TOPE_ESPERA_ENVIO_MS = 3000
export const PASO_ESPERA_MS = 10
export const TXT_NO_SE_PUDO_QUITAR = 'No se pudo quitar el producto. Probá de nuevo.'

export interface DepsQuitarFila {
  sigueFila(): boolean
  enviando(): boolean
  hayError(): boolean
  suprimir(): Promise<void>
  pausa(ms: number): Promise<void>
}

/** true si la fila ya no está al terminar; false si hubo error, se superó el tope de vueltas o la espera. */
export async function quitarFilaCompleta(d: DepsQuitarFila): Promise<boolean> {
  for (let n = 0; n < MAX_SUPR_POR_FILA; n++) {
    let esperado = 0
    while (d.enviando()) {
      if (esperado >= TOPE_ESPERA_ENVIO_MS) return !d.sigueFila()
      await d.pausa(PASO_ESPERA_MS)
      esperado += PASO_ESPERA_MS
    }
    if (!d.sigueFila()) return true
    await d.suprimir()
    if (d.hayError()) return false
  }
  return !d.sigueFila()
}
