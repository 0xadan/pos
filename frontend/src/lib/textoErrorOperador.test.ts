// RN-21, HU-03 (@PC-4), CP-20, T-PC4-02 tandas 2 y 4: textos de los errores del operador. `sin_permiso` y
// `nombre_repetido` usan el texto del DIBUJO (decisión 5 del Dueño delegado, 2026-12-17: se elige por código, el
// backend no se toca); el resto, el mensaje del contrato tal cual lo manda el backend.
//
// Contrato (frontend/src/lib/operador.ts):
//   export const TEXTO_SIN_PERMISO = 'Solo el Dueño puede hacer esto.'
//   export function textoErrorOperador(e: unknown): string
//   export function esSinPermiso(e: unknown): boolean        // ErrorApi 403 con codigo 'sin_permiso'
import { describe, expect, it } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import { TEXTO_SIN_PERMISO, esSinPermiso, textoErrorOperador } from './operador'

describe('textoErrorOperador', () => {
  it('sin_permiso y nombre_repetido: texto del dibujo, no el del backend', () => {
    expect(TEXTO_SIN_PERMISO).toBe('Solo el Dueño puede hacer esto.')
    expect(textoErrorOperador(new ErrorApi('sin_permiso', 'Esto lo puede hacer solo el Dueño.', 403))).toBe('Solo el Dueño puede hacer esto.')
    expect(textoErrorOperador(new ErrorApi('nombre_repetido', 'Ya hay un usuario activo con ese nombre.', 409))).toBe('Ya hay un cajero con ese nombre.')
  })
  it.each([
    ['pin_formato', 400, 'El PIN tiene que tener de 4 a 8 números.'],
    ['pin_formato', 400, 'El PIN del cajero tiene que tener de 4 a 8 números.'],
    ['nombre_invalido', 400, 'Escribí un nombre de 1 a 40 letras.'],
    ['no_existe', 404, 'Ese cajero no existe o ya está dado de baja.'],
    ['es_dueno', 409, 'Al Dueño no se lo da de baja.'],
    ['es_dueno', 409, 'El PIN del Dueño se cambia en Configuración.'],
    ['sin_permiso_costos', 403, 'Los costos y márgenes los carga solo el Dueño.'],
    ['pin_incorrecto', 403, 'PIN incorrecto.'],
    ['falta_dueno', 409, 'Primero configurá el PIN del Dueño.'],
  ])('%s (%i) muestra el mensaje del contrato', (codigo, estado, mensaje) => {
    expect(textoErrorOperador(new ErrorApi(codigo, mensaje, estado))).toBe(mensaje)
  })
  it('sin conexión y errores que no son de la API', () => {
    expect(textoErrorOperador(new ErrorApi('sin_conexion', 'x', 0))).toBe(MENSAJE_SIN_CONEXION)
    expect(textoErrorOperador(new Error('boom'))).toBe(MENSAJE_GENERICO)
    expect(textoErrorOperador(undefined)).toBe(MENSAJE_GENERICO)
  })
})

describe('esSinPermiso (aviso rojo de una línea en la caja, CajaSinPermiso)', () => {
  it('solo el 403 sin_permiso; sin_permiso_costos tiene su propia línea y un PIN malo también', () => {
    expect(esSinPermiso(new ErrorApi('sin_permiso', 'x', 403))).toBe(true)
    expect(esSinPermiso(new ErrorApi('sin_permiso_costos', 'x', 403))).toBe(false)
    expect(esSinPermiso(new ErrorApi('pin_incorrecto', 'x', 403))).toBe(false)
    expect(esSinPermiso(new Error('x'))).toBe(false)
  })
})
