// T-NUE-161: cuándo el reintento repite la misma clave_solicitud (no entrega ni elige dos veces). RN-32, RN-21.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import { respuestaPerdida } from './sorteosDialogos'

describe('SorteoRev: se conserva la clave solo si no se sabe si el pedido llegó', () => {
  it.each([
    ['sin conexión', new ErrorApi('sin_conexion', 'x', 0, {}), true],
    ['error del servidor', new ErrorApi('otro', 'x', 500, {}), true],
    ['error interno', new ErrorApi('error_interno', 'x', 200, {}), true],
    ['fallo que no vino de la API', new TypeError('x'), true],
    ['PIN requerido', new ErrorApi('pin_requerido', 'x', 409, {}), false],
    ['PIN incorrecto', new ErrorApi('pin_incorrecto', 'x', 403, {}), false],
    ['rechazo de datos', new ErrorApi('datos_invalidos', 'x', 400, {}), false],
  ])('%s', (_caso, error, quiero) => {
    expect(respuestaPerdida(error)).toBe(quiero)
  })
})
