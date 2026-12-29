// RF-26: la app se bloquea a los 15 minutos sin tocarla. El celular frena los temporizadores de una app en segundo
// plano: al volver se mira la hora.
export const LIMITE_MS = 15 * 60_000

export function crearInactividad(op: { objetivo: EventTarget; alVencer: () => void }) {
  let ultimo = 0
  let temporizador: ReturnType<typeof setTimeout> | null = null
  let activo = false

  function parar(): void {
    if (temporizador !== null) clearTimeout(temporizador)
    temporizador = null
  }

  function programar(): void {
    parar()
    temporizador = setTimeout(revisar, ultimo + LIMITE_MS - Date.now())
  }

  function revisar(): void {
    if (!activo) return
    if (Date.now() - ultimo < LIMITE_MS) return programar()
    detener()
    op.alVencer()
  }

  // Un toque pasado el límite (temporizador frenado) bloquea; no arranca la cuenta de nuevo.
  function uso(): void {
    if (!activo) return
    if (Date.now() - ultimo >= LIMITE_MS) return revisar()
    ultimo = Date.now()
    programar()
  }

  function detener(): void {
    activo = false
    parar()
    op.objetivo.removeEventListener('pointerdown', uso, true)
    op.objetivo.removeEventListener('keydown', uso, true)
    op.objetivo.removeEventListener('visibilitychange', revisar)
  }

  return {
    empezar(): void {
      activo = true
      ultimo = Date.now()
      op.objetivo.addEventListener('pointerdown', uso, true)
      op.objetivo.addEventListener('keydown', uso, true)
      op.objetivo.addEventListener('visibilitychange', revisar)
      programar()
    },
    detener,
  }
}
