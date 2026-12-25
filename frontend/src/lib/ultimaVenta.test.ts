// RF-06, RF-67 · T-DIS-02 (relevamiento completo, decisión 3 del Dueño): la tarjeta de la última venta muestra lo
// recibido en efectivo y el vuelto, como el lienzo CajaVacia («Total $11.400 · pagó $15.700 en efectivo · 14:02»; lienzo 00f4).
import { describe, expect, it } from 'vitest'
import { estadoFacturaDespues, facturaDespues, textoUltimaVenta } from './ultimaVenta'

const base = { numeroTicket: 12, totalCentavos: 1_140_000, vueltoCentavos: 0, tuvoEfectivo: false }

describe('textoUltimaVenta', () => {
  it('solo efectivo: vuelto grande y lo recibido en el renglón', () => {
    const t = textoUltimaVenta(
      { ...base, vueltoCentavos: 430_000, tuvoEfectivo: true, soloEfectivo: true, efectivoRecibidoCentavos: 1_570_000 },
      '14:02',
    )
    expect(t).toEqual({ rotulo: 'Vuelto', importeCentavos: 430_000, detalle: 'Total $11.400 · pagó $15.700 en efectivo · 14:02' })
  })

  it('solo efectivo sin el dato recibido: total más vuelto', () => {
    const t = textoUltimaVenta({ ...base, vueltoCentavos: 430_000, tuvoEfectivo: true, soloEfectivo: true }, '14:02')
    expect(t.detalle).toBe('Total $11.400 · pagó $15.700 en efectivo · 14:02')
  })

  it('justo: lo recibido es el total y el vuelto $0', () => {
    const t = textoUltimaVenta(
      { ...base, tuvoEfectivo: true, soloEfectivo: true, efectivoRecibidoCentavos: 1_140_000 },
      '09:05',
    )
    expect(t).toEqual({ rotulo: 'Vuelto', importeCentavos: 0, detalle: 'Total $11.400 · pagó $11.400 en efectivo · 09:05' })
  })

  it('mixto con efectivo: el total cobrado y aparte lo recibido en efectivo', () => {
    const t = textoUltimaVenta(
      { ...base, vueltoCentavos: 200_000, tuvoEfectivo: true, soloEfectivo: false, efectivoRecibidoCentavos: 1_000_000 },
      '14:02',
    )
    expect(t).toEqual({
      rotulo: 'Vuelto',
      importeCentavos: 200_000,
      detalle: 'Total $11.400 · pagó $10.000 en efectivo · 14:02',
    })
  })

  it('sin efectivo: la venta cobrada con el total', () => {
    const t = textoUltimaVenta(base, '14:02')
    expect(t).toEqual({ rotulo: 'Venta 12 cobrada', importeCentavos: 1_140_000, detalle: 'Total $11.400 · 14:02' })
  })
})

// RF-55, RN-04 (AUD-I28): renglón «Factura C» de «Después de cobrar».
describe('estadoFacturaDespues', () => {
  const saliendo = { tono: 'espera', texto: 'Saliendo: se imprime sola en unos segundos' }

  it('sin comprobante al terminar la espera no dice que no salió: puede salir sola más tarde', () => {
    expect(estadoFacturaDespues(null, false)).toEqual(saliendo)
    expect(estadoFacturaDespues(null, true)).toEqual({ tono: 'atencion', texto: 'Todavía no salió: mirala en Facturas' })
  })

  // RF-55 (AUD-I29): sin impresión pedida no sale ningún papel, tampoco el de la factura.
  it('si no se imprime no promete la factura impresa', () => {
    const sinPapel = { tono: 'espera', texto: 'Saliendo…' }
    expect(estadoFacturaDespues(null, false, false)).toEqual(sinPapel)
    expect(estadoFacturaDespues({ estado: 'PendienteCAE', puntoVenta: 3, numero: null }, false, false)).toEqual(sinPapel)
    expect(estadoFacturaDespues(null, false, true)).toEqual(saliendo)
  })

  // RN-23.3 (I28): la plata ya se había facturado como cobro recibido: no va a salir otra y no hay que esperarla.
  it('si el cobro ya estaba facturado lo dice, sin prometer otra factura ni papel', () => {
    const f = { estado: 'FacturadaCAE', puntoVenta: 3, numero: 1913, delCobroRecibido: true } as const
    expect(estadoFacturaDespues(f, true)).toEqual({ tono: 'listo', texto: 'Ya estaba facturada · 00003-00001913' })
    expect(estadoFacturaDespues({ ...f, estado: 'PendienteCAE', numero: null }, false)).toEqual({ tono: 'espera', texto: 'Ya estaba pedida: sale sola cuando ARCA responda' })
    expect(estadoFacturaDespues({ ...f, estado: 'Descartado', numero: null }, true)).toEqual({ tono: 'atencion', texto: 'La factura de este cobro se descartó' })
  })

  it('muestra la factura propia antes que la del cobro, y la del cobro anulada no cuenta', () => {
    const propia = { tipoCbte: 11, estado: 'PendienteCAE' } as const
    const delCobro = { tipoCbte: 11, estado: 'FacturadaCAE', delCobroRecibido: true } as const
    expect(facturaDespues([delCobro, propia])).toBe(propia)
    expect(facturaDespues([{ tipoCbte: 13, estado: 'FacturadaCAE' }, delCobro])).toBe(delCobro)
    expect(facturaDespues([{ ...delCobro, estado: 'AnuladaConNC' }])).toBeNull()
    expect(facturaDespues([])).toBeNull()
  })

  it('con comprobante dice cómo va', () => {
    const pendiente = { estado: 'PendienteCAE', puntoVenta: 3, numero: null } as const
    expect(estadoFacturaDespues(pendiente, false)).toEqual(saliendo)
    expect(estadoFacturaDespues(pendiente, true)).toEqual({ tono: 'espera', texto: 'En trámite: sale sola cuando ARCA responda' })
    expect(estadoFacturaDespues({ ...pendiente, estado: 'RechazadaARCA' }, true)).toEqual({ tono: 'error', texto: 'Rechazada: resolvela en Facturas' })
    expect(estadoFacturaDespues({ estado: 'FacturadaCAE', puntoVenta: 3, numero: 1913 }, true)).toEqual({ tono: 'listo', texto: 'Factura C 00003-00001913 · lista' })
  })
})
