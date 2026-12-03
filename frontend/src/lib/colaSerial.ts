// Cola ordenada de trabajos asíncronos (hueco 11): las lecturas del lector
// que llegan mientras otra espera al backend se procesan en orden, de a una,
// sin perderse. Tope para no acumular sin límite. Un error no frena la cola.
// T-PC1-11.

export const TOPE_COLA = 20

export interface ColaSerial<T> {
  /** false (y no la agrega) si ya hay `tope` pendientes. */
  encolar(v: T): boolean
  /** En proceso + esperando. */
  readonly pendientes: number
  /** Se resuelve cuando no queda nada pendiente. */
  esperar(): Promise<void>
}

export function crearColaSerial<T>(procesar: (v: T) => Promise<unknown>, op: { tope?: number } = {}): ColaSerial<T> {
  const tope = op.tope ?? TOPE_COLA
  const espera: T[] = []
  let enProceso = false
  let vacia: Array<() => void> = []

  function avisarVacia(): void {
    const fs = vacia
    vacia = []
    for (const f of fs) f()
  }

  async function correr(): Promise<void> {
    while (espera.length > 0) {
      const v = espera[0]
      try {
        await procesar(v)
      } catch {
        // Un error no frena la cola: quien procesa muestra su propio aviso.
      }
      espera.shift()
    }
    enProceso = false
    avisarVacia()
  }

  return {
    encolar(v) {
      if (espera.length >= tope) return false
      espera.push(v)
      if (!enProceso) {
        enProceso = true
        void correr()
      }
      return true
    },
    get pendientes() {
      return espera.length
    },
    esperar() {
      if (espera.length === 0 && !enProceso) return Promise.resolve()
      return new Promise<void>((res) => vacia.push(res))
    },
  }
}
