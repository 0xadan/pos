// RF-36: lógica de la nota de vencimiento de la ficha (contador «n / 120», validación, sin maxlength).
import { describe, expect, it } from 'vitest'
import {
  LIMITE_NOTA,
  MENSAJE_NOTA_LARGA,
  contadorNota,
  contarLetras,
  errorNota,
  hayCambioNota,
  normalizarNota,
} from './notaVencimiento'

describe('notaVencimiento (RF-36)', () => {
  it('el límite es 120', () => {
    expect(LIMITE_NOTA).toBe(120)
  })

  it('cuenta letras (no bytes): acentos y emoji cuentan una', () => {
    expect(contarLetras('Vence mañana')).toBe(12)
    expect(contarLetras('ñandú 🧀')).toBe(7)
    expect(contarLetras('')).toBe(0)
  })

  it('el contador dice «n / 120»', () => {
    expect(contadorNota('Vence 22/12, queda 1 pieza')).toBe('26 / 120')
    expect(contadorNota('')).toBe('0 / 120')
  })

  it('120 letras es válido y 121 da el mensaje del contrato', () => {
    expect(errorNota('a'.repeat(120))).toBeNull()
    expect(errorNota('a'.repeat(121))).toBe('La nota de vencimiento puede tener hasta 120 letras.')
    expect(MENSAJE_NOTA_LARGA).toBe('La nota de vencimiento puede tener hasta 120 letras.')
  })

  it('los espacios de las puntas no cuentan para el límite', () => {
    expect(errorNota('  ' + 'a'.repeat(120) + '  ')).toBeNull()
  })

  it('normalizar recorta y vacío es null (borrar)', () => {
    expect(normalizarNota('  Vence 20/1 ')).toBe('Vence 20/1')
    expect(normalizarNota('   ')).toBeNull()
    expect(normalizarNota('')).toBeNull()
  })

  it('hay cambio solo si la nota normalizada difiere de la guardada', () => {
    expect(hayCambioNota('Vence 20/1', 'Vence 20/1')).toBe(false)
    expect(hayCambioNota(' Vence 20/1 ', 'Vence 20/1')).toBe(false)
    expect(hayCambioNota('Vence 21/1', 'Vence 20/1')).toBe(true)
    expect(hayCambioNota('', null)).toBe(false)
    expect(hayCambioNota('algo', null)).toBe(true)
    expect(hayCambioNota('', 'algo')).toBe(true)
  })
})
