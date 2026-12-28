// Una lectura que se puede volver a pedir si no llegó (N-32): sin reintento solo ni temporizador, lo dispara quien la usa.
export function crearLecturaPendiente(leer: () => Promise<void>): { leer(): void; reintentarSiFalto(): void } {
  let leida = false
  let enVuelo = false
  function pedir(): void {
    enVuelo = true
    void leer()
      .then(() => (leida = true))
      .catch(() => {})
      .finally(() => (enVuelo = false))
  }
  return {
    leer: pedir,
    reintentarSiFalto(): void {
      if (!leida && !enVuelo) pedir()
    },
  }
}
