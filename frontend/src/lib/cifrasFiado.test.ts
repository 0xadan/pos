// T-DIS-03, tanda 4: cifras del panel de fiado (RF-06, RN-21). Centavos enteros; coherente con superaLimiteFiado.
import { describe, expect, it } from 'vitest'
import { superaLimiteFiado } from './cobro'
import { cifrasFiado } from './cifrasFiado'

const cli = (saldoCentavos: number, limiteCentavos: number) => ({ saldoCentavos, limiteCentavos })

describe('cifrasFiado', () => {
  it('dentro del límite: Debe hoy, Esta compra, Va a deber y Le quedan', () => {
    expect(cifrasFiado(cli(1_250_000, 5_000_000), 2_320_000)).toEqual({
      debeHoyCentavos: 1_250_000,
      estaCompraCentavos: 2_320_000,
      vaADeberCentavos: 3_570_000,
      leQuedanCentavos: 1_430_000,
      sinTope: false,
      supera: false,
    })
  })

  it('justo en el límite: no supera y quedan 0 (igual que superaLimiteFiado)', () => {
    const c = cifrasFiado(cli(1_500_000, 2_000_000), 500_000)
    expect(c.supera).toBe(false)
    expect(c.leQuedanCentavos).toBe(0)
    expect(c.supera).toBe(superaLimiteFiado(cli(1_500_000, 2_000_000), 500_000))
  })

  it('un centavo sobre el límite: supera y no hay Le quedan', () => {
    const c = cifrasFiado(cli(1_500_000, 2_000_000), 500_001)
    expect(c.supera).toBe(true)
    expect(c.leQuedanCentavos).toBeNull()
    expect(c.vaADeberCentavos).toBe(2_000_001)
  })

  it('límite 0 = Sin tope: nunca supera, sin Le quedan', () => {
    const c = cifrasFiado(cli(5_000_000, 0), 9_000_000)
    expect(c).toMatchObject({ sinTope: true, supera: false, leQuedanCentavos: null, vaADeberCentavos: 14_000_000 })
  })

  it('deuda 0 y saldo a favor (negativo)', () => {
    expect(cifrasFiado(cli(0, 100_000), 40_000)).toMatchObject({ debeHoyCentavos: 0, vaADeberCentavos: 40_000, leQuedanCentavos: 60_000 })
    const f = cifrasFiado(cli(-30_000, 100_000), 40_000)
    expect(f).toMatchObject({ debeHoyCentavos: -30_000, vaADeberCentavos: 10_000, leQuedanCentavos: 90_000, supera: false })
  })

  it('tramo parcial en mixto: usa solo el monto fiado', () => {
    const c = cifrasFiado(cli(1_800_000, 2_000_000), 150_000)
    expect(c).toMatchObject({ estaCompraCentavos: 150_000, vaADeberCentavos: 1_950_000, leQuedanCentavos: 50_000, supera: false })
  })

  it('monto inválido o 0 cuenta como 0 y no supera', () => {
    expect(cifrasFiado(cli(100, 1000), 0).estaCompraCentavos).toBe(0)
    expect(cifrasFiado(cli(100, 1000), Number.NaN)).toMatchObject({ estaCompraCentavos: 0, supera: false })
    expect(cifrasFiado(cli(100, 1000), 1.5)).toMatchObject({ estaCompraCentavos: 0, supera: false })
  })

  it('coincide con superaLimiteFiado en una grilla, con centavos grandes', () => {
    for (const saldo of [-5_000, 0, 1, 999_999_999_999]) {
      for (const limite of [0, 1, 1_000_000, 1_000_000_000_000]) {
        for (const monto of [0, 1, 1_000_000, 1_000_000_000_000]) {
          expect(cifrasFiado(cli(saldo, limite), monto).supera).toBe(superaLimiteFiado(cli(saldo, limite), monto))
        }
      }
    }
  })
})
