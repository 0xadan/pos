// Descarta respuestas viejas: cada pedido toma un número y solo el último sigue vigente.
// T-PC3-06 (revisión ronda 1): Imprimir y "No la quiere" nunca caen sobre otra venta.
export interface Vigencia {
  /** Abre un pedido nuevo e invalida los anteriores. */
  nueva(): number
  /** Invalida todo lo que esté en vuelo (por ejemplo, al desmontar). */
  invalidar(): void
  esVigente(token: number): boolean
}

export function crearVigencia(): Vigencia {
  let actual = 0
  return {
    nueva: () => ++actual,
    invalidar: () => {
      actual++
    },
    esVigente: (t) => t === actual,
  }
}
