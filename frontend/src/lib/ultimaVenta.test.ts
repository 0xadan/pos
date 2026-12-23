// RF-06, RF-67 · T-DIS-02 (relevamiento completo, decisión 3 del Dueño): la tarjeta de la última venta muestra lo
// recibido en efectivo y el vuelto, como el lienzo CajaVacia («Cobrado $11.400 · recibió $15.700 en efectivo · 14:02»; lienzo 00f4).
import { describe, expect, it } from 'vitest'
import { textoUltimaVenta } from './ultimaVenta'

const base = { numeroTicket: 12, totalCentavos: 1_140_000, vueltoCentavos: 0, tuvoEfectivo: false }

describe('textoUltimaVenta', () => {
  it('solo efectivo: vuelto grande y lo recibido en el renglón', () => {
    const t = textoUltimaVenta(
      { ...base, vueltoCentavos: 430_000, tuvoEfectivo: true, soloEfectivo: true, efectivoRecibidoCentavos: 1_570_000 },
      '14:02',
    )
    expect(t).toEqual({ rotulo: 'Vuelto', importeCentavos: 430_000, detalle: 'Cobrado $11.400 · recibió $15.700 en efectivo · 14:02' })
  })

  it('solo efectivo sin el dato recibido: total más vuelto', () => {
    const t = textoUltimaVenta({ ...base, vueltoCentavos: 430_000, tuvoEfectivo: true, soloEfectivo: true }, '14:02')
    expect(t.detalle).toBe('Cobrado $11.400 · recibió $15.700 en efectivo · 14:02')
  })

  it('justo: lo recibido es el total y el vuelto $0', () => {
    const t = textoUltimaVenta(
      { ...base, tuvoEfectivo: true, soloEfectivo: true, efectivoRecibidoCentavos: 1_140_000 },
      '09:05',
    )
    expect(t).toEqual({ rotulo: 'Vuelto', importeCentavos: 0, detalle: 'Cobrado $11.400 · recibió $11.400 en efectivo · 09:05' })
  })

  it('mixto con efectivo: el total cobrado y aparte lo recibido en efectivo', () => {
    const t = textoUltimaVenta(
      { ...base, vueltoCentavos: 200_000, tuvoEfectivo: true, soloEfectivo: false, efectivoRecibidoCentavos: 1_000_000 },
      '14:02',
    )
    expect(t).toEqual({
      rotulo: 'Vuelto',
      importeCentavos: 200_000,
      detalle: 'Cobrado $11.400 · recibió $10.000 en efectivo · 14:02',
    })
  })

  it('sin efectivo: la venta cobrada con el total', () => {
    const t = textoUltimaVenta(base, '14:02')
    expect(t).toEqual({ rotulo: 'Venta #12 cobrada', importeCentavos: 1_140_000, detalle: 'Cobrado $11.400 · 14:02' })
  })
})
