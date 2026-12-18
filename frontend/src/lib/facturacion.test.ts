// RF-10 RN-01 RN-16 RF-77 ADR 0028 @PC-3 HU-08 (T-PC3-04, tanda 3): lógica y contrato HTTP de la factura en caja.
//   - necesitaCuitFactura (lib/cobro.ts): true solo con C + parte efectivo/fiado > 0 + más de 1 CUIT apto
//   - alternarFactura (lib/ticket.ts): PUT /api/caja/ticket/factura {facturar} → {venta, cuits}; mapea facturarManual
//   - cobrar con cuitFactura → cuit_factura en el cuerpo; sin cuitFactura no se manda la clave
//   - registrarPago (lib/clientesApi.ts) de Alt+W: por defecto EFECTIVO; QR/Transferencia piden cuenta; Tarjeta pide
//     marca, cuotas, lote y cupón (sin recargo) — validación local sin llamar a la red
// Importes en centavos enteros ($5.000 = 500.000). Sin red ni DOM.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteClientesApi } from './clientesApi'
import { necesitaCuitFactura } from './cobro'
import { crearClienteTicket } from './ticket'

function respuesta(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function fetchFalso(...respuestas: Array<Response | Error>) {
  return vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) => {
    const r = respuestas.shift()
    if (r === undefined) throw new Error('fetch falso sin respuestas')
    if (r instanceof Error) throw r
    return r
  })
}

const api = (f: ReturnType<typeof fetchFalso>) => crearApi({ fetch: f as unknown as typeof fetch })

const VENTA_JSON = {
  id: 10,
  numero_ticket: 1,
  turno_id: 2,
  estado: 'EnCurso',
  fecha_hora: '2026-12-02T00:30:00.000Z',
  total_bruto_centavos: 2_000_000,
  ajustes_centavos: 0,
  total_final_centavos: 2_000_000,
  unidades: 1,
  ultimo_item_id: 1,
  facturar_manual: true,
  items: [
    {
      id: 1,
      producto_id: 7,
      tipo: 'PRODUCTO',
      descripcion: 'Yerba',
      cantidad_milesimas: 1000,
      unidades_por_pack: 1,
      precio_unitario_centavos: 2_000_000,
      importe_centavos: 2_000_000,
    },
  ],
}

describe('necesitaCuitFactura (RN-16, dec. 3)', () => {
  const base = { facturar: true, efectivoCentavos: 700_000, fiadoCentavos: 0, cuitsAptos: 2 }
  it('true: con C, efectivo y más de un CUIT apto', () => {
    expect(necesitaCuitFactura(base)).toBe(true)
  })
  it('true: con C y solo fiado', () => {
    expect(necesitaCuitFactura({ ...base, efectivoCentavos: 0, fiadoCentavos: 500_000 })).toBe(true)
  })
  it('false: sin C', () => {
    expect(necesitaCuitFactura({ ...base, facturar: false })).toBe(false)
  })
  it('false: con C pero todo digital (efectivo y fiado en 0)', () => {
    expect(necesitaCuitFactura({ ...base, efectivoCentavos: 0, fiadoCentavos: 0 })).toBe(false)
  })
  it('false: con un solo CUIT apto (va automático) o ninguno', () => {
    expect(necesitaCuitFactura({ ...base, cuitsAptos: 1 })).toBe(false)
    expect(necesitaCuitFactura({ ...base, cuitsAptos: 0 })).toBe(false)
  })
})

describe('ticket API: alternarFactura y cuitFactura (T-PC3-04)', () => {
  it('PUT /api/caja/ticket/factura manda facturar y mapea ticket y CUIT aptos', async () => {
    const f = fetchFalso(
      respuesta(200, {
        venta: VENTA_JSON,
        cuits: [
          { cuit: '20123456786', razon_social: 'Almacén A' },
          { cuit: '27123456780', razon_social: 'Almacén B' },
        ],
      }),
      respuesta(200, { venta: { ...VENTA_JSON, facturar_manual: false }, cuits: [] }),
    )
    const c = crearClienteTicket(api(f))
    const r = await c.alternarFactura!(true)
    expect(f.mock.calls[0][0]).toBe('/api/caja/ticket/factura')
    expect(f.mock.calls[0][1]?.method).toBe('PUT')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({ facturar: true })
    expect(r.venta.facturarManual).toBe(true)
    expect(r.cuits).toEqual([
      { cuit: '20123456786', razonSocial: 'Almacén A' },
      { cuit: '27123456780', razonSocial: 'Almacén B' },
    ])
    const apagada = await c.alternarFactura!(false)
    expect(JSON.parse(String(f.mock.calls[1][1]?.body))).toEqual({ facturar: false })
    expect(apagada.venta.facturarManual).toBe(false)
  })

  it('propaga el error «No hay un CUIT listo para facturar.» (409) sin reintentar', async () => {
    const f = fetchFalso(respuesta(409, { error: { codigo: 'sin_cuit_facturable', mensaje: 'No hay un CUIT listo para facturar.' } }))
    const c = crearClienteTicket(api(f))
    await expect(c.alternarFactura!(true)).rejects.toMatchObject({ codigo: 'sin_cuit_facturable' })
    expect(f).toHaveBeenCalledTimes(1)
  })

  it('cobrar manda cuit_factura solo si se eligió', async () => {
    const cobro = {
      venta: { ...VENTA_JSON, estado: 'Confirmada' },
      pagos: [],
      vuelto_centavos: 0,
      efectivo_recibido_centavos: 2_000_000,
      imprimir: false,
    }
    const f = fetchFalso(respuesta(200, cobro), respuesta(200, cobro))
    const c = crearClienteTicket(api(f))
    const pagos = [{ medio: 'EFECTIVO' as const, montoCentavos: 2_000_000, efectivoRecibidoCentavos: 2_000_000 }]
    await c.cobrar!({ pagos, cuitFactura: '27123456780' })
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toMatchObject({ cuit_factura: '27123456780' })
    await c.cobrar!({ pagos })
    expect(JSON.parse(String(f.mock.calls[1][1]?.body))).not.toHaveProperty('cuit_factura')
  })
})

const CLIENTE_JSON = {
  id: 7,
  nombre: 'Juan Pérez',
  telefono: null,
  doc_nro: null,
  limite_centavos: 2_000_000,
  saldo_centavos: 300_000,
  estado_deuda: 'dentro_limite',
  activo: true,
  created_at: '2026-12-02T00:30:00.000Z',
  updated_at: '2026-12-02T00:30:00.000Z',
  deleted_at: null,
}

function cobroCC(medio: string) {
  return {
    cliente: CLIENTE_JSON,
    movimiento: {
      id: 9,
      cliente_id: 7,
      venta_id: null,
      turno_id: 2,
      usuario_id: 1,
      tipo: 'PAGO',
      monto_centavos: -500_000,
      facturado: false,
      nota: null,
      fecha_hora: '2026-12-02T01:00:00.000Z',
      created_at: '2026-12-02T01:00:00.000Z',
    },
    pago: {
      id: 4,
      venta_id: null,
      movimiento_cc_id: 9,
      turno_id: 2,
      medio,
      monto_centavos: 500_000,
      vuelto_centavos: 0,
      estado: 'APROBADO',
      created_at: '2026-12-02T01:00:00.000Z',
    },
    efectivo_recibido_centavos: 0,
    saldo_anterior_centavos: 800_000,
    saldo_actual_centavos: 300_000,
  }
}

describe('clientesApi.registrarPago: Alt+W con medio (T-PC3-04, RF-77)', () => {
  const cli = (f: ReturnType<typeof fetchFalso>) => crearClienteClientesApi(api(f))

  it('sin medio manda EFECTIVO y sin cuenta (comportamiento de T-PC1-15)', async () => {
    const f = fetchFalso(respuesta(200, cobroCC('EFECTIVO')))
    await cli(f).registrarPago(7, { claveSolicitud: 'k-1', montoCentavos: 500_000 })
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toMatchObject({
      monto_centavos: 500_000,
      medio: 'EFECTIVO',
      cuenta_cobro_id: null,
    })
  })

  it('QR Manual manda medio y cuenta', async () => {
    const f = fetchFalso(respuesta(200, cobroCC('QR')))
    await cli(f).registrarPago(7, { claveSolicitud: 'k-1', montoCentavos: 500_000, medio: 'QR', cuentaCobroId: 3 })
    expect(f.mock.calls[0][0]).toBe('/api/clientes/7/pagos')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toMatchObject({ monto_centavos: 500_000, medio: 'QR', cuenta_cobro_id: 3 })
  })

  it('Tarjeta Manual manda marca, cuotas, lote y cupón', async () => {
    const f = fetchFalso(respuesta(200, cobroCC('TARJETA')))
    await cli(f).registrarPago(7, { claveSolicitud: 'k-1',
      montoCentavos: 500_000,
      medio: 'TARJETA',
      cuentaCobroId: 3,
      marcaTarjeta: 'VISA',
      cuotas: 3,
      lote: '0012',
      cupon: '000345',
    })
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toMatchObject({
      medio: 'TARJETA',
      cuenta_cobro_id: 3,
      marca_tarjeta: 'VISA',
      cuotas: 3,
      lote: '0012',
      cupon: '000345',
    })
  })

  it('rechaza localmente, sin llamar a la red: digital sin cuenta, tarjeta incompleta, cuotas fraccionarias', async () => {
    const f = fetchFalso()
    const api = cli(f)
    const rechazos: Array<Parameters<typeof api.registrarPago>[1]> = [
      { claveSolicitud: 'k-1', montoCentavos: 500_000, medio: 'QR' },
      { claveSolicitud: 'k-1', montoCentavos: 500_000, medio: 'TRANSFERENCIA', cuentaCobroId: 0 },
      { claveSolicitud: 'k-1', montoCentavos: 500_000, medio: 'TARJETA', cuentaCobroId: 3, marcaTarjeta: 'VISA' },
      { claveSolicitud: 'k-1', montoCentavos: 500_000, medio: 'TARJETA', cuentaCobroId: 3, marcaTarjeta: 'VISA', cuotas: 1.5, lote: '1', cupon: '2' },
      { claveSolicitud: 'k-1', montoCentavos: 500_000, medio: 'TARJETA', cuentaCobroId: 3, marcaTarjeta: 'VISA', cuotas: 0, lote: '1', cupon: '2' },
    ]
    for (const p of rechazos) {
      await expect(api.registrarPago(7, p), JSON.stringify(p)).rejects.toBeInstanceOf(ErrorApi)
    }
    expect(f).not.toHaveBeenCalled()
  })

  it('efectivo con cuenta no aplica: se rechaza localmente', async () => {
    const f = fetchFalso()
    await expect(cli(f).registrarPago(7, { claveSolicitud: 'k-1', montoCentavos: 500_000, medio: 'EFECTIVO', cuentaCobroId: 3 })).rejects.toBeInstanceOf(ErrorApi)
    expect(f).not.toHaveBeenCalled()
  })
})
