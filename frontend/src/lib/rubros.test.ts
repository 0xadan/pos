import { describe, expect, it } from 'vitest'
import { normalizarNombre } from './rubros'

describe('normalizarNombre', () => {
  it('ignora acentos, mayúsculas y espacios de los bordes', () => {
    expect(normalizarNombre('  Fiambrería ')).toBe('fiambreria')
    expect(normalizarNombre('LÁCTEOS')).toBe('lacteos')
    expect(normalizarNombre('')).toBe('')
  })
})
