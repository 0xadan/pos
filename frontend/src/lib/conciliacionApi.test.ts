// HU-12 @PC-5, RF-89, CP-68, CP-69: cliente de la conciliación del mes.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import {
  crearClienteConciliacion,
  descargarPaquete,
  parsearConciliacion,
  urlConciliacion,
  urlCsvComprobantes,
  urlPaquete,
} from './conciliacionApi'
import fixture from './fixtures/conciliacionCP68.json'

describe('parsearConciliacion', () => {
  it('CP-68: mapea el fixture sin perder campos', () => {
    const c = parsearConciliacion(fixture)
    expect(c.mes).toBe('2026-11')
    expect(c.aclaracionTope).toContain('no los ingresos brutos')
    expect(c.cuits[0]).toMatchObject({
      cuit: '20123456789', razonSocial: 'Almacén La Esquina', facturadoCentavos: 128430000, notasCreditoCentavos: 2600000,
      facturadoPorCCentavos: 4850000, cobradoDigitalCentavos: 134180000,
      tope: { topeAnualCentavos: 1020000000, facturado12MesesCentavos: 642000000, nivel: 'normal', porcentajePb: 6300 },
    })
    expect(c.inconsistencias).toHaveLength(5)
    expect(c.inconsistencias[0]).toMatchObject({ tipo: 'cobro_sin_factura', cobroRecibidoId: 17, ventaId: null, acciones: ['facturar', 'marcar_no_es_venta'], pantalla: 'cobros_recibidos' })
    expect(c.inconsistencias[4]).toMatchObject({ tipo: 'monto_distinto', ventaId: 388, ventaNumero: 388, montoComprobanteCentavos: 900000, comprobanteId: 72, pagoId: 33 })
    expect(c.inconsistencias[3]).toMatchObject({ devolucionId: 9 })
    expect(c.devoluciones[0]).toMatchObject({ id: 9, ventaNumero: 362, notaCreditoEstado: null, pagoFacturado: true, digitalDevueltoCentavos: 450000 })
  })
  it('sin listas da [] y un tope null queda null', () => {
    const c = parsearConciliacion({ mes: '2026-11', cuits: [{ cuit: '1', tope: null }] })
    expect(c.inconsistencias).toEqual([])
    expect(c.facturadoEnOtroMes).toEqual([])
    expect(c.notasCredito).toEqual([])
    expect(c.devoluciones).toEqual([])
    expect(c.ultimaConsultaCuentas).toEqual([])
    expect(c.cuits[0].tope).toBeNull()
  })
  it('RF-89: los cobros de cuenta anulados cuya plata entró (0122); sin la lista, []', () => {
    const c = parsearConciliacion({ cobros_anulados: [{ pago_id: 31, cliente_id: 7, cliente_nombre: 'Juan Pérez', cuit: '20123456789', cuenta_nombre: 'Mercado Pago', medio: 'TRANSFERENCIA', monto_centavos: 800_000, cobro_fecha_hora: '2026-12-24T15:00:00.000Z', anulado_fecha_hora: '2026-12-25T15:00:00.000Z' }] })
    expect(c.cobrosAnulados).toEqual([{ pagoId: 31, clienteId: 7, clienteNombre: 'Juan Pérez', cuit: '20123456789', cuentaNombre: 'Mercado Pago', medio: 'TRANSFERENCIA', montoCentavos: 800_000, cobroFechaHora: '2026-12-24T15:00:00.000Z', anuladoFechaHora: '2026-12-25T15:00:00.000Z' }])
    expect(parsearConciliacion({}).cobrosAnulados).toEqual([])
  })
  it('estado de la NC desconocido queda null', () => {
    const c = parsearConciliacion({ devoluciones: [{ id: 1, nota_credito_estado: 'trabada' }, { id: 2, nota_credito_estado: 'raro' }] })
    expect(c.devoluciones.map((d) => d.notaCreditoEstado)).toEqual(['trabada', null])
  })
})

describe('URLs', () => {
  it('piden exactamente lo del contrato', () => {
    expect(urlConciliacion('2026-11')).toBe('/api/fiscal/conciliacion?mes=2026-11')
    expect(urlConciliacion('2026-11', '20123456789')).toBe('/api/fiscal/conciliacion?mes=2026-11&cuit=20123456789')
    expect(urlCsvComprobantes('2026-11', '20123456789')).toBe('/api/fiscal/exportacion/comprobantes?mes=2026-11&cuit=20123456789')
    expect(urlPaquete('2026-11')).toBe('/api/fiscal/exportacion/paquete?mes=2026-11')
    expect(urlPaquete('2026-11', '20123456789')).toBe('/api/fiscal/exportacion/paquete?mes=2026-11&cuit=20123456789')
  })
})

describe('cliente', () => {
  it('obtener hace un GET al contrato', async () => {
    const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => new Response(JSON.stringify(fixture), { status: 200, headers: { 'Content-Type': 'application/json' } }))
    const cli = crearClienteConciliacion(crearApi({ fetch: f as unknown as typeof fetch }))
    const c = await cli.obtener('2026-11', '20123456789')
    expect(String(f.mock.calls[0][0])).toBe('/api/fiscal/conciliacion?mes=2026-11&cuit=20123456789')
    expect((f.mock.calls[0][1] as RequestInit).method).toBe('GET')
    expect(c.cuits).toHaveLength(1)
  })
  it('el 400 del backend llega como ErrorApi con su mensaje', async () => {
    const f = vi.fn(async () => new Response(JSON.stringify({ error: { codigo: 'datos_invalidos', mensaje: 'Elegí un mes' } }), { status: 400, headers: { 'Content-Type': 'application/json' } }))
    const cli = crearClienteConciliacion(crearApi({ fetch: f as unknown as typeof fetch }))
    await expect(cli.obtener('2026-13')).rejects.toMatchObject({ estado: 400, codigo: 'datos_invalidos', message: 'Elegí un mes' })
  })
})

describe('descargarPaquete (CP-69)', () => {
  it('lee el nombre de Content-Disposition', async () => {
    const f = vi.fn(async () => new Response('zip', { status: 200, headers: { 'Content-Type': 'application/zip', 'Content-Disposition': 'attachment; filename="paquete-contador-2026-11.zip"' } }))
    const r = await descargarPaquete(f as unknown as typeof fetch, urlPaquete('2026-11'))
    expect(r.nombre).toBe('paquete-contador-2026-11.zip')
    expect(await r.blob.text()).toBe('zip')
  })
  it('con 500 tira ErrorApi', async () => {
    const f = vi.fn(async () => new Response('boom', { status: 500 }))
    await expect(descargarPaquete(f as unknown as typeof fetch, urlPaquete('2026-11'))).rejects.toBeInstanceOf(ErrorApi)
  })
})
