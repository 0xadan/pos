// RF-92 CP-75 (T-PC6-20, tanda 4a): textos del modal «Costo de …» y del renglón de desglose de la ficha. Solo arman
// texto con lo que devolvió la API; no suman nada.
import { describe, expect, it } from 'vitest'
import { etiquetaIva, etiquetaOtros, mensajeSinLinea } from './costoImpuestos'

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
})
