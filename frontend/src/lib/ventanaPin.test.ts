// RN-21, RF-39. T-DIS-04 tanda 0 (decisión 3; ADR 0006): ventanita del PIN del Dueño. El PIN admite de 4 a 8
// dígitos; nada se envía solo al llegar a 4. Teclado 1 2 3 / 4 5 6 / 7 8 9 / (vacía) 0 ⌫.
import { describe, expect, it } from 'vitest'
import { TECLAS_PIN } from './tecladoNumerico'
import { aplicarTeclaPin, errorPinDe, esErrorDePin, PIN_MAX, PIN_MIN, pinDesdeTexto, pinListo, puntosPin } from './ventanaPin'

describe('TECLAS_PIN', () => {
  it('orden del lienzo, con la tecla vacía', () => {
    expect([...TECLAS_PIN]).toEqual(['1', '2', '3', '4', '5', '6', '7', '8', '9', '', '0', '⌫'])
  })
})

describe('aplicarTeclaPin', () => {
  it('suma dígitos y borra el último', () => {
    let p = ''
    for (const t of ['7', '3', '9', '1'] as const) p = aplicarTeclaPin(p, t)
    expect(p).toBe('7391')
    expect(aplicarTeclaPin(p, '⌫')).toBe('739')
    expect(aplicarTeclaPin('', '⌫')).toBe('')
  })
  it('la tecla vacía no hace nada', () => {
    expect(aplicarTeclaPin('12', '')).toBe('12')
  })
  it('no pasa de 8 dígitos', () => {
    expect(aplicarTeclaPin('12345678', '9')).toBe('12345678')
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

describe('puntosPin', () => {
  it('cuatro de guía que se extienden hasta 8, sin revelar más que lo escrito', () => {
    expect(puntosPin('')).toEqual([false, false, false, false])
    expect(puntosPin('12')).toEqual([true, true, false, false])
    expect(puntosPin('1234')).toEqual([true, true, true, true])
    expect(puntosPin('123456')).toEqual([true, true, true, true, true, true])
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
