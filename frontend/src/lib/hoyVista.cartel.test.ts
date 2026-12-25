// RF-16, CP-95 (propuesta 0134, ADR 0119): los avisos «Sacá el cartel» de «Hoy».
import { describe, expect, it } from 'vitest'
import type { AvisoCartel } from './cartelesApi'
import { avisosDeCartel } from './hoyVista'

const HOY = '2026-12-21'
const cartel = (oferta_id: number, titulo: string, termino_dia = '2026-12-20'): AvisoCartel => ({
  oferta_id, titulo, impreso_en: '2026-12-15T12:00:00.000Z', termino_en: '2026-12-21T02:59:59.999Z', termino_dia,
})

describe('avisosDeCartel', () => {
  it('sin carteles no hay renglones', () => {
    expect(avisosDeCartel([], HOY)).toEqual([])
  })
  it('uno por oferta, con el día en que terminó', () => {
    expect(avisosDeCartel([cartel(12, 'Yerba 1kg a $3.500')], HOY)).toEqual([
      { clave: 'cartel-12', titulo: 'Sacá el cartel de Yerba 1kg a $3.500.', detalle: 'Terminó ayer. La caja ya cobra el precio normal.', boton: 'Ya lo saqué', ofertaIds: [12] },
    ])
    expect(avisosDeCartel([cartel(1, 'A', HOY)], HOY)[0].detalle).toBe('Terminó hoy. La caja ya cobra el precio normal.')
    expect(avisosDeCartel([cartel(1, 'A', '2026-12-05')], HOY)[0].detalle).toBe('Terminó el 05/12. La caja ya cobra el precio normal.')
  })
  it('«ayer» también al cambiar de año', () => {
    expect(avisosDeCartel([cartel(1, 'A', '2026-12-31')], '2027-01-01')[0].detalle).toContain('Terminó ayer.')
  })
  it('hasta tres van separados; con más, uno solo con los nombres', () => {
    const cuatro = [cartel(1, 'Yerba'), cartel(2, 'Fideos'), cartel(3, 'Leche'), cartel(4, 'Aceite')]
    expect(avisosDeCartel(cuatro.slice(0, 3), HOY).map((a) => a.ofertaIds)).toEqual([[1], [2], [3]])
    expect(avisosDeCartel(cuatro, HOY)).toEqual([
      { clave: 'carteles', titulo: 'Sacá los carteles de 4 ofertas.', detalle: 'Yerba, Fideos, Leche y Aceite.', boton: 'Ya los saqué', ofertaIds: [1, 2, 3, 4] },
    ])
  })
})
