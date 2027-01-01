// RF-95 RN-31 @AND-2 T-NUE-158 (láminas 04v, tanda 22): las ofertas que sin sistema no se aplican.
import { describe, expect, it } from 'vitest'
import { noAplicanDe, vigenciaNoAplica, type Copia, type OfertaNoAplica } from './copia'

// Jueves 31/12/2026 a las 15 de Buenos Aires.
const AHORA = new Date('2026-12-31T18:00:00Z')

const oferta = (o: Partial<OfertaNoAplica> = {}): OfertaNoAplica => ({
  id: 1,
  titulo: 'Leche La Serenísima 1 L: llevá más, pagá menos',
  vigencia_desde: '2026-12-15T03:00:00.000Z',
  vigencia_hasta: '2027-01-06T02:59:59.999Z',
  dias_semana: [],
  ...o,
})
const copia = (no_aplican?: OfertaNoAplica[]): Copia => ({
  meta: { version: 2, cursor: null, rol: 'CAJERO', cuando: 1, entera: 1 },
  productos: new Map(),
  partes: { rubros: [], categorias: [], proveedores: [], ofertas: [], cuentas: [], clientes: [], vendedores: [], comoVende: null, ...(no_aplican === undefined ? {} : { no_aplican }) },
})

describe('ofertas que sin sistema no se aplican', () => {
  it('una copia vieja, sin el campo, no rompe', () => {
    expect(noAplicanDe(copia(), AHORA)).toEqual([])
  })
  it('solo las que rigen hoy, por fecha y día de la semana, en el orden de la copia', () => {
    const l = [
      oferta({ id: 1 }),
      oferta({ id: 2, vigencia_desde: '2027-01-02T03:00:00.000Z' }),
      oferta({ id: 3, vigencia_hasta: '2026-12-31T02:59:59.999Z' }),
      oferta({ id: 4, dias_semana: [2] }),
      oferta({ id: 5, dias_semana: [2, 4] }),
    ]
    expect(noAplicanDe(copia(l), AHORA).map((o) => o.id)).toEqual([1, 5])
  })
  it('dice hasta cuándo, con los días si los tiene', () => {
    expect(vigenciaNoAplica(oferta())).toBe('Hasta el 05/01')
    expect(vigenciaNoAplica(oferta({ dias_semana: [2, 4], vigencia_hasta: '2027-02-01T02:59:59.999Z' }))).toBe('Martes y jueves · hasta el 31/01')
  })
})
