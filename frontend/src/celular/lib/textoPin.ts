// Lo que se dice cuando el PIN no entra (láminas «¿Quién sos?» y «Poné tu PIN de nuevo»).
import { ErrorApi } from '../../lib/api'

export function textoPin(e: unknown): string {
  if (!(e instanceof ErrorApi)) return 'Algo falló. Probá de nuevo.'
  if (e.codigo === 'sin_conexion') return 'No se pudo conectar con el local. Probá de nuevo.'
  const quedan = e.detalle.intentos_restantes
  if (e.codigo === 'pin_incorrecto' && typeof quedan === 'number' && quedan > 0) {
    return `Ese PIN no es. ${quedan === 1 ? 'Te queda 1 intento' : `Te quedan ${quedan} intentos`}.`
  }
  return e.message
}

/** El PIN del Dueño que no es (lámina 04e). Cualquier otro rechazo, como lo dice el servidor. */
export function textoPinDueno(e: ErrorApi): string {
  if (e.codigo !== 'pin_incorrecto') return e.message
  const quedan = e.detalle.intentos_restantes
  if (typeof quedan !== 'number' || quedan <= 0) return 'Ese PIN no es.'
  return `Ese PIN no es. ${quedan === 1 ? 'Queda 1 intento' : `Quedan ${quedan} intentos`}.`
}
