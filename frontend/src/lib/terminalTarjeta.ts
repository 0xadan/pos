// Tarjeta a mano (RF-53, RF-77; auditoría 2026-12-26, U-113): cada terminal a mano es una cuenta de cobro propia
// (ADR 0130). La última usada se recuerda solo en memoria, mientras dura la sesión de la caja.

export interface TerminalOfrecida {
  id: number
  /** Cobra con el Point: no es una terminal a mano. */
  conPoint: boolean
  /** false en las «solo Point». */
  admiteAMano: boolean
  /** El CUIT que factura lo que cobra esta cuenta (RN-16). */
  cuit: string
}

let ultima: number | null = null

export function recordarTerminalAMano(cuentaId: number): void {
  ultima = cuentaId
}

export function olvidarTerminalAMano(): void {
  ultima = null
}

const aMano = (t: TerminalOfrecida): boolean => !t.conPoint && t.admiteAMano
const delCuit = (cuit: string | null) => (t: TerminalOfrecida): boolean => cuit === null || t.cuit === cuit

/** La última terminal a mano usada, si se ofrece y es de ese CUIT (null: cualquiera). La propuesta nunca cambia de CUIT sola (RN-16). */
export function ultimaTerminalAMano(ofrecidas: readonly TerminalOfrecida[], cuit: string | null): number | null {
  return ofrecidas.find((t) => t.id === ultima && aMano(t) && delCuit(cuit)(t))?.id ?? null
}

/**
 * Qué cuenta proponer al cargar a mano, siempre del mismo CUIT que la que estaba: la última usada; si no, la que estaba si
 * ya es una terminal a mano; si no, la primera. Sin ninguna de ese CUIT, queda la que estaba.
 */
export function terminalAMano(actualId: number | null, ofrecidas: readonly TerminalOfrecida[]): number | null {
  const cuit = ofrecidas.find((t) => t.id === actualId)?.cuit ?? null
  const actual = ofrecidas.find((t) => t.id === actualId && aMano(t))
  return ultimaTerminalAMano(ofrecidas, cuit) ?? actual?.id ?? ofrecidas.find((t) => aMano(t) && delCuit(cuit)(t))?.id ?? actualId
}
