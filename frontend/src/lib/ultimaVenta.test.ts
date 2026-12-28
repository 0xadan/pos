// RF-06, RF-67 · T-DIS-02 (relevamiento completo, decisión 3 del Dueño): la tarjeta de la última venta muestra lo
// recibido en efectivo y el vuelto, como el lienzo CajaVacia («Total $11.400 · pagó $15.700 en efectivo · 14:02»; lienzo 00f4).
import { describe, expect, it } from 'vitest'
import { estadoFacturaDespues, facturaDespues, filasFactura,facturaPedidaDe, mediosDeLaVenta, textoResumenUltima, textoUltimaVenta } from './ultimaVenta'

const base = { numeroTicket: 12, totalCentavos: 1_140_000, vueltoCentavos: 0, tuvoEfectivo: false }

describe('textoUltimaVenta', () => {
  it('solo efectivo: vuelto grande y lo recibido en el renglón', () => {
    const t = textoUltimaVenta(
      { ...base, vueltoCentavos: 430_000, tuvoEfectivo: true, soloEfectivo: true, efectivoRecibidoCentavos: 1_570_000 },
      '14:02',
    )
    expect(t).toEqual({ titulo: 'Venta 12 cobrada', rotulo: 'Vuelto', importeCentavos: 430_000, detalle: 'Total $11.400 · pagó $15.700 en efectivo · 14:02', medios: [] })
  })

  it('solo efectivo sin el dato recibido: total más vuelto', () => {
    const t = textoUltimaVenta({ ...base, vueltoCentavos: 430_000, tuvoEfectivo: true, soloEfectivo: true }, '14:02')
    expect(t.detalle).toBe('Total $11.400 · pagó $15.700 en efectivo · 14:02')
  })

  it('justo: no grita «Vuelto $0»; muestra lo cobrado y dice que pagó justo', () => {
    const t = textoUltimaVenta(
      { ...base, tuvoEfectivo: true, soloEfectivo: true, efectivoRecibidoCentavos: 1_140_000 },
      '09:05',
    )
    expect(t).toEqual({ titulo: 'Venta 12 cobrada', rotulo: 'Venta 12 cobrada', importeCentavos: 1_140_000, detalle: 'Pagó justo · 09:05', medios: [] })
  })

  it('mixto con efectivo: el total cobrado y aparte lo recibido en efectivo', () => {
    const t = textoUltimaVenta(
      { ...base, vueltoCentavos: 200_000, tuvoEfectivo: true, soloEfectivo: false, efectivoRecibidoCentavos: 1_000_000 },
      '14:02',
    )
    expect(t).toEqual({
      titulo: 'Venta 12 cobrada',
      rotulo: 'Vuelto',
      importeCentavos: 200_000,
      detalle: 'Total $11.400 · pagó $10.000 en efectivo · 14:02',
      medios: [],
    })
  })

  it('sin efectivo: la venta cobrada con el total, sin repetirlo abajo', () => {
    const t = textoUltimaVenta(base, '14:02')
    expect(t).toEqual({ titulo: 'Venta 12 cobrada', rotulo: 'Venta 12 cobrada', importeCentavos: 1_140_000, detalle: '14:02', medios: [] })
  })

  // Auditoría 2026-12-26, F-004 / U-051: un fiado no se cobró, se anotó; y se dice a quién.
  it('fiado: no dice «cobrada», dice en qué cuenta quedó anotado', () => {
    const t = textoUltimaVenta({ ...base, numeroTicket: 8, totalCentavos: 500_000, medios: [{ medio: 'FIADO', montoCentavos: 500_000 }], fiadoA: 'María Gómez' }, '14:02')
    expect(t).toEqual({
      titulo: 'Venta 8 fiada',
      rotulo: 'Anotado en la cuenta de María Gómez',
      importeCentavos: 500_000,
      detalle: '14:02',
      medios: [],
    })
  })

  it('fiado sin el nombre del cliente: igual no dice «cobrada»', () => {
    const t = textoUltimaVenta({ ...base, medios: [{ medio: 'FIADO', montoCentavos: 1_140_000 }] }, '14:02')
    expect(t.titulo).toBe('Venta 12 fiada')
    expect(t.rotulo).toBe('Anotado en la cuenta del cliente')
  })

  // F-020 / U-050: en un cobro mixto se nombra cada medio con su monto; con vuelto $0 el protagonista es el total.
  it('mixto sin vuelto: el total cobrado y un renglón por medio', () => {
    const t = textoUltimaVenta(
      {
        ...base, totalCentavos: 670_000, tuvoEfectivo: true, soloEfectivo: false, efectivoRecibidoCentavos: 200_000,
        medios: [{ medio: 'QR', montoCentavos: 270_000 }, { medio: 'TARJETA', montoCentavos: 200_000 }, { medio: 'EFECTIVO', montoCentavos: 200_000 }],
      },
      '10:32',
    )
    expect(t).toEqual({
      titulo: 'Venta 12 cobrada',
      rotulo: 'Venta 12 cobrada',
      importeCentavos: 670_000,
      detalle: '10:32',
      medios: ['QR $2.700', 'Tarjeta $2.000', 'Efectivo $2.000'],
    })
  })

  it('mixto con vuelto: el vuelto sigue adelante y los medios se nombran igual', () => {
    const t = textoUltimaVenta(
      {
        ...base, vueltoCentavos: 200_000, tuvoEfectivo: true, soloEfectivo: false, efectivoRecibidoCentavos: 1_000_000,
        medios: [{ medio: 'TRANSFERENCIA', montoCentavos: 340_000 }, { medio: 'EFECTIVO', montoCentavos: 800_000 }],
      },
      '14:02',
    )
    expect(t).toEqual({
      titulo: 'Venta 12 cobrada',
      rotulo: 'Vuelto',
      importeCentavos: 200_000,
      detalle: 'Total $11.400 · pagó $10.000 en efectivo · 14:02',
      medios: ['Transferencia $3.400', 'Efectivo $8.000'],
    })
  })

  it('mixto con una parte fiada: el renglón del fiado dice a quién', () => {
    const t = textoUltimaVenta(
      { ...base, medios: [{ medio: 'QR', montoCentavos: 640_000 }, { medio: 'FIADO', montoCentavos: 500_000 }], fiadoA: 'María Gómez' },
      '14:02',
    )
    expect(t.titulo).toBe('Venta 12 cobrada en parte')
    expect(t.medios).toEqual(['QR $6.400', 'Fiado $5.000 · María Gómez'])
  })

  it('dos pagos del mismo medio: no hace falta el desglose', () => {
    const t = textoUltimaVenta(
      { ...base, medios: [{ medio: 'QR', montoCentavos: 640_000 }, { medio: 'QR', montoCentavos: 500_000 }] },
      '14:02',
    )
    expect(t.medios).toEqual([])
    expect(t.rotulo).toBe('Venta 12 cobrada')
  })
})

describe('textoResumenUltima', () => {
  it('solo efectivo: como antes', () => {
    expect(textoResumenUltima({ ...base, tuvoEfectivo: true, soloEfectivo: true, vueltoCentavos: 495_000 })).toBe('Efectivo · vuelto $4.950')
    expect(textoResumenUltima({ ...base, tuvoEfectivo: true, soloEfectivo: true })).toBe('Efectivo')
  })

  it('sin el detalle de medios: como antes', () => {
    expect(textoResumenUltima({ ...base, tuvoEfectivo: true })).toBe('Con efectivo')
    expect(textoResumenUltima(base)).toBe('Sin efectivo')
  })

  it('con los medios: los nombra', () => {
    expect(textoResumenUltima({ ...base, medios: [{ medio: 'FIADO', montoCentavos: 1 }], fiadoA: 'María Gómez' })).toBe('Fiado · María Gómez')
    expect(textoResumenUltima({ ...base, medios: [{ medio: 'FIADO', montoCentavos: 1 }] })).toBe('Fiado')
    expect(textoResumenUltima({ ...base, medios: [{ medio: 'QR', montoCentavos: 1 }] })).toBe('QR')
    expect(textoResumenUltima({ ...base, tuvoEfectivo: true, medios: [{ medio: 'QR', montoCentavos: 1 }, { medio: 'EFECTIVO', montoCentavos: 1 }] })).toBe('QR + Efectivo')
  })
})

describe('mediosDeLaVenta', () => {
  it('junta lo ya cobrado en partes con lo de este pedido, sin lo pasado a mano', () => {
    expect(
      mediosDeLaVenta(
        [
          { medio: 'QR', cuentaCobroId: 3, montoCentavos: 270_000 },
          { medio: 'TARJETA', cuentaCobroId: 4, montoCentavos: 200_000, pasadoManual: true },
        ],
        [{ medio: 'TARJETA', montoCentavos: 200_000 }, { medio: 'EFECTIVO', montoCentavos: 200_000 }],
      ),
    ).toEqual([{ medio: 'QR', montoCentavos: 270_000 }, { medio: 'TARJETA', montoCentavos: 200_000 }, { medio: 'EFECTIVO', montoCentavos: 200_000 }])
    expect(mediosDeLaVenta(undefined, [{ medio: 'EFECTIVO', montoCentavos: 5 }])).toEqual([{ medio: 'EFECTIVO', montoCentavos: 5 }])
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

// Auditoría 2026-12-26, U-052: cuándo el resumen de la venta muestra el renglón «Factura C».
// RN-04 (punto 65): una factura por cada pago digital; en un cobro mixto se muestran todas.
describe('facturas de un cobro mixto', () => {
  const medios = [
    { medio: 'QR' as const, montoCentavos: 400_000 },
    { medio: 'TRANSFERENCIA' as const, montoCentavos: 300_000 },
    { medio: 'EFECTIVO' as const, montoCentavos: 100_000 },
  ]
  it('sigue una parte por pago digital; el efectivo solo si se pidió su factura', () => {
    expect(facturaPedidaDe({ id: 31 }, false, medios).conFactura?.partes).toEqual(medios.slice(0, 2))
    expect(facturaPedidaDe({ id: 31, facturarManual: true }, false, medios).conFactura?.partes).toEqual(medios)
  })
  it('un renglón por pago, con su comprobante o sin él todavía', () => {
    const lista = [{ tipoCbte: 11, estado: 'FacturadaCAE' as const, medio: 'TRANSFERENCIA' as const, montoCentavos: 300_000 }]
    const filas = filasFactura(lista, medios.slice(0, 2))
    expect(filas.map((f) => f.etiqueta)).toEqual(['QR $4.000', 'Transferencia $3.000'])
    expect(filas[0]?.factura).toBeNull()
    expect(filas[1]?.factura).toBe(lista[0])
  })
})

describe('facturaPedidaDe', () => {
  it('efectivo con la factura pedida: se sigue la factura de esa venta', () => {
    expect(facturaPedidaDe({ id: 31, facturarManual: true }, false)).toEqual({ conFactura: { ventaId: 31 } })
  })
  it('sin la factura pedida no hay renglón', () => {
    expect(facturaPedidaDe({ id: 31, facturarManual: false }, false)).toEqual({})
    expect(facturaPedidaDe({ id: 31 }, false)).toEqual({})
  })
  it('el resumen de un cobro digital ya la muestra: no se repite', () => {
    expect(facturaPedidaDe({ id: 31, facturarManual: true }, true)).toEqual({})
  })
})

// N-33: con una parte fiada la venta no se cobró entera.
describe('venta con efectivo y fiado', () => {
  it('dice «cobrada en parte»', () => {
    const t = textoUltimaVenta(
      {
        numeroTicket: 8, totalCentavos: 800_000, vueltoCentavos: 0, tuvoEfectivo: true, soloEfectivo: false, fiadoA: 'Marta',
        medios: [{ medio: 'EFECTIVO', montoCentavos: 500_000 }, { medio: 'FIADO', montoCentavos: 300_000 }],
      },
      '14:02',
    )
    expect(t.titulo).toBe('Venta 8 cobrada en parte')
    expect(t.rotulo).toBe('Venta 8 cobrada en parte')
    expect(t.medios).toEqual(['Efectivo $5.000', 'Fiado $3.000 · Marta'])
  })
})
