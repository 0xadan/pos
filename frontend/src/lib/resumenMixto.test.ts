// RF-06 ADR 0028: nombres de los medios y a qué pago apunta un error del cobro.
import { describe, expect, it } from 'vitest'
import { etiquetaMedio, tramoDeSelector } from './resumenMixto'

describe('etiquetaMedio', () => {
  it('nombres del lienzo', () => {
    expect(['EFECTIVO', 'TRANSFERENCIA', 'QR', 'TARJETA', 'FIADO'].map((m) => etiquetaMedio(m as never))).toEqual([
      'Efectivo', 'Transferencia', 'QR', 'Tarjeta', 'Fiado',
    ])
  })
})

describe('tramoDeSelector: el error que apunta a un tramo lo trae al panel', () => {
  it('lee el id del selector de tramosCobro', () => {
    expect(tramoDeSelector('[data-tramo="7"] [data-campo="monto"]')).toBe(7)
  })
  it('sin tramo en el selector: null', () => {
    expect(tramoDeSelector('[data-testid="selector-cuit-factura"]')).toBeNull()
    expect(tramoDeSelector(null)).toBeNull()
  })
})

// RF-06: tarjeta del total de la franja verde (lienzo «Todas las pantallas y flujos», CobroTotal).
