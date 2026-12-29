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
