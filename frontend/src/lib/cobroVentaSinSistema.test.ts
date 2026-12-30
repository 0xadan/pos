// RN-23.7, RN-28.7 @AND-2 (T-AND2-04): el motivo que frena un cobro por las ventas sin sistema.
import { describe, expect, it } from 'vitest'
import { etiquetaMotivoARevisar, motivoARevisarDeJSON } from './cobrosFacturacion'
import { rotuloAccion } from './auditoriaVista'

describe('motivo «venta_sin_sistema»', () => {
  it('lo reconoce y lo explica', () => {
    expect(motivoARevisarDeJSON('venta_sin_sistema')).toBe('venta_sin_sistema')
    expect(etiquetaMotivoARevisar('venta_sin_sistema')).toBe('Puede ser de una venta hecha sin sistema')
  })
  it('la auditoría nombra el pase', () => {
    expect(rotuloAccion('VENTAS_CONTINGENCIA_PASADAS')).toBe('Ventas sin sistema pasadas a la caja')
  })
})
