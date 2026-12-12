// T-PC3-09 tanda 3. RF-11, RF-70, RN-02, CP-09, @PC-3 HU-21 «Proyección de tope» y «Recordatorio».
//
// Exports esperados de lib/topeVista.ts (puro, sin DOM ni float):
//   type NivelTope = 'sin_tope' | 'normal' | 'amarilla' | 'roja' | 'superado'
//   type ProyeccionTope = { tipo: 'meses'; meses: number } | { tipo: 'sin_datos' | 'superado' | 'sin_tope' }
//   textoProyeccion(p: ProyeccionTope): string
//   claseNivelTope(n: NivelTope): string            // clases Tailwind; sin_tope = ámbar, superado = rojo
//   textoPorcentajePB(pb: number | null): string    // pb truncado a 2 decimales; null = «—»
//   textoRecordatorio(vence: string): string        // vence AAAA-MM-DD
//   claveDescarteRecordatorio(turnoId: number, vence: string): string
import { describe, expect, it } from 'vitest'
import {
  claseNivelTope,
  claveDescarteRecordatorio,
  textoPorcentajePB,
  textoProyeccion,
  textoRecordatorio,
  type NivelTope,
} from './topeVista'

// RF-70 HU-21 «Proyección de tope»: 60% del tope facturado, 8% por mes -> 5 meses.
describe('textoProyeccion (RF-70, HU-21)', () => {
  it('5 meses', () => {
    expect(textoProyeccion({ tipo: 'meses', meses: 5 })).toBe('A este ritmo llega al tope en 5 meses')
  })
  it('1 mes va en singular', () => {
    expect(textoProyeccion({ tipo: 'meses', meses: 1 })).toBe('A este ritmo llega al tope en 1 mes')
  })
  it('sin tope cargado', () => {
    expect(textoProyeccion({ tipo: 'sin_tope' })).toBe('Falta cargar el tope')
  })
  it('sin datos y superado', () => {
    expect(textoProyeccion({ tipo: 'sin_datos' })).toBe('Sin datos para proyectar')
    expect(textoProyeccion({ tipo: 'superado' })).toBe('Ya llegó al tope')
  })
})

// RF-11 CP-09: amarillo desde 80%, rojo desde 95%.
describe('claseNivelTope (RF-11, CP-09)', () => {
  it('cada nivel tiene su color y no se mezclan', () => {
    expect(claseNivelTope('amarilla')).toMatch(/yellow|amber/)
    expect(claseNivelTope('roja')).toMatch(/red/)
    expect(claseNivelTope('superado')).toMatch(/red/)
    expect(claseNivelTope('sin_tope')).toMatch(/amber/)
    expect(claseNivelTope('normal')).not.toMatch(/red|yellow|amber/)
    const todos: NivelTope[] = ['normal', 'amarilla', 'roja']
    expect(new Set(todos.map(claseNivelTope)).size).toBe(3)
  })
})

describe('textoPorcentajePB (RN-02: pb enteros, truncado)', () => {
  it.each([
    [8000, '80%'],
    [9500, '95%'],
    [7999, '79,99%'],
    [6050, '60,5%'],
    [10000, '100%'],
    [0, '0%'],
  ])('%i pb -> %s', (pb, esperado) => {
    expect(textoPorcentajePB(pb)).toBe(esperado)
  })
  it('sin tope no hay porcentaje', () => {
    expect(textoPorcentajePB(null)).toBe('—')
  })
})

// RF-70 HU-21 «Recordatorio»: 1/7 -> hasta el 5 de agosto; 1/1 -> 5 de febrero.
describe('textoRecordatorio (RF-70, HU-21)', () => {
  it('julio', () => {
    expect(textoRecordatorio('2027-08-05')).toBe('Recategorización hasta el 5 de agosto')
  })
  it('enero', () => {
    expect(textoRecordatorio('2027-02-05')).toBe('Recategorización hasta el 5 de febrero')
  })
})

describe('claveDescarteRecordatorio (por turno + vencimiento)', () => {
  it('es estable y cambia con el turno o con el vencimiento', () => {
    const k = claveDescarteRecordatorio(7, '2027-08-05')
    expect(claveDescarteRecordatorio(7, '2027-08-05')).toBe(k)
    expect(claveDescarteRecordatorio(8, '2027-08-05')).not.toBe(k)
    expect(claveDescarteRecordatorio(7, '2028-02-05')).not.toBe(k)
    expect(k).toContain('7')
    expect(k).toContain('2027-08-05')
  })
})
