import { describe, expect, it } from 'vitest'
import { CLAVE_ULTIMA_GESTION, guardarUltimaGestion } from './ultimaGestion'

function memoria() {
  const m = new Map<string, string>()
  return { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) }
}

describe('última pantalla de Gestión (T-DIS-15)', () => {
  it('guarda solo pantallas de Gestión', () => {
    const a = memoria()
    guardarUltimaGestion('inicio', a)
    expect(a.getItem(CLAVE_ULTIMA_GESTION)).toBeNull()
    guardarUltimaGestion('ofertas', a)
    expect(a.getItem(CLAVE_ULTIMA_GESTION)).toBe('ofertas')
    guardarUltimaGestion('prueba-teclas', a)
    expect(a.getItem(CLAVE_ULTIMA_GESTION)).toBe('ofertas')
  })
})
