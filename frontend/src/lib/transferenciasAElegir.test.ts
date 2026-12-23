// RN-23.3 (M18, ADR 0084): elegir a qué transferencia corresponde un pago.
import { describe, expect, it, vi } from 'vitest'
import type { Api } from './api'
import { elegirTransferencia, listarTransferenciasAElegir, tituloTransferencia } from './transferenciasAElegir'

function apiFalsa(respuesta: unknown) {
  const pedir = vi.fn().mockResolvedValue(respuesta)
  return { api: { pedir } as unknown as Api, pedir }
}

describe('transferencias a elegir', () => {
  it('lee la lista', async () => {
    const { api } = apiFalsa({
      transferencias: [
        { pago_id: 1, numero_ticket: 41, cliente: '', cuenta_nombre: 'MP', monto_centavos: 350000, creado: 'x', candidatos: [
          { id: 9, operacion_id: '6001', fecha_pago: 'y', estado: 'AFacturar', comprobante: { estado: 'Facturado' } },
          { id: 10, operacion_id: '6002', fecha_pago: 'y', estado: 'AFacturar', comprobante: { estado: 'Descartado' } },
          { id: 11, operacion_id: '6003', fecha_pago: 'y', estado: 'ARevisar', comprobante: null },
        ] },
        { pago_id: 2, numero_ticket: null, cliente: 'Rosa', cuenta_nombre: 'MP', monto_centavos: 1, creado: 'x', candidatos: null },
      ],
    })
    const l = await listarTransferenciasAElegir(api)
    expect(l[0]).toMatchObject({ pagoId: 1, montoCentavos: 350000, candidatos: [{ id: 9, operacionId: '6001', fechaPago: 'y' }, { id: 10 }, { id: 11 }] })
    expect(l[0]?.candidatos.map((c) => c.factura)).toEqual(['ya tiene factura', 'su factura se descartó: no se hace otra', 'todavía sin factura'])
    expect(l.map(tituloTransferencia)).toEqual(['Ticket 41', 'Pago de cuenta de Rosa'])
  })

  it('manda la elegida o «ninguna», nunca vacío', async () => {
    const { api, pedir } = apiFalsa({ ok: true })
    await elegirTransferencia(api, 1, 9)
    await elegirTransferencia(api, 1, null)
    expect(pedir.mock.calls).toEqual([
      ['POST', '/api/transferencias-a-elegir/1', { cobro_id: 9 }],
      ['POST', '/api/transferencias-a-elegir/1', { ninguna: true }],
    ])
  })
})
