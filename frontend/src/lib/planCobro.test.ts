// RF-06 (propuesta 0142; auditoría 2026-12-26, N-21): a dónde vuelve la caja cuando un pago digital no entra.
// «Si un pago falla, vence o se cancela, la caja vuelve al cobro con todo lo anotado.»
import { describe, expect, it } from 'vitest'
import { retomarPlan, textoAnotado, vuelveAlCobro, type PagoPlan, type PlanCobro } from './planCobro'
import type { TramoEd } from './tramosCobro'

const tramo = (id: number, medio: TramoEd['medio']): TramoEd => ({
  id, medio, monto: '', recibido: '', cuentaId: null, marca: '', cuotas: '1', recargoPct: '', lote: '', cupon: '', ultimos4: '',
  forzarManual: false, cuentaManual: false,
})
const pago = (id: number, medio: TramoEd['medio'], montoCentavos: number): PagoPlan => ({ tramo: tramo(id, medio), montoCentavos })
const plan = (pagos: PagoPlan[], pedidoId: number | null, aCobrarCentavos: number): PlanCobro => ({
  ventaId: 7, aCobrarCentavos, pagos, pedidoId, visibleId: pedidoId,
  datos: { docTipo: 96, docNro: '', condicionIva: '', cuitFactura: '', cuentasConfirmadas: [], cuitsCConfirmados: [], imprimir: null },
})

describe('vuelveAlCobro (N-21)', () => {
  it('un solo pago por todo el ticket que no entra: vuelve al ticket (ADR 0030)', () => {
    expect(vuelveAlCobro(plan([pago(1, 'QR', 1_300_000)], 1, 1_300_000), false)).toBe(false)
    expect(vuelveAlCobro(null, false)).toBe(false)
  })

  it('con otro pago anotado: vuelve al cobro', () => {
    expect(vuelveAlCobro(plan([pago(1, 'QR', 600_000), pago(2, 'EFECTIVO', 700_000)], 1, 1_300_000), false)).toBe(true)
  })

  it('con una parte ya cobrada: vuelve al cobro aunque no quede otro pago anotado', () => {
    // Entró el primer QR ($6.000) y el segundo ($7.000) se pidió solo: es el único del plan.
    const segundo = plan([pago(2, 'QR', 700_000)], 2, 700_000)
    expect(textoAnotado(segundo)).toBe('')
    expect(vuelveAlCobro(segundo, true)).toBe(true)
    expect(vuelveAlCobro(null, true)).toBe(true)
  })

  it('al volver, el pago que no entró sigue anotado', () => {
    const segundo = plan([pago(2, 'QR', 700_000)], 2, 700_000)
    expect(retomarPlan(segundo, 700_000)).toEqual({ pagos: segundo.pagos, seguir: false })
  })
})
