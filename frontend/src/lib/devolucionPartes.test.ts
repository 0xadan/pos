// «Confirmé en Mercado Pago que no salió» (ADR 0094, RN-21).
import { describe, expect, it, vi } from 'vitest'
import type { Api } from './api'
import { crearClienteDevolucionPartes, sinResolver } from './devolucionPartes'

describe('noSalio', () => {
  it('manda el PIN y la parte queda para dar a mano', async () => {
    const pedir = vi.fn(async () => ({ id: 4, venta_numero_ticket: 9, medio: 'QR', cuenta_nombre: 'MP', monto_centavos: 500, estado: 'A_MANO' }))
    const d = await crearClienteDevolucionPartes({ pedir } as unknown as Api).noSalio(4, '1234')
    expect(pedir).toHaveBeenCalledWith('POST', '/api/caja/devoluciones-tramo/4/no-salio', { pin: '1234' })
    expect(sinResolver([d])).toHaveLength(1)
  })
})
