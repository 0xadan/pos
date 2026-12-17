// RF-64, RF-47. T-DIS-04 tanda 0 (decisión 8): píldoras Hoy / Ayer / Esta semana y «Otro rango» del Informe y de Ventas.
// Fechas AAAA-MM-DD en hora de Buenos Aires; la semana arranca el lunes. Aritmética de calendario pura.
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { hoyLocal } from './fecha'
import { fechaEnAR, PERIODOS_CON_MES, PERIODOS_RAPIDOS, periodoElegido, rangoDe, restarDias, rotuloPeriodo } from './periodo'

describe('fechaEnAR', () => {
  it('usa la hora de Buenos Aires (UTC−3), no la de la máquina', () => {
    // 02:30 UTC del 15 = 23:30 del 14 en Buenos Aires.
    expect(fechaEnAR(new Date('2026-12-15T02:30:00Z'))).toBe('2026-12-14')
    expect(fechaEnAR(new Date('2026-12-15T03:00:00Z'))).toBe('2026-12-15')
  })
})

describe('restarDias', () => {
  it.each([
    ['2026-12-14', 1, '2026-12-13'],
    ['2026-12-01', 1, '2026-11-30'],
    ['2026-01-01', 1, '2025-12-31'],
    ['2028-03-01', 1, '2028-02-29'],
    ['2026-12-14', 0, '2026-12-14'],
    ['2026-12-14', 7, '2026-12-07'],
  ])('%s − %i = %s', (f, n, esperado) => {
    expect(restarDias(f, n)).toBe(esperado)
  })
})

describe('rangoDe', () => {
  // 2026-12-14 es lunes; 2026-12-20, domingo.
  it('hoy y ayer son un solo día', () => {
    expect(rangoDe('hoy', '2026-12-16')).toEqual({ desde: '2026-12-16', hasta: '2026-12-16' })
    expect(rangoDe('ayer', '2026-12-16')).toEqual({ desde: '2026-12-15', hasta: '2026-12-15' })
    expect(rangoDe('ayer', '2027-01-01')).toEqual({ desde: '2026-12-31', hasta: '2026-12-31' })
  })
  it('esta semana va del lunes a hoy', () => {
    expect(rangoDe('semana', '2026-12-16')).toEqual({ desde: '2026-12-14', hasta: '2026-12-16' })
    expect(rangoDe('semana', '2026-12-14')).toEqual({ desde: '2026-12-14', hasta: '2026-12-14' })
    expect(rangoDe('semana', '2026-12-20')).toEqual({ desde: '2026-12-14', hasta: '2026-12-20' })
    expect(rangoDe('semana', '2027-01-02')).toEqual({ desde: '2026-12-28', hasta: '2027-01-02' })
  })
})

describe('periodoElegido', () => {
  it('reconoce la píldora que coincide con el rango', () => {
    expect(periodoElegido('2026-12-16', '2026-12-16', '2026-12-16')).toBe('hoy')
    expect(periodoElegido('2026-12-15', '2026-12-15', '2026-12-16')).toBe('ayer')
    expect(periodoElegido('2026-12-14', '2026-12-16', '2026-12-16')).toBe('semana')
    expect(periodoElegido('2026-12-01', '2026-12-16', '2026-12-16')).toBe('otro')
  })
  it('el lunes «hoy» gana sobre «esta semana» (mismo rango)', () => {
    expect(periodoElegido('2026-12-14', '2026-12-14', '2026-12-14')).toBe('hoy')
  })
})

describe('textos', () => {
  it('píldoras del lienzo en orden y rótulo para «Vendido …»', () => {
    expect(PERIODOS_RAPIDOS.map((p) => p.nombre)).toEqual(['Hoy', 'Ayer', 'Esta semana'])
    expect(rotuloPeriodo('hoy')).toBe('hoy')
    expect(rotuloPeriodo('ayer')).toBe('ayer')
    expect(rotuloPeriodo('semana')).toBe('esta semana')
    expect(rotuloPeriodo('otro')).toBe('en el período')
  })
})

// T-DIS-04 F4: «Hoy» de las píldoras es el día de Buenos Aires, no el de la máquina.
describe('hoyLocal y PildorasPeriodo', () => {
  it('hoyLocal es fechaEnAR del instante (inyectable)', () => {
    expect(hoyLocal(new Date('2026-12-15T02:30:00Z'))).toBe('2026-12-14')
    expect(hoyLocal(new Date('2026-12-15T03:00:00Z'))).toBe('2026-12-15')
  })
  it('PildorasPeriodo toma hoy de hoyLocal y no arma fechas con new Date() local', () => {
    const fuente = readFileSync(new URL('../components/marco/PildorasPeriodo.svelte', import.meta.url), 'utf8')
    expect(fuente).toMatch(/hoy = hoyLocal\(\)/)
    expect(fuente).not.toMatch(/new Date\(|getDate\(|toISOString\(/)
  })
})

// T-PC5-06 tanda 1: «Este mes» opcional (solo Rentabilidad).
describe('Este mes (T-PC5-06)', () => {
  it('rangoDe(mes) va del día 1 del mes a hoy', () => {
    expect(rangoDe('mes', '2026-12-17')).toEqual({ desde: '2026-12-01', hasta: '2026-12-17' })
    expect(rangoDe('mes', '2027-01-01')).toEqual({ desde: '2027-01-01', hasta: '2027-01-01' })
  })
  it('el rango del 1 al 17 es «otro» por defecto y «mes» con PERIODOS_CON_MES', () => {
    expect(periodoElegido('2026-12-01', '2026-12-17', '2026-12-17')).toBe('otro')
    expect(periodoElegido('2026-12-01', '2026-12-17', '2026-12-17', PERIODOS_CON_MES)).toBe('mes')
  })
  it('el día 1 «Hoy» gana sobre «Este mes»', () => {
    expect(periodoElegido('2026-12-01', '2026-12-01', '2026-12-01', PERIODOS_CON_MES)).toBe('hoy')
  })
  it('las listas y el rótulo', () => {
    expect(PERIODOS_RAPIDOS).toHaveLength(3)
    expect(PERIODOS_CON_MES.map((p) => p.nombre)).toEqual(['Hoy', 'Ayer', 'Esta semana', 'Este mes'])
    expect(rotuloPeriodo('mes')).toBe('este mes')
  })
})
