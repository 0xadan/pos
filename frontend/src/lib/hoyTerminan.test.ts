// RF-14 (propuesta 0146): en Hoy, las ofertas que terminan hoy o mañana, con el día de Buenos Aires.
import { describe, expect, it } from 'vitest'
import { resumenTerminan } from './hoyTerminan'
import type { Oferta } from './ofertasApi'
import { formRepetida, yaTermino } from './ofertasVista'

const AHORA = new Date('2026-12-26T15:00:00Z')
const of = (id: number, titulo: string, hasta: string, o: Partial<Oferta> = {}): Oferta =>
  ({ id, titulo, tipo: 'CANTIDAD', estado: 'ACTIVA', origen: 'MANUAL', cantidadMinima: 2, precioCentavos: 350_000, descuentoCentavos: null, descuentoPb: null, margenMinimoPb: 1500, vigenciaDesde: '2026-12-20T03:00:00.000Z', vigenciaHasta: hasta, items: [], ...o }) as unknown as Oferta
const HOY = '2026-12-27T02:59:59.999Z'
const MANANA = '2026-12-28T02:59:59.999Z'
const PASADO = '2026-12-29T02:59:59.999Z'

describe('resumenTerminan', () => {
  it('una sola lleva a su ficha', () => {
    expect(resumenTerminan([of(1, '2 Pepsi', MANANA), of(2, 'Otra', PASADO)], AHORA)).toMatchObject({ titulo: 'Termina mañana la oferta 2 Pepsi.', unica: 1 })
    expect(resumenTerminan([of(1, '2 Pepsi', HOY)], AHORA)?.titulo).toBe('Termina hoy la oferta 2 Pepsi.')
  })
  it('varias: hoy primero y dice cuál es cuál', () => {
    expect(resumenTerminan([of(1, 'A', MANANA), of(2, 'B', HOY)], AHORA)).toEqual({ titulo: '2 ofertas terminan entre hoy y mañana.', detalle: 'B (hoy), A (mañana).', unica: null })
    expect(resumenTerminan([1, 2, 3, 4].map((i) => of(i, `O${i}`, MANANA)), AHORA)?.detalle).toBe('O1, O2, O3 y 1 más.')
  })
  it('no cuenta borradores, terminadas ni las que todavía no empezaron', () => {
    expect(resumenTerminan([of(1, 'A', MANANA, { estado: 'BORRADOR' }), of(2, 'B', MANANA, { estado: 'FINALIZADA' }), of(3, 'C', MANANA, { vigenciaDesde: '2026-12-27T03:00:00.000Z' })], AHORA)).toBeNull()
  })
})

describe('repetir una oferta', () => {
  it('igual, desde hoy y por la misma cantidad de días', () => {
    const vieja = of(1, '2 Pepsi', '2026-12-26T02:59:59.999Z', { diasSemana: [5, 6], grupo: { id: 4, nombre: 'Pepsi', cantidadProductos: 3 } })
    expect(yaTermino(vieja, AHORA)).toBe(true)
    expect(formRepetida(vieja, '2026-12-26')).toMatchObject({ titulo: '2 Pepsi', cantidadMinima: '2', precio: '3500', desde: '2026-12-26', hasta: '2026-12-31', diasSemana: [5, 6], grupo: { id: 4 }, original: null })
  })
})
