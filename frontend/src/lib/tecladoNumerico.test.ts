// RF-67, RF-06. // T-DIS-05 tanda 4: teclas del teclado numérico en pantalla → nuevo valor de «Recibido en efectivo».
import { describe, expect, it } from 'vitest'
import { aplicarTeclaNumerica, TECLAS_NUMERICAS } from './tecladoNumerico'
import { formatearEntrada } from './montoEntrada'

describe('aplicarTeclaNumerica', () => {
  it('tiene las 12 teclas del lienzo en su orden', () => {
    expect([...TECLAS_NUMERICAS]).toEqual(['7', '8', '9', '4', '5', '6', '1', '2', '3', '00', '0', '⌫'])
  })
  it('los dígitos se agregan al final', () => {
    expect(aplicarTeclaNumerica('', '2')).toBe('2')
    expect(aplicarTeclaNumerica('2', '5')).toBe('25')
    expect(aplicarTeclaNumerica('25', '0')).toBe('250')
  })
  it('«00» agrega dos ceros y arma «$25.000» con tres toques', () => {
    let v = aplicarTeclaNumerica('', '2')
    v = aplicarTeclaNumerica(v, '5')
    v = aplicarTeclaNumerica(v, '00')
    v = aplicarTeclaNumerica(v, '0')
    expect(v).toBe('25000')
    expect(formatearEntrada(v)).toBe('$25.000')
  })
  it('un cero solo no deja ceros a la izquierda', () => {
    expect(aplicarTeclaNumerica('', '0')).toBe('0')
    expect(aplicarTeclaNumerica('0', '0')).toBe('0')
    expect(aplicarTeclaNumerica('', '00')).toBe('0')
    expect(aplicarTeclaNumerica('0', '7')).toBe('7')
  })
  it('⌫ borra el último carácter, también la coma y los decimales', () => {
    expect(aplicarTeclaNumerica('25000', '⌫')).toBe('2500')
    expect(aplicarTeclaNumerica('5', '⌫')).toBe('')
    expect(aplicarTeclaNumerica('', '⌫')).toBe('')
    expect(aplicarTeclaNumerica('1250,5', '⌫')).toBe('1250,')
    expect(aplicarTeclaNumerica('1250,', '⌫')).toBe('1250')
  })
  it('después de la coma entran como mucho 2 decimales', () => {
    expect(aplicarTeclaNumerica('1250,5', '00')).toBe('1250,50')
    expect(aplicarTeclaNumerica('1250,50', '7')).toBe('1250,50')
  })
  it('el tope de dígitos de pesos se respeta', () => {
    expect(aplicarTeclaNumerica('123456789', '1')).toBe('123456789')
  })
})
