// T-PC5-06 tanda 2: cliente HTTP de comisiones. RN-26, RN-21.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteComisiones } from './comisionesApi'

const PIN = '7391'

function armar(estado: number, cuerpo: unknown) {
  const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } }))
  const c = crearClienteComisiones(crearApi({ fetch: f as unknown as typeof fetch }))
  const llamada = () => {
    const [url, init] = f.mock.calls[0]
    return { url: String(url), metodo: init?.method, cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) }
  }
  return { c, llamada }
}

// Misma forma que `comisionSalida` (backend/.../http/comisiones.go).
const FILA = { id: 5, medio: 'TARJETA', cuotas: 6, comision_pb: 2250, vigente_desde: '2026-12-01T03:00:00Z', usuario_id: 1, created_at: '2026-11-28T13:14:00Z' }
const INFORMADA = { medio: 'QR', cuotas: null, pagos: 23, monto_centavos: 23000000, comision_centavos: 276000, promedio_pb: 120, cargada_pb: 80, desde: '2026-12-07T12:00:00.000Z', avisar: true }
const FILA_QR = { id: 6, medio: 'QR', cuotas: null, comision_pb: 99, vigente_desde: '2026-12-01T03:00:00Z', usuario_id: 1, created_at: '2026-11-28T13:15:00Z' }

describe('comisiones por cuenta', () => {
  it('el GET se mapea entero', async () => {
    const { c, llamada } = armar(200, { vigentes: [FILA_QR], historial: [FILA, FILA_QR] })
    const r = await c.listar(7)
    expect(llamada()).toMatchObject({ url: '/api/cuentas-cobro/7/comisiones', metodo: 'GET' })
    expect(r.vigentes).toEqual([{ id: 6, medio: 'QR', cuotas: null, comisionPb: 99, vigenteDesde: '2026-12-01T03:00:00Z', usuarioId: 1, createdAt: '2026-11-28T13:15:00Z' }])
    expect(r.historial[0]).toEqual({ id: 5, medio: 'TARJETA', cuotas: 6, comisionPb: 2250, vigenteDesde: '2026-12-01T03:00:00Z', usuarioId: 1, createdAt: '2026-11-28T13:14:00Z' })
  })
  // RN-26, CP-92: lo que informa Mercado Pago.
  it('las informadas se mapean enteras', async () => {
    const { c } = armar(200, { vigentes: [], historial: [], informadas: [INFORMADA, { ...INFORMADA, medio: 'TARJETA', cuotas: 6, cargada_pb: null, avisar: false }] })
    const { informadas } = await c.listar(7)
    expect(informadas[0]).toEqual({ medio: 'QR', cuotas: null, pagos: 23, montoCentavos: 23000000, comisionCentavos: 276000, promedioPb: 120, cargadaPb: 80, desde: '2026-12-07T12:00:00.000Z', avisar: true })
    expect(informadas[1]).toMatchObject({ medio: 'TARJETA', cuotas: 6, cargadaPb: null, avisar: false })
  })
  it('listas nulas dan vacías', async () => {
    const { c } = armar(200, { vigentes: null, historial: null })
    expect(await c.listar(7)).toEqual({ vigentes: [], historial: [], informadas: [] })
  })
  it('POST exacto: QR con 99', async () => {
    const { c, llamada } = armar(201, FILA_QR)
    await c.cargar(7, { medio: 'QR', cuotas: null, comisionPb: 99, vigenteDesde: null }, PIN)
    expect(llamada()).toEqual({ url: '/api/cuentas-cobro/7/comisiones', metodo: 'POST', cuerpo: { medio: 'QR', cuotas: null, comision_pb: 99, vigente_desde: null, pin: PIN } })
  })
  it('POST: Tarjeta con 6 cuotas y fecha', async () => {
    const { c, llamada } = armar(201, FILA)
    await c.cargar(7, { medio: 'TARJETA', cuotas: 6, comisionPb: 2250, vigenteDesde: '2026-11-01' }, PIN)
    expect(llamada().cuerpo).toEqual({ medio: 'TARJETA', cuotas: 6, comision_pb: 2250, vigente_desde: '2026-11-01', pin: PIN })
  })
  it('fecha vacía manda null', async () => {
    const { c, llamada } = armar(201, FILA_QR)
    await c.cargar(7, { medio: 'QR', cuotas: null, comisionPb: 99, vigenteDesde: '' }, '')
    expect(llamada().cuerpo.vigente_desde).toBeNull()
  })
  it('el 400 conserva el mensaje', async () => {
    const { c } = armar(400, { error: { codigo: 'datos_invalidos', mensaje: 'La comisión va de 0 % a 100 %.' } })
    const e = await c.cargar(7, { medio: 'QR', cuotas: null, comisionPb: 99, vigenteDesde: null }, PIN).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).message).toBe('La comisión va de 0 % a 100 %.')
  })
})
