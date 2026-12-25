// RF-55, RN-04 (AUD-I29): si no se pidió imprimir, «Después de cobrar» no promete ningún papel.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import DespuesDeCobrarDigital from './DespuesDeCobrarDigital.svelte'

const html = (imprimir: boolean): string =>
  render(DespuesDeCobrarDigital, {
    props: {
      aviso: {
        numeroTicket: 12, totalCentavos: 1_300_000, vueltoCentavos: 0, tuvoEfectivo: false, imprimir,
        digital: { ventaId: 7, medio: 'TRANSFERENCIA', cuenta: 'MP', automatico: true },
      },
      onReimprimir: () => {},
      onVerVenta: () => {},
    },
  }).body

describe('DespuesDeCobrarDigital: impresión', () => {
  it('sin imprimir: ni el ticket ni la factura prometen papel', () => {
    const h = html(false)
    expect(h).toContain('No se imprime')
    expect(h).toContain('Saliendo…')
    expect(h).not.toContain('Enviado a imprimir')
    expect(h).not.toContain('se imprime sola')
  })

  it('con impresión: como en el lienzo', () => {
    const h = html(true)
    expect(h).toContain('Enviado a imprimir')
    expect(h).toContain('se imprime sola')
  })
})
