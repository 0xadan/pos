// RN-21, RF-39. T-DIS-04 tanda 0 (decisión 3; ADR 0006): ventanita del PIN del Dueño. El PIN admite de 4 a 8
// dígitos; nada se envía solo al llegar a 4. Teclado 1 2 3 / 4 5 6 / 7 8 9 / (vacía) 0 ⌫.
import { describe, expect, it } from 'vitest'
import { errorPinDe, esErrorDePin, PIN_MAX, PIN_MIN, pinDesdeTexto, pinListo } from './ventanaPin'

describe('aplicarTeclaPin', () => {
  it('no pasa de 8 dígitos', () => {
    expect(PIN_MIN).toBe(4)
    expect(PIN_MAX).toBe(8)
  })
})

describe('pinDesdeTexto', () => {
  it('deja solo dígitos y corta en 8 (teclado físico o pegado)', () => {
    expect(pinDesdeTexto('12a3')).toBe('123')
    expect(pinDesdeTexto('1234567890')).toBe('12345678')
    expect(pinDesdeTexto('')).toBe('')
  })
})

describe('pinListo', () => {
  it.each([
    ['', false],
    ['123', false],
    ['1234', true],
    ['12345678', true],
    ['123456789', false],
    ['12a4', false],
  ])('%s → %s', (pin, listo) => {
    expect(pinListo(pin)).toBe(listo)
  })
})

describe('esErrorDePin', () => {
  it('errores que dejan la ventanita abierta', () => {
    for (const c of ['pin_incorrecto', 'pin_requerido', 'pin_formato', 'pin_bloqueado']) expect(esErrorDePin(c)).toBe(true)
    for (const c of ['sin_conexion', 'datos_invalidos', 'sin_turno', '']) expect(esErrorDePin(c)).toBe(false)
  })
})

// Revisión F4 (seguridad, RN-21): pin_bloqueado deshabilita «Aceptar» y el teclado de la ventanita.
describe('errorPinDe', () => {
  it('marca bloqueado solo con pin_bloqueado', () => {
    expect(errorPinDe('pin_bloqueado', 'Bloqueado.')).toEqual({ errorPin: 'Bloqueado.', bloqueado: true })
    for (const c of ['pin_incorrecto', 'pin_requerido', 'pin_formato']) expect(errorPinDe(c, 'No.')).toEqual({ errorPin: 'No.' })
  })
})
