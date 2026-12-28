// Auditoría 2026-12-26, U-049: «El domingo no abrís» con un solo día de datos.
import { describe, expect, it } from 'vitest'
import { cierraLosDomingos } from './hoyVista'

const dia = (fecha: string, tickets = 5) => ({ fecha, tickets })
// 2026-12-20 y 2026-12-27 son domingos.
describe('«El domingo no abrís»', () => {
  it('no lo dice si desde la primera venta no pasó ningún domingo', () => {
    expect(cierraLosDomingos([dia('2026-12-22')], '2026-12-09', '2026-12-22')).toBe(false)
    expect(cierraLosDomingos([dia('2026-12-21'), dia('2026-12-22')], '2026-12-09', '2026-12-23')).toBe(false)
  })
  it('un domingo que es hoy todavía no cuenta', () => {
    expect(cierraLosDomingos([dia('2026-12-26')], '2026-12-14', '2026-12-27')).toBe(false)
  })
  it('lo dice si pasó un domingo sin ventas después de la primera venta', () => {
    expect(cierraLosDomingos([dia('2026-12-19'), dia('2026-12-21')], '2026-12-09', '2026-12-22')).toBe(true)
    expect(cierraLosDomingos([dia('2026-12-19')], '2026-12-09', '2026-12-22')).toBe(true)
  })
  it('con ventas un domingo, nunca', () => {
    expect(cierraLosDomingos([dia('2026-12-19'), dia('2026-12-20')], '2026-12-09', '2026-12-22')).toBe(false)
  })
})
