// T-DIS-07 tanda 3 (D11): estado visual del botón «Pagos que no pasaron por la caja».
// RF-80 RN-23 CP-51 @PC-2 HU-02 "Cobros recibidos sin venta".
//
// Contrato esperado en frontend/src/lib/cobrosRecibidos.ts:
//   estadoBotonCobros(pendientes: number, resaltados: number): 'reposo' | 'iluminado'
//   (cantidades; iluminado = hay al menos un cobro resaltado, los 15 s de RESALTE_MS; D11)
import { describe, expect, it } from 'vitest'
import { estadoBotonCobros } from './cobrosRecibidos'

describe('estadoBotonCobros (D11)', () => {
  it('sin cobros pendientes ni resaltados: reposo', () => {
    expect(estadoBotonCobros(0, 0)).toBe('reposo')
  })
  it('pendientes sin resaltar (pasaron los 15 s): reposo con la píldora', () => {
    expect(estadoBotonCobros(3, 0)).toBe('reposo')
  })
  it('con cobros resaltados: iluminado', () => {
    expect(estadoBotonCobros(3, 3)).toBe('iluminado')
    expect(estadoBotonCobros(5, 2)).toBe('iluminado')
  })
  it('un resaltado aislado alcanza para iluminar', () => {
    expect(estadoBotonCobros(0, 1)).toBe('iluminado')
  })
})
