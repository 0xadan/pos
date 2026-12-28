// RF-55, RN-04 (AUD-I29): si no se pidió imprimir, «Después de cobrar» no promete ningún papel.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import DespuesDeCobrarDigital from './DespuesDeCobrarDigital.svelte'

const html = (imprimir: boolean, automatico = true): string =>
  render(DespuesDeCobrarDigital, {
    props: {
      aviso: {
        numeroTicket: 12, totalCentavos: 1_300_000, vueltoCentavos: 0, tuvoEfectivo: false, imprimir,
        digital: { ventaId: 7, medio: 'TRANSFERENCIA', cuenta: 'MP', automatico },
      },
      onReimprimir: () => {},
      onVerVenta: () => {},
    },
  }).body

describe('DespuesDeCobrarDigital: impresión', () => {
  // Propuesta 0160-9: sin el renglón «Ticket».
  it('sin imprimir: la factura no promete papel', () => {
    const h = html(false)
    expect(h).toContain('Saliendo…')
    expect(h).not.toContain('se imprime sola')
    expect(h).not.toContain('No se imprime')
  })

  it('con impresión: como en el lienzo, sin el renglón «Ticket»', () => {
    const h = html(true)
    expect(h).toContain('se imprime sola')
    expect(h).not.toContain('Enviado a imprimir')
    expect(h).not.toMatch(/<dt[^>]*>Ticket</)
    expect(h).toContain('$13.000')
  })

  it('«Pago» queda solo cuando lo aprobó Mercado Pago; «Factura» siempre', () => {
    const si = html(true)
    expect(si).toMatch(/<dt[^>]*>Pago</)
    expect(si).toContain('Aprobado por Mercado Pago')
    const aMano = html(true, false)
    expect(aMano).not.toMatch(/<dt[^>]*>Pago</)
    expect(aMano).toContain('Pago anotado a mano')
    expect(aMano).not.toContain('Anotado a mano')
    expect(aMano).toMatch(/<dt[^>]*>Factura</)
    expect(aMano).not.toContain('no hay vuelto')
  })
})
