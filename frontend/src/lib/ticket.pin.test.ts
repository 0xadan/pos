// RF-77, RN-21, CP-20, T-PC4-02 tanda 2: `POST /api/caja/ticket/cobrar` lleva `pin` (cobro digital Manual con un
// Cajero) y el 409 `pin_requerido` llega como ErrorApi sin reintento automático. Guarda de regresión: el campo
// ya existe en ticket.ts; lo nuevo (el reintento con la ventanita) vive en cobroCajaPuro y en la caja.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteTicket } from './ticket'

const PEDIDO = { pagos: [{ medio: 'TRANSFERENCIA' as const, montoCentavos: 125_050, cuentaCobroId: 3 }] }

function cliente(r: Response) {
  const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => r)
  return { f, c: crearClienteTicket(crearApi({ fetch: f as unknown as typeof fetch })) }
}

describe('cobrar: 409 pin_requerido', () => {
  it('sin reintentar solo y con el texto del contrato', async () => {
    const { f, c } = cliente(
      new Response(JSON.stringify({ error: { codigo: 'pin_requerido', mensaje: 'Ingresá el PIN del Dueño para confirmar el cobro a mano.' } }), { status: 409, headers: { 'Content-Type': 'application/json' } }),
    )
    const e = await c.cobrar(PEDIDO).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect(e).toMatchObject({ codigo: 'pin_requerido', estado: 409, message: 'Ingresá el PIN del Dueño para confirmar el cobro a mano.' })
    expect(f).toHaveBeenCalledTimes(1)
    expect('pin' in JSON.parse(String(f.mock.calls[0][1]?.body))).toBe(false)
  })
})
