// Detección del lector de códigos por velocidad (RN-15, 10.5, hueco 9): una
// lectura es una ráfaga de ≥ 4 caracteres a MENOS de lector_umbral_ms entre
// sí, terminada en Enter (también a menos del umbral). Decide en el mismo
// keydown: no demora ninguna tecla (RNF-01). Protección para códigos con
// letras (Parada 1): un carácter a menos del umbral del anterior sale como
// 'rafaga' y la caja no lo ejecuta como comando. Tiempos inyectados
// (event.timeStamp). Pura, sin DOM. T-PC1-11.

export const LARGO_MINIMO_LECTURA = 4
/** lector_umbral_ms por defecto (10.5), mientras el mapa no cargó. */
export const UMBRAL_POR_DEFECTO_MS = 50

export interface TeclaLector {
  key: string
  altKey: boolean
  ctrlKey: boolean
  metaKey: boolean
  shiftKey: boolean
  repeat: boolean
  /** ms (KeyboardEvent.timeStamp). */
  timeStamp: number
}

export type ResultadoLector =
  | { tipo: 'inicio' }
  | { tipo: 'rafaga' }
  | { tipo: 'lectura'; codigo: string }
  | { tipo: 'nada' }

export class DetectorLector {
  private readonly umbralMs: number
  private readonly minimo: number
  private buffer = ''
  private ultimo: number | null = null

  constructor(op: { umbralMs: number; minimo?: number }) {
    this.umbralMs = op.umbralMs
    this.minimo = op.minimo ?? LARGO_MINIMO_LECTURA
  }

  reiniciar(): void {
    this.buffer = ''
    this.ultimo = null
  }

  private cerca(t: number): boolean {
    return this.ultimo !== null && t - this.ultimo < this.umbralMs
  }

  procesar(t: TeclaLector): ResultadoLector {
    const conMods = t.ctrlKey || t.altKey || t.metaKey
    if (t.key === 'Shift' && !conMods && !t.repeat) return { tipo: 'nada' }

    if (t.key.length === 1 && !conMods && !t.repeat) {
      if (this.cerca(t.timeStamp)) {
        this.buffer += t.key
        this.ultimo = t.timeStamp
        return { tipo: 'rafaga' }
      }
      this.buffer = t.key
      this.ultimo = t.timeStamp
      return { tipo: 'inicio' }
    }

    if (t.key === 'Enter' && !conMods && !t.repeat && this.cerca(t.timeStamp) && this.buffer.length >= this.minimo) {
      const codigo = this.buffer
      this.reiniciar()
      return { tipo: 'lectura', codigo }
    }

    this.reiniciar()
    return { tipo: 'nada' }
  }
}
