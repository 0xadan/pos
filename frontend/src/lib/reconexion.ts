// Espera creciente para reconectar el WebSocket (S5 / 10.1, hueco 10).
// Lógica pura, sin temporizadores: 0,5 s → duplica → tope 30 s, con una
// variación hacia abajo de hasta el 20 % para no reconectar todos a la vez.
// T-PC1-08 (a).

export const ESPERA_BASE_MS = 500
export const ESPERA_TOPE_MS = 30_000
export const VARIACION = 0.2

export interface Espera {
  siguiente(): number
  reiniciar(): void
}

export function crearEspera(op: { base?: number; tope?: number; aleatorio?: () => number } = {}): Espera {
  const base = op.base ?? ESPERA_BASE_MS
  const tope = op.tope ?? ESPERA_TOPE_MS
  const aleatorio = op.aleatorio ?? Math.random
  let nominal = Math.min(base, tope)
  return {
    siguiente() {
      const actual = nominal
      // Duplica hasta el tope; no sigue creciendo (sin desbordes).
      nominal = Math.min(nominal * 2, tope)
      return Math.round(actual * (1 - VARIACION + VARIACION * aleatorio()))
    },
    reiniciar() {
      nominal = Math.min(base, tope)
    },
  }
}
