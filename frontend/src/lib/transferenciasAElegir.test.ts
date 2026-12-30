// RN-23.3 (M18, ADR 0084): elegir a qué transferencia corresponde un pago.
import { describe, expect, it, vi } from 'vitest'
import type { Api } from './api'
import { elegirTransferencia, listarTransferenciasAElegir, textosElegir, tituloTransferencia } from './transferenciasAElegir'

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
          { id: 12, operacion_id: '6004', fecha_pago: 'y', estado: 'AFacturar', comprobante: null, medio: 'qr', nombre_pagador: 'Laura M.', cuenta_nombre: 'MP Verdulería', monto_centavos: 360000 },
        ] },
        { pago_id: 2, numero_ticket: null, cliente: 'Rosa', cuenta_nombre: 'MP', monto_centavos: 1, creado: 'x', candidatos: null },
      ],
    })
    const l = await listarTransferenciasAElegir(api)
    expect(l[0]).toMatchObject({ pagoId: 1, montoCentavos: 350000, candidatos: [{ id: 9, operacionId: '6001', fechaPago: 'y', otraCuenta: '', montoCentavos: 350000 }, { id: 10 }, { id: 11 }, { id: 12 }] })
    expect(l[0]?.candidatos[3]).toMatchObject({ detalle: 'Pago con QR de Laura M.', otraCuenta: 'MP Verdulería', montoCentavos: 360000 })
    expect(l[0]?.candidatos.map((c) => c.factura)).toEqual(['Ya facturada', 'Su factura se descartó: no se hace otra', 'Todavía sin factura', 'Factura pedida'])
    expect(l.map(tituloTransferencia)).toEqual(['Ticket 41', 'Pago de cuenta de Rosa'])
  })

  // RN-21 (auditoría 2026-12-26, B-024 y F-018): el PIN del Dueño viaja en el mismo pedido; vacío con el Dueño verificado.
  it('manda la elegida o «ninguna», nunca vacío, con el PIN del Dueño', async () => {
    const { api, pedir } = apiFalsa({ ok: true })
    await elegirTransferencia(api, 1, 9, '7391')
    await elegirTransferencia(api, 1, null, '')
    expect(pedir.mock.calls).toEqual([
      ['POST', '/api/transferencias-a-elegir/1', { cobro_id: 9, pin: '7391' }],
      ['POST', '/api/transferencias-a-elegir/1', { ninguna: true, pin: '' }],
    ])
  })
})

// T-AND2-04, RN-28.5: una venta hecha sin sistema espera su cobro acá, aparezca o no.
describe('venta sin sistema', () => {
  const t = (candidatos: object[], sinSistema = true) => ({ pagoId: 1, numeroTicket: 1302, cliente: '', cuentaNombre: 'MP', montoCentavos: 1, creado: '', candidatos, sinSistema }) as never
  it('con cobros pregunta cuál; sin ninguno dice que no apareció', () => {
    expect(textosElegir(t([{}]))).toMatchObject({ titulo: 'Ticket 1302, vendido sin sistema: ¿cuál es su cobro?', ninguna: 'Ninguno de estos: se factura aparte' })
    expect(textosElegir(t([]))).toMatchObject({ titulo: 'Ticket 1302, vendido sin sistema: no apareció su cobro', ninguna: 'Facturarla igual: la plata entró y no figura entre los cobros' })
    expect(textosElegir(t([{}], false)).titulo).toBe('Ticket 1302: ¿cuál es su cobro?')
  })
})
