// RNF-03 (sin internet la interfaz sigue andando contra el backend local), S5 / 10.1 (WebSocket con reconexión) y hueco 10 (indicador "Sin conexión…
// Reintentando"): espera creciente pura, sin temporizadores. Plan T-PC1-08 (a),
// "Frontend": 0,5 s → duplica → tope 30 s, con variación; reiniciar() vuelve a
// 0,5 s. T-PC1-08 (a).
//
// Contrato que asumen estas pruebas (frontend/src/lib/reconexion.ts):
//
//   export const ESPERA_BASE_MS = 500
//   export const ESPERA_TOPE_MS = 30_000
//   export const VARIACION = 0.2
//   export interface Espera { siguiente(): number; reiniciar(): void }
//   // nominal = min(base · 2^n, tope); espera = round(nominal · (1 − VARIACION + VARIACION · aleatorio()))
//   // → siempre entre 0,8·nominal y nominal (nunca pasa el tope).
//   export function crearEspera(op?: { base?: number; tope?: number; aleatorio?: () => number }): Espera
import { describe, expect, it } from 'vitest'
import { ESPERA_BASE_MS, ESPERA_TOPE_MS, VARIACION, crearEspera } from './reconexion'

const nominales = [500, 1000, 2000, 4000, 8000, 16000, 30000, 30000, 30000]

describe('reconexion: espera creciente con tope', () => {
  it('valores del plan', () => {
    expect(ESPERA_BASE_MS).toBe(500)
    expect(ESPERA_TOPE_MS).toBe(30_000)
    expect(VARIACION).toBe(0.2)
  })

  it('con aleatorio = 1 (borde alto) da la serie nominal: 0,5 s, duplica, tope 30 s', () => {
    const e = crearEspera({ aleatorio: () => 1 })
    expect(nominales.map(() => e.siguiente())).toEqual(nominales)
  })

  it('con aleatorio = 0 (borde bajo) da el 80 % de cada paso', () => {
    const e = crearEspera({ aleatorio: () => 0 })
    expect(nominales.map(() => e.siguiente())).toEqual(nominales.map((n) => n * 0.8))
  })

  it('con aleatorio intermedio queda dentro del rango, entero y sin pasar el tope', () => {
    const valores = [0.5, 0.999, 0.001, 0.25]
    let i = 0
    const e = crearEspera({ aleatorio: () => valores[i++ % valores.length] })
    for (const n of [...nominales, 30000, 30000]) {
      const v = e.siguiente()
      expect(Number.isInteger(v)).toBe(true)
      expect(v).toBeGreaterThanOrEqual(n * 0.8)
      expect(v).toBeLessThanOrEqual(n)
      expect(v).toBeLessThanOrEqual(ESPERA_TOPE_MS)
    }
  })

  it('reiniciar() vuelve a 0,5 s', () => {
    const e = crearEspera({ aleatorio: () => 1 })
    for (let k = 0; k < 20; k++) e.siguiente()
    expect(e.siguiente()).toBe(30000)
    e.reiniciar()
    expect(e.siguiente()).toBe(500)
    expect(e.siguiente()).toBe(1000)
  })

  it('muchos reintentos no desbordan (sigue en el tope)', () => {
    const e = crearEspera({ aleatorio: () => 1 })
    let v = 0
    for (let k = 0; k < 2000; k++) v = e.siguiente()
    expect(v).toBe(30000)
  })

  it('sin opciones usa Math.random y queda en rango', () => {
    const e = crearEspera()
    const v = e.siguiente()
    expect(v).toBeGreaterThanOrEqual(400)
    expect(v).toBeLessThanOrEqual(500)
  })

  it('base y tope inyectables', () => {
    const e = crearEspera({ base: 10, tope: 35, aleatorio: () => 1 })
    expect([e.siguiente(), e.siguiente(), e.siguiente(), e.siguiente()]).toEqual([10, 20, 35, 35])
  })
})
