// RNF-04 (seguridad local) y revisión ronda 1, ítem 1: el proxy de Vite de make dev no
// tiene que anular ProtegerOrigen (ADR 0003/0010). Solo reescribe Origin si
// falta o es exactamente http://127.0.0.1:5173. T-PC1-08.
import { describe, expect, it } from 'vitest'
import { ORIGEN_BACKEND, ORIGEN_VITE, ajustarOrigen, origenParaBackend } from './proxyOrigen'

function saliente(inicial?: string) {
  const cab: Record<string, string> = inicial === undefined ? {} : { origin: inicial }
  return { cab, setHeader: (n: string, v: string) => void (cab[n.toLowerCase()] = v) }
}

describe('proxyOrigen: origenParaBackend', () => {
  it('sin Origin: pone el del backend', () => {
    expect(origenParaBackend(undefined)).toBe(ORIGEN_BACKEND)
  })

  it('Origin exacto de Vite: pone el del backend', () => {
    expect(origenParaBackend(ORIGEN_VITE)).toBe(ORIGEN_BACKEND)
  })

  it.each([
    'http://evil',
    'http://evil.example:5173',
    'http://localhost:5173',
    'http://127.0.0.1:5173/',
    'http://127.0.0.1:51730',
    'https://127.0.0.1:5173',
    'HTTP://127.0.0.1:5173',
    'null',
    '',
  ])('Origin ajeno %j: se deja (el backend responde 403)', (o) => {
    expect(origenParaBackend(o)).toBeNull()
  })

  it('Origin repetido: se deja', () => {
    expect(origenParaBackend([ORIGEN_VITE, 'http://evil'])).toBeNull()
  })
})

describe('proxyOrigen: ajustarOrigen', () => {
  it('Origin http://evil queda intacto', () => {
    const s = saliente('http://evil')
    ajustarOrigen(s, { headers: { origin: 'http://evil' } })
    expect(s.cab.origin).toBe('http://evil')
  })

  it('Origin de Vite se reescribe al del backend', () => {
    const s = saliente(ORIGEN_VITE)
    ajustarOrigen(s, { headers: { origin: ORIGEN_VITE } })
    expect(s.cab.origin).toBe(ORIGEN_BACKEND)
  })

  it('sin Origin se agrega el del backend', () => {
    const s = saliente()
    ajustarOrigen(s, { headers: {} })
    expect(s.cab.origin).toBe(ORIGEN_BACKEND)
  })
})
