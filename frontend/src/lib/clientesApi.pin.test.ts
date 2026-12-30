// RF-21, RF-77, RN-21, CP-20, T-PC4-02 tanda 2: `POST /api/clientes/{id}/pagos` suma `pin` opcional (cobro de
// cuenta digital en modo Manual con un Cajero). Sin `pin` el cuerpo queda como hoy; con `pin` (también vacío,
// que es el Dueño verificado) viaja tal cual. El 409 `pin_requerido` llega como ErrorApi.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteClientesApi } from './clientesApi'

const PAGO_JSON = {
  cliente: { id: 7, nombre: 'Juan', telefono: null, doc_nro: null, limite_centavos: 0, saldo_centavos: 74_950, estado_deuda: 'dentro_limite', activo: true, created_at: '2026-12-02T00:30:00.000Z', updated_at: '2026-12-02T00:30:00.000Z', deleted_at: null },
  movimiento: { id: 2, cliente_id: 7, venta_id: null, turno_id: 3, usuario_id: 1, tipo: 'PAGO', monto_centavos: -125_050, facturado: false, nota: null, fecha_hora: '2026-12-02T00:35:00.000Z', created_at: '2026-12-02T00:35:00.000Z' },
  pago: { id: 9, venta_id: null, movimiento_cc_id: 2, devolucion_id: null, turno_id: 3, medio: 'TRANSFERENCIA', monto_centavos: 125_050, vuelto_centavos: 0, estado: 'APROBADO', created_at: '2026-12-02T00:35:00.000Z' },
  efectivo_recibido_centavos: null,
  saldo_anterior_centavos: 200_000,
  saldo_actual_centavos: 74_950,
}

function respuesta(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function clienteCon(...rs: Response[]) {
  const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => {
    const r = rs.shift()
    if (r === undefined) throw new Error('sin respuestas')
    return r
  })
  return { f, api: crearClienteClientesApi(crearApi({ fetch: f as unknown as typeof fetch })) }
}

const cuerpoDe = (f: ReturnType<typeof clienteCon>['f'], i: number): Record<string, unknown> =>
  JSON.parse(String(f.mock.calls[i][1]?.body)) as Record<string, unknown>

const PAGO = { montoCentavos: 125_050, medio: 'TRANSFERENCIA' as const, cuentaCobroId: 3 }

describe('registrarPago con pin', () => {
  it('manda el pin del Dueño en el mismo pedido', async () => {
    const { f, api } = clienteCon(respuesta(200, PAGO_JSON))
    await api.registrarPago(7, { claveSolicitud: 'k-1', ...PAGO, pin: '1234' })
    expect(f.mock.calls[0][0]).toBe('/api/clientes/7/pagos')
    expect(cuerpoDe(f, 0)).toMatchObject({ monto_centavos: 125_050, pin: '1234' })
  })
  it('pin vacío (Dueño verificado) viaja vacío; sin pin no hay clave', async () => {
    const { f, api } = clienteCon(respuesta(200, PAGO_JSON), respuesta(200, PAGO_JSON))
    await api.registrarPago(7, { claveSolicitud: 'k-1', ...PAGO, pin: '' })
    await api.registrarPago(7, { claveSolicitud: 'k-1', ...PAGO })
    expect(cuerpoDe(f, 0).pin).toBe('')
    expect('pin' in cuerpoDe(f, 1)).toBe(false)
  })
  it('409 pin_requerido llega como ErrorApi con el texto del backend (el cobro no se reintenta solo)', async () => {
    const { f, api } = clienteCon(respuesta(409, { error: { codigo: 'pin_requerido', mensaje: 'Ingresá el PIN del Dueño para confirmar el cobro a mano.' } }))
    const e = await api.registrarPago(7, { claveSolicitud: 'k-1', ...PAGO }).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect(e).toMatchObject({ codigo: 'pin_requerido', estado: 409, message: 'Ingresá el PIN del Dueño para confirmar el cobro a mano.' })
    expect(f).toHaveBeenCalledTimes(1)
  })
})

// RN-03, RN-23, T-NUE-155: lo que se vio y el PIN del Dueño llegan al servidor; sin ellos el cuerpo queda como antes.
describe('transferencia repetida', () => {
  it('cobrar a mano manda las que se vieron', async () => {
    const { f, api } = clienteCon(respuesta(200, PAGO_JSON), respuesta(200, PAGO_JSON))
    await api.registrarPago(7, { claveSolicitud: 'k-1', ...PAGO, transferenciasVistas: ['pago-1'] })
    await api.registrarPago(7, { claveSolicitud: 'k-1', ...PAGO, transferenciasVistas: [] })
    expect(cuerpoDe(f, 0).transferencias_vistas).toEqual(['pago-1'])
    expect('transferencias_vistas' in cuerpoDe(f, 1)).toBe(false)
  })
  it('confirmar la espera manda las que se vieron y el PIN', async () => {
    const { f, api } = clienteCon(respuesta(201, PAGO_JSON), respuesta(200, PAGO_JSON))
    await api.confirmarEsperaCC(7, 4, 9, ['pago-1'], '1234')
    await api.confirmarEsperaCC(7, 4, 9)
    expect(f.mock.calls[0][0]).toBe('/api/clientes/7/transferencia/4/confirmar')
    expect(cuerpoDe(f, 0)).toEqual({ pago_mp_id: 9, transferencias_vistas: ['pago-1'], pin: '1234' })
    expect(cuerpoDe(f, 1)).toEqual({ pago_mp_id: 9 })
  })
})
