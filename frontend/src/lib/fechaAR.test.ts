// F-104: fecha de Argentina de compras, listas y boletas (la usan los stores).
import { afterEach, describe, expect, it, vi } from 'vitest'
import { cuandoVisible, diaMesDeFecha, diaVisible, fechaCorta, fechaDM, fechaDM2, fechaDMA2, fechaDMA4, fechaDMHora, fechaDMHoraComa, fechaDMHoraSinCero, fechaEnAR, fechaHoraAR, horaAR, horaDeInstante, horaSegundosAR, hoyAR, sinTirar } from './fechaAR'

afterEach(() => void vi.useRealTimers())

describe('hoyAR', () => {
  it('es el día de Argentina, no el de UTC', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-03-01T02:30:00Z'))
    expect(hoyAR()).toBe('2026-02-28')
    vi.setSystemTime(new Date('2026-03-01T03:00:00Z'))
    expect(hoyAR()).toBe('2026-03-01')
  })
})

describe('diaMesDeFecha', () => {
  it('toma día y mes de AAAA-MM-DD, con o sin hora detrás', () => {
    expect(diaMesDeFecha('2026-01-05')).toBe('05/01')
    expect(diaMesDeFecha('2026-12-31T23:00:00Z')).toBe('31/12')
  })
})

describe('fechaCorta', () => {
  it('da vuelta AAAA-MM-DD a DD/MM/AAAA', () => {
    expect(fechaCorta('2026-12-07')).toBe('07/12/2026')
    expect(fechaCorta('')).toBe('')
  })
})

// F-106: cada función da exactamente lo que daban las pantallas con su `Intl` suelto.
describe('formatos de fecha en Buenos Aires', () => {
  // instante UTC, AAAA-MM-DD, hora, «5/1», «05/01», «05/01/26», «05/01/2026»
  const casos = [
    ['2026-01-05T03:00:00Z', '2026-01-05', '00:00', '5/1', '05/01', '05/01/26', '05/01/2026'],
    ['2026-01-05T02:59:59Z', '2026-01-04', '23:59', '4/1', '04/01', '04/01/26', '04/01/2026'],
    ['2027-01-01T02:00:00Z', '2026-12-31', '23:00', '31/12', '31/12', '31/12/26', '31/12/2026'],
    ['2026-12-12T16:40:00Z', '2026-12-12', '13:40', '12/12', '12/12', '12/12/26', '12/12/2026'],
  ] as const

  it.each(casos)('%s', (iso, dia, hora, dm, dm2, dma2, dma4) => {
    const d = new Date(iso)
    expect(fechaEnAR(d)).toBe(dia)
    expect(horaAR(d)).toBe(hora)
    expect(horaSegundosAR(d)).toBe(`${hora}:${iso.slice(17, 19)}`)
    expect(fechaDM(d)).toBe(dm)
    expect(fechaDM2(d)).toBe(dm2)
    expect(fechaDMA2(d)).toBe(dma2)
    expect(fechaDMA4(d)).toBe(dma4)
    expect(fechaDMHora(d)).toBe(`${dm2} ${hora}`)
    expect(fechaDMHoraComa(d)).toBe(`${dm}, ${hora}`)
    expect(fechaDMHoraSinCero(d)).toBe(`${dm} ${hora}`)
    expect(fechaHoraAR.format(d)).toBe(`${dma4}, ${hora}`)
    expect(horaDeInstante(iso)).toBe(hora)
  })

  it('las opciones que usaban las pantallas dan lo mismo (también con hour12: false a medianoche)', () => {
    const zona = 'America/Argentina/Buenos_Aires'
    const d = new Date('2026-01-05T03:05:00Z')
    expect(horaAR(d)).toBe(d.toLocaleTimeString('es-AR', { timeZone: zona, hour: '2-digit', minute: '2-digit', hour12: false }))
    expect(fechaDM(d)).toBe(d.toLocaleDateString('es-AR', { timeZone: zona, day: '2-digit', month: '2-digit' }))
    expect(fechaDMHoraComa(d)).toBe(d.toLocaleString('es-AR', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false, timeZone: zona }))
    expect(fechaEnAR(d)).toBe(new Intl.DateTimeFormat('en-CA', { timeZone: zona }).format(d))
    expect(fechaEnAR(d)).toBe(d.toLocaleDateString('en-CA', { timeZone: zona }))
  })

  it('con una fecha rota no tira donde antes tampoco', () => {
    expect(() => horaAR(new Date('x'))).toThrow(RangeError)
    expect(sinTirar(fechaDM)(new Date('x'))).toBe('Invalid Date')
    expect(sinTirar(fechaDM)(new Date('2026-01-05T03:00:00Z'))).toBe('5/1')
    expect(horaDeInstante('x')).toBe('')
    expect(horaDeInstante(null)).toBe('')
    expect(horaDeInstante('')).toBe('')
  })
})

// Punto 22 de la revisión visual del 2026-12-28: una sola forma de decir cuándo.
describe('diaVisible y cuandoVisible', () => {
  const ahora = new Date('2026-12-28T15:00:00Z')
  it.each([
    ['2026-12-28T13:40:00Z', 'Hoy', 'Hoy 10:40'],
    ['2026-12-28T02:30:00Z', '27/12', '27/12 23:30'],
    ['2026-01-05T13:40:00Z', '05/01', '05/01 10:40'],
    ['2025-12-28T13:40:00Z', '28/12/2025', '28/12/2025 10:40'],
    ['roto', '', ''],
  ])('%s', (iso, dia, cuando) => {
    expect(diaVisible(new Date(iso), ahora)).toBe(dia)
    expect(cuandoVisible(new Date(iso), ahora)).toBe(cuando)
  })
})
