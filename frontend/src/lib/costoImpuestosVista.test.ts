// RF-92 CP-75 (T-PC6-20, tanda 4a): textos del modal «Costo de …» y del renglón de desglose de la ficha. Solo arman
// texto con lo que devolvió la API; no suman nada.
import { describe, expect, it } from 'vitest'
import { etiquetaIva, etiquetaOtros, mensajeSinLinea, textoDesglose } from './costoImpuestos'

describe('textos del costo con impuestos (RF-92)', () => {
  it('el mensaje de la API pierde «Línea N:» y empieza con mayúscula', () => {
    expect(mensajeSinLinea('Línea 1: los otros impuestos van de 0 a 100 %.')).toBe('Los otros impuestos van de 0 a 100 %.')
    expect(mensajeSinLinea('Los otros impuestos van de 0 a 100 %.')).toBe('Los otros impuestos van de 0 a 100 %.')
    expect(mensajeSinLinea('')).toBe('')
  })

  it('etiquetas de IVA y de otros impuestos', () => {
    expect(etiquetaIva(2100)).toBe('21 %')
    expect(etiquetaIva(1050)).toBe('10,5 %')
    expect(etiquetaIva(0)).toBe('Sin IVA')
    expect(etiquetaOtros(300)).toBe('3 %')
    expect(etiquetaOtros(1050)).toBe('10,5 %')
  })

  it('CP-75: renglón de la ficha con IVA y otros', () => {
    const r = { netoCentavos: 120_000, ivaCentavos: 25_200, otrosImpuestosCentavos: 3_600, finalCentavos: 148_800 }
    expect(textoDesglose({ netoCentavos: 120_000, ivaPb: 2100, otrosImpuestosPb: 300 }, r)).toBe(
      'Costo final: $1.200 + IVA 21 % ($252) + otros impuestos 3 % ($36).',
    )
  })

  it('sin IVA y sin otros: solo el precio del proveedor', () => {
    const r = { netoCentavos: 120_000, ivaCentavos: 0, otrosImpuestosCentavos: 0, finalCentavos: 120_000 }
    expect(textoDesglose({ netoCentavos: 120_000, ivaPb: 0, otrosImpuestosPb: 0 }, r)).toBe('Costo final: $1.200.')
  })
})
