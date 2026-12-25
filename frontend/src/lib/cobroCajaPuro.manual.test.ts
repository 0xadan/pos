// RF-77, RN-21, CP-20, T-PC4-02 tanda 2: cobro digital en modo Manual con un Cajero operando. El backend contesta
// 409 `pin_requerido` («Ingresá el PIN del Dueño para confirmar el cobro a mano.») y la caja abre la ventanita
// con «Cobro a mano de $X» y reenvía el MISMO pedido con `pin` (nunca a ciegas: es el mismo pedido, no uno nuevo).
//
// Contrato (frontend/src/lib/cobroCajaPuro.ts):
//   export function montoCobroManual(pagos: readonly TramoCobroPedido[]): number
//     suma de los tramos TRANSFERENCIA, QR y TARJETA; el efectivo y el fiado no cuentan.
//   export function esCobroManualSinPin(e: unknown): boolean
//     ErrorApi 409 con codigo 'pin_requerido'.
//   export function pedidoConPin(p: PedidoCobrar, pin: string): PedidoCobrar   // copia con pin; no muta
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import { abreCobroAMano, esCobroManualSinPin, montoCobroManual, pedidoConPin } from './cobroCajaPuro'
import type { PedidoCobrar } from './ticket'

describe('montoCobroManual (la cifra de «Cobro a mano de $X»)', () => {
  it('suma solo los tramos digitales: 1.250,50 de transferencia + 300 de QR, sin el efectivo', () => {
    expect(
      montoCobroManual([
        { medio: 'EFECTIVO', montoCentavos: 500_000 },
        { medio: 'TRANSFERENCIA', montoCentavos: 100_050, cuentaCobroId: 1 },
        { medio: 'TARJETA', montoCentavos: 25_000, cuentaCobroId: 2 },
        { medio: 'QR', montoCentavos: 30_000, cuentaCobroId: 1 },
        { medio: 'FIADO', montoCentavos: 10_000 },
      ]),
    ).toBe(155_050)
  })
  it('sin tramos digitales es 0', () => {
    expect(montoCobroManual([{ medio: 'EFECTIVO', montoCentavos: 100 }])).toBe(0)
    expect(montoCobroManual([])).toBe(0)
  })
})

describe('esCobroManualSinPin', () => {
  it('solo el 409 pin_requerido', () => {
    expect(esCobroManualSinPin(new ErrorApi('pin_requerido', 'Ingresá el PIN del Dueño para confirmar el cobro a mano.', 409))).toBe(true)
    expect(esCobroManualSinPin(new ErrorApi('pin_incorrecto', 'PIN incorrecto.', 403))).toBe(false)
    expect(esCobroManualSinPin(new ErrorApi('sin_permiso', 'x', 403))).toBe(false)
    expect(esCobroManualSinPin(new Error('x'))).toBe(false)
  })
})

describe('pedidoConPin', () => {
  it('conserva todo el pedido y agrega el pin sin mutar el original', () => {
    const p: PedidoCobrar = {
      pagos: [{ medio: 'TRANSFERENCIA', montoCentavos: 125_050, cuentaCobroId: 3 }],
      imprimir: true,
    }
    const q = pedidoConPin(p, '1234')
    expect(q).toEqual({ ...p, pin: '1234' })
    expect(p.pin).toBeUndefined()
    expect(q.pagos).toBe(p.pagos)
  })
})

// RN-14 (auditoría I59): una cuenta «solo Point» no queda habilitada a mano si Mercado Pago ya cerró la orden.
describe('abreCobroAMano', () => {
  const soloPoint = { admiteTarjetaManual: false }

  it('«solo Point»: solo mientras la orden sigue sin cerrar', () => {
    expect(abreCobroAMano({ medio: 'POINT', estado: 'Timeout' }, soloPoint)).toBe(true)
    for (const estado of ['Cancelado', 'Rechazado', 'Vencido'] as const) expect(abreCobroAMano({ medio: 'POINT', estado }, soloPoint)).toBe(false)
  })

  it('una cuenta que cobra a mano, el QR y la transferencia siguen como siempre', () => {
    expect(abreCobroAMano({ medio: 'POINT', estado: 'Cancelado' }, { admiteTarjetaManual: true })).toBe(true)
    expect(abreCobroAMano({ medio: 'POINT', estado: 'Cancelado' }, undefined)).toBe(true)
    expect(abreCobroAMano({ medio: 'QR', estado: 'Timeout' }, soloPoint)).toBe(true)
    expect(abreCobroAMano({ medio: 'TRANSFERENCIA', estado: 'Cancelado' }, soloPoint)).toBe(true)
  })
})
