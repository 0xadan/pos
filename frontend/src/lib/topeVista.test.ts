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
  avisoNivelCuit,
  centavosDeTope,
  fechaDesdeTexto,
  textoDesdeFecha,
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
    [-5, '0%'],
    [-150, '0%'],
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

describe('avisoNivelCuit (T-PC3-09, RF-11)', () => {
  it.each([
    ['amarilla', 8000, 'El CUIT 20111111112 va por el 80% del tope anual.'],
    ['roja', 9550, 'Ojo: el CUIT 20111111112 está cerca del tope anual (95,5%).'],
    ['superado', 10100, 'El CUIT 20111111112 ya llegó al tope anual.'],
    ['normal', 1000, null],
    ['sin_tope', null, null],
  ] as const)('%s', (nivel, pb, esperado) => {
    expect(avisoNivelCuit('20111111112', nivel, pb)).toBe(esperado)
  })
  it('con razón social la nombra en vez del CUIT', () => {
    expect(avisoNivelCuit('20111111112', 'superado', 10100, 'Almacén Pérez')).toBe('Almacén Pérez ya llegó al tope anual.')
  })
})

// RF-70 (relevamiento completo 95): «Vigente desde» como texto dd/mm/aaaa, sin el date nativo.
describe('fecha del tope', () => {
  it('fechaDesdeTexto pasa dd/mm/aaaa a AAAA-MM-DD', () => {
    expect(fechaDesdeTexto('01/01/2020')).toBe('2020-01-01')
    expect(fechaDesdeTexto(' 5/3/2026 ')).toBe('2026-03-05')
    expect(fechaDesdeTexto('29/02/2024')).toBe('2024-02-29')
    expect(fechaDesdeTexto('31-12-2025')).toBe('2025-12-31')
  })
  it('fechaDesdeTexto rechaza lo que no es una fecha', () => {
    for (const t of ['', '2020-01-01', '29/02/2025', '31/04/2026', '00/01/2026', '01/13/2026', '1/1/26', 'aa/bb/cccc']) {
      expect(fechaDesdeTexto(t)).toBeNull()
    }
  })
  it('textoDesdeFecha vuelve a dd/mm/aaaa', () => {
    expect(textoDesdeFecha('2020-01-01')).toBe('01/01/2020')
    expect(fechaDesdeTexto(textoDesdeFecha('2026-12-14'))).toBe('2026-12-14')
  })
})

// RF-11, RF-70 (I33): el tope anual puede pasar los $100.000.000 de un importe de venta y se escribe como lo muestra la lista.
describe('centavosDeTope', () => {
  it.each([
    ['108357084,05', 10_835_708_405],
    ['108.357.084,05', 10_835_708_405],
    ['$108.357.084,05', 10_835_708_405],
    ['95.000.000', 9_500_000_000],
    [' 99000000 ', 9_900_000_000],
    ['108357084.05', 10_835_708_405],
    ['108357084,5', 10_835_708_450],
    ['999999999999,99', 99_999_999_999_999],
  ])('%s', (texto, centavos) => {
    expect(centavosDeTope(texto)).toBe(centavos)
  })
  it.each(['', '0', '0,00', '-5', 'abc', '95.000.00', '95.00.000', '1,234.50', '1,234', '1.2345', '1000000000000'])('«%s» no es un tope', (texto) => {
    expect(centavosDeTope(texto)).toBeNull()
  })
})
