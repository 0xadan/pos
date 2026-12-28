// RF-21 (ABM clientes, cobro CC, asignar cliente W), RF-05 (offline), RF-71
// (límite, lista de deudores), RN-22 (efectivo esperado), RNF-03 (sin reintentos
// POST offline), RNF-09 (cliente reutilizable en PWA), RNF-12 (enteros en
// centavos): pruebas Vitest del cliente HTTP de clientes, features y efectivo
// esperado (y asignarCliente de ticket.ts). Plan T-PC1-15.
//
// Contrato que asumen estas pruebas (frontend/src/lib/clientesApi.ts + ticket.ts):
//
//   clientesApi.ts:
//     export type EstadoDeuda = 'sin_deuda' | 'dentro_limite' | 'limite_superado'
//     export type ImpresionModo = 'siempre' | 'nunca' | 'preguntar'
//     export type ImpresionDefault = 'no_imprimir' | 'imprimir'
//     export interface FeaturesCaja {
//       fiadoEnabled: boolean
//       impresionModo: ImpresionModo
//       impresionDefault: ImpresionDefault
//     }
//     export interface Cliente {
//       id: number
//       nombre: string
//       telefono: string | null
//       docNro: string | null
//       limiteCentavos: number
//       saldoCentavos: number
//       estadoDeuda: EstadoDeuda
//       activo: boolean
//       createdAt: string
//       updatedAt: string
//       deletedAt: string | null
//     }
//     export interface MovimientoCC { ... }
//     export interface PagoCC { ... }
//     export interface Deudor { cliente: Cliente; ultimoMovimiento: string; diasDeuda: number }
//     export function crearClienteClientesApi(api: Api): ClienteClientesApi
//
//   ticket.ts suma:
//     ClienteVentaEnTicket en VentaTicket.cliente: ClienteTicket | null
//     ClienteTicket.asignarCliente(clienteId: number | null): Promise<VentaTicket | null>
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteClientesApi } from './clientesApi'
import { crearClienteTicket } from './ticket'
import fixtureAntiguedad from './fixtures/clienteAntiguedad.json'

const CLIENTE_JSON = {
  id: 7,
  nombre: 'Juan Pérez',
  telefono: '11 5555-1234',
  doc_nro: '30111222',
  limite_centavos: 2_000_000,
  saldo_centavos: 1_500_000,
  estado_deuda: 'dentro_limite',
  activo: true,
  created_at: '2026-12-02T00:30:00.000Z',
  updated_at: '2026-12-02T00:30:00.000Z',
  deleted_at: null,
}

function respuesta(estado: number, cuerpo: unknown): Response {
  if (estado === 204) return new Response(null, { status: 204 })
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

function clientesApi(f: ReturnType<typeof fetchFalso>) {
  return crearClienteClientesApi(crearApi({ fetch: f as unknown as typeof fetch }))
}

async function capturar(p: Promise<unknown>): Promise<ErrorApi> {
  try {
    await p
  } catch (e) {
    expect(e).toBeInstanceOf(ErrorApi)
    return e as ErrorApi
  }
  throw new Error('se esperaba un ErrorApi')
}

// RF-21, RF-71, RN-22, RNF-09, RNF-12: mapeo de endpoints y enteros *_centavos.
describe('clientesApi: endpoints, mapeo y centavos enteros', () => {
  it('features, ABM, movimientos, deudores y cobro CC', async () => {
    const cliPostPago = { ...CLIENTE_JSON, saldo_centavos: 500_000 }
    const f = fetchFalso(
      respuesta(200, { fiado_enabled: true, controlar_lotes: true, impresion_modo: 'preguntar', impresion_default: 'no_imprimir' }),
      respuesta(200, { clientes: [CLIENTE_JSON] }),
      respuesta(201, { cliente: CLIENTE_JSON }),
      respuesta(200, { cliente: { ...CLIENTE_JSON, nombre: 'Juan A. Pérez' } }),
      respuesta(204, null),
      respuesta(204, null),
      respuesta(200, {
        cliente: CLIENTE_JSON,
        movimientos: [
          {
            id: 1,
            cliente_id: 7,
            venta_id: null,
            turno_id: null,
            usuario_id: 1,
            tipo: 'SALDO_INICIAL',
            monto_centavos: 1_500_000,
            facturado: false,
            nota: null,
            fecha_hora: '2026-12-02T00:30:00.000Z',
            created_at: '2026-12-02T00:30:00.000Z',
          },
        ],
      }),
      respuesta(200, {
        deudores: [{ cliente: CLIENTE_JSON, ultimo_movimiento: '2026-12-02T00:30:00.000Z', dias_deuda: 8 }],
      }),
      respuesta(201, {
        cliente: cliPostPago,
        movimiento: {
          id: 2,
          cliente_id: 7,
          venta_id: null,
          turno_id: 3,
          usuario_id: 1,
          tipo: 'PAGO',
          monto_centavos: -1_000_000,
          facturado: false,
          nota: 'Abono',
          fecha_hora: '2026-12-02T00:35:00.000Z',
          created_at: '2026-12-02T00:35:00.000Z',
        },
        pago: {
          id: 9,
          venta_id: null,
          movimiento_cc_id: 2,
          devolucion_id: null,
          turno_id: 3,
          medio: 'EFECTIVO',
          monto_centavos: 1_000_000,
          vuelto_centavos: 1_000_000,
          estado: 'APROBADO',
          created_at: '2026-12-02T00:35:00.000Z',
        },
        efectivo_recibido_centavos: 2_000_000,
        saldo_anterior_centavos: 1_500_000,
        saldo_actual_centavos: 500_000,
      }),
    )

    const api = clientesApi(f)

    const feat = await api.obtenerFeatures()
    expect(f.mock.calls[0][0]).toBe('/api/caja/features')
    expect(feat).toEqual({
      fiadoEnabled: true,
      controlarLotes: true,
      impresionModo: 'preguntar',
      impresionDefault: 'no_imprimir',
    })

    const list = await api.listar({ q: 'perez', incluirBajas: true })
    expect(f.mock.calls[1][0]).toContain('/api/clientes?')
    expect(f.mock.calls[1][0]).toContain('q=perez')
    expect(f.mock.calls[1][0]).toContain('incluir_bajas=true')
    expect(list[0]).toMatchObject({ id: 7, saldoCentavos: 1_500_000, estadoDeuda: 'dentro_limite' })

    const creado = await api.crear({
      nombre: 'Juan Pérez',
      telefono: '11 5555-1234',
      docNro: '30111222',
      limiteCentavos: 2_000_000,
      saldoInicialCentavos: 1_500_000,
    })
    expect(f.mock.calls[2][0]).toBe('/api/clientes')
    expect(f.mock.calls[2][1]?.method).toBe('POST')
    expect(creado.id).toBe(7)

    const editado = await api.actualizar(7, { nombre: 'Juan A. Pérez', limiteCentavos: 2_000_000 })
    expect(f.mock.calls[3][0]).toBe('/api/clientes/7')
    expect(f.mock.calls[3][1]?.method).toBe('PUT')
    expect(editado.nombre).toBe('Juan A. Pérez')

    await api.darDeBaja(7)
    expect(f.mock.calls[4][0]).toBe('/api/clientes/7/baja')
    await api.reactivar(7)
    expect(f.mock.calls[5][0]).toBe('/api/clientes/7/reactivar')

    const movs = await api.listarMovimientos(7)
    expect(f.mock.calls[6][0]).toBe('/api/clientes/7/movimientos')
    expect(movs.movimientos[0].montoCentavos).toBe(1_500_000)

    const deud = await api.listarDeudores(7)
    expect(f.mock.calls[7][0]).toBe('/api/clientes/deudores?min_dias=7')
    expect(deud[0].diasDeuda).toBe(8)

    const pago = await api.registrarPago(7, {
      claveSolicitud: 'k-1',
      montoCentavos: 1_000_000,
      efectivoRecibidoCentavos: 2_000_000,
      nota: 'Abono',
    })
    expect(f.mock.calls[8][0]).toBe('/api/clientes/7/pagos')
    expect(pago.pago.vueltoCentavos).toBe(1_000_000)
    expect(pago.saldoActualCentavos).toBe(500_000)
    expect(pago.cliente.saldoCentavos).toBe(500_000)
  })
})

// RNF-12, RF-21, RF-05, RNF-03: validación entera local sin fetch y sin reintentos POST offline.
describe('clientesApi: validaciones locales, 409 y offline', () => {
  it('rechaza localmente nombres vacíos, floats, negativos, id <= 0 y recibido < monto sin llamar fetch', async () => {
    const f = fetchFalso()
    const api = clientesApi(f)

    for (const op of [
      () => api.crear({ nombre: '   ', limiteCentavos: 0 }),
      () => api.crear({ nombre: 'Juan', limiteCentavos: 100.5 }),
      () => api.crear({ nombre: 'Juan', limiteCentavos: -1 }),
      () => api.crear({ nombre: 'Juan', limiteCentavos: 0, saldoInicialCentavos: 12.3 }),
      () => api.actualizar(0, { nombre: 'Juan', limiteCentavos: 0 }),
      () => api.darDeBaja(-1),
      () => api.reactivar(1.5),
      () => api.listarMovimientos(0),
      () => api.registrarPago(7, { claveSolicitud: 'k-1', montoCentavos: 0 }),
      () => api.registrarPago(7, { claveSolicitud: 'k-1', montoCentavos: 100.5 }),
      () => api.registrarPago(7, { claveSolicitud: 'k-1', montoCentavos: 100_000, efectivoRecibidoCentavos: 50_000 }),
      () => api.listarDeudores(-1),
    ]) {
      const e = await capturar(op())
      expect(e.codigo).toBe('datos_invalidos')
    }
    expect(f).not.toHaveBeenCalled()
  })

  it('propaga errores 409 del backend y nunca reintenta POST offline', async () => {
    for (const codigo of ['sin_turno', 'sin_deuda', 'abono_supera_deuda', 'cliente_con_saldo', 'doc_repetido', 'no_disponible']) {
      const f = fetchFalso(respuesta(409, { error: { codigo, mensaje: 'Mensaje de dominio.' } }))
      const e = await capturar(clientesApi(f).registrarPago(7, { claveSolicitud: 'k-1', montoCentavos: 100_000 }))
      expect(e.estado).toBe(409)
      expect(e.codigo).toBe(codigo)
    }

    const fRed = fetchFalso(new TypeError('Failed to fetch'), respuesta(201, {}))
    const eRed = await capturar(clientesApi(fRed).registrarPago(7, { claveSolicitud: 'k-1', montoCentavos: 100_000 }))
    expect(eRed.codigo).toBe('sin_conexion')
    expect(fRed).toHaveBeenCalledTimes(1)
  })
})

// RF-21, RF-71, RNF-12: asignarCliente en ticket.ts mapea cliente en VentaTicket.
describe('ticket API: asignarCliente', () => {
  it('POST /api/caja/ticket/cliente asigna, quita con null y valida id entero positivo', async () => {
    const f = fetchFalso(
      respuesta(200, {
        venta: {
          id: 10,
          numero_ticket: 1,
          turno_id: 2,
          estado: 'EnCurso',
          fecha_hora: '2026-12-02T00:30:00.000Z',
          total_bruto_centavos: 0,
          ajustes_centavos: 0,
          total_final_centavos: 0,
          unidades: 0,
          ultimo_item_id: null,
          cliente_id: 7,
          cliente: {
            id: 7,
            nombre: 'Juan Pérez',
            telefono: '11 5555-1234',
            limite_centavos: 2_000_000,
            saldo_centavos: 1_500_000,
            estado_deuda: 'dentro_limite',
          },
          items: [],
        },
      }),
      respuesta(200, { venta: null }),
    )
    const ticketApi = crearClienteTicket(crearApi({ fetch: f as unknown as typeof fetch }))

    const v = await ticketApi.asignarCliente(7)
    expect(f.mock.calls[0][0]).toBe('/api/caja/ticket/cliente')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    expect(v?.cliente).toMatchObject({
      id: 7,
      nombre: 'Juan Pérez',
      saldoCentavos: 1_500_000,
      estadoDeuda: 'dentro_limite',
    })

    const vNull = await ticketApi.asignarCliente(null)
    expect(vNull).toBeNull()

    for (const malo of [0, -1, 1.5]) {
      const e = await capturar(ticketApi.asignarCliente(malo))
      expect(e.codigo).toBe('datos_invalidos')
    }
    expect(f).toHaveBeenCalledTimes(2)
  })
})

// RF-47, RNF-10, Sec. 10.5 (T-PC1-16): mapeo estricto de impresionModo e impresionDefault.
describe('clientesApi: obtenerFeatures con modos de impresión (RF-47)', () => {
  it('mapea fiado_enabled, impresion_modo e impresion_default y rechaza valores inválidos', async () => {
    const f = fetchFalso(
      respuesta(200, { fiado_enabled: false, impresion_modo: 'siempre', impresion_default: 'imprimir' }),
      respuesta(200, { fiado_enabled: true, impresion_modo: 'nunca', impresion_default: 'no_imprimir' }),
      respuesta(200, { fiado_enabled: true, impresion_modo: 'automatico', impresion_default: 'no_imprimir' }),
      respuesta(200, { fiado_enabled: true, impresion_modo: 'preguntar', impresion_default: 'tal_vez' }),
    )
    const api = clientesApi(f)

    // Auditoría 2026-12-26, N-04: si la llave de lotes no viene, vale apagada, como en el backend (ADR 0132).
    expect(await api.obtenerFeatures()).toEqual({
      fiadoEnabled: false,
      controlarLotes: false,
      impresionModo: 'siempre',
      impresionDefault: 'imprimir',
    })
    expect(await api.obtenerFeatures()).toEqual({
      fiadoEnabled: true,
      controlarLotes: false,
      impresionModo: 'nunca',
      impresionDefault: 'no_imprimir',
    })

    const eModo = await capturar(api.obtenerFeatures())
    expect(eModo.codigo).toBe('error_interno')

    const eDef = await capturar(api.obtenerFeatures())
    expect(eDef.codigo).toBe('error_interno')
  })
})

// RF-86, CP-62, HU-07 @PC-4 (T-PC4-07, tanda 1): antigüedad y plazo del cliente, rutas de deudores y plazo en el PUT.
describe('clientesApi: antigüedad y plazo (RF-86, CP-62)', () => {
  const ANT = fixtureAntiguedad.cliente

  it('mapea la forma exacta del backend: 300000 / 300000 / 0, vencido 300000, 40 días, plazo null y efectivo 30', async () => {
    const f = fetchFalso(respuesta(200, { cliente: ANT }))
    const c = await clientesApi(f).obtener(7)
    expect(c.saldoCentavos).toBe(600_000)
    expect(c.plazoDias).toBeNull()
    expect(c.plazoEfectivoDias).toBe(30)
    expect(c.antiguedad).toEqual({
      tramo0a30Centavos: 300_000,
      tramo31a60Centavos: 300_000,
      tramoMas60Centavos: 0,
      vencidoCentavos: 300_000,
      diasDeudaMasVieja: 40,
      deudaMasViejaDesde: '2026-11-01T12:00:00.000Z',
    })
  })

  it('con plazo propio 45 lo trae en plazoDias', async () => {
    const f = fetchFalso(respuesta(200, { cliente: { ...ANT, plazo_dias: 45, plazo_efectivo_dias: 45 } }))
    const c = await clientesApi(f).obtener(7)
    expect(c.plazoDias).toBe(45)
    expect(c.plazoEfectivoDias).toBe(45)
  })

  it('antigüedad inválida (b): sin el objeto, sin un campo o con tramos que no suman el saldo da null', async () => {
    const { antiguedad: _quitada, ...sinAnt } = ANT
    const { dias_deuda_mas_vieja: _d, ...sinDias } = ANT.antiguedad
    const casos = [
      sinAnt,
      { ...ANT, antiguedad: sinDias },
      { ...ANT, antiguedad: { ...ANT.antiguedad, tramo_mas_60_centavos: 1 } },
      { ...ANT, antiguedad: { ...ANT.antiguedad, vencido_centavos: -1 } },
      { ...ANT, antiguedad: { ...ANT.antiguedad, vencido_centavos: 600_001 } },
    ]
    for (const cuerpo of casos) {
      const c = await clientesApi(fetchFalso(respuesta(200, { cliente: cuerpo }))).obtener(7)
      expect(c.antiguedad).toBeNull()
    }
  })

  it('listarDeudores() y listarDeudores(0) piden exactamente la ruta de hoy', async () => {
    const f = fetchFalso(respuesta(200, { deudores: [] }), respuesta(200, { deudores: [] }))
    const api = clientesApi(f)
    await api.listarDeudores()
    await api.listarDeudores(0)
    expect(f.mock.calls[0][0]).toBe('/api/clientes/deudores')
    expect(f.mock.calls[1][0]).toBe('/api/clientes/deudores')
  })

  it('listarDeudores(31, antiguedad) y (0, saldo) arman min_dias y orden', async () => {
    const f = fetchFalso(respuesta(200, { deudores: [] }), respuesta(200, { deudores: [] }))
    const api = clientesApi(f)
    await api.listarDeudores(31, 'antiguedad')
    await api.listarDeudores(0, 'saldo')
    expect(f.mock.calls[0][0]).toBe('/api/clientes/deudores?min_dias=31&orden=antiguedad')
    expect(f.mock.calls[1][0]).toBe('/api/clientes/deudores?orden=saldo')
  })

  it('actualizar: sin plazoDias no manda la clave; null manda plazo_dias null; 45 manda 45', async () => {
    const f = fetchFalso(respuesta(200, { cliente: ANT }), respuesta(200, { cliente: ANT }), respuesta(200, { cliente: ANT }))
    const api = clientesApi(f)
    const base = { nombre: 'Juan Pérez', limiteCentavos: 2_000_000 }
    await api.actualizar(7, base)
    await api.actualizar(7, { ...base, plazoDias: null })
    await api.actualizar(7, { ...base, plazoDias: 45 })
    const cuerpo = (i: number) => JSON.parse(String(f.mock.calls[i][1]?.body)) as Record<string, unknown>
    expect('plazo_dias' in cuerpo(0)).toBe(false)
    expect(cuerpo(1).plazo_dias).toBeNull()
    expect(cuerpo(2).plazo_dias).toBe(45)
  })

  // RN-21, H16 (auditoría PC-4): el PIN del Dueño viaja en el mismo pedido solo cuando se manda.
  it('crear y actualizar mandan pin solo si se pasa', async () => {
    const f = fetchFalso(respuesta(201, { cliente: ANT }), respuesta(201, { cliente: ANT }), respuesta(200, { cliente: ANT }), respuesta(200, { cliente: ANT }))
    const api = clientesApi(f)
    const cuerpo = (i: number) => JSON.parse(String(f.mock.calls[i][1]?.body)) as Record<string, unknown>
    await api.crear({ nombre: 'Juan Pérez', limiteCentavos: 5_000 })
    await api.crear({ nombre: 'Juan Pérez', limiteCentavos: 5_000, pin: '1234' })
    await api.actualizar(7, { nombre: 'Juan Pérez', limiteCentavos: 5_000 })
    await api.actualizar(7, { nombre: 'Juan Pérez', limiteCentavos: 5_000, pin: '1234' })
    expect('pin' in cuerpo(0)).toBe(false)
    expect(cuerpo(1).pin).toBe('1234')
    expect('pin' in cuerpo(2)).toBe(false)
    expect(cuerpo(3).pin).toBe('1234')
  })

  it('crear con plazoDias 60 manda plazo_dias 60', async () => {
    const f = fetchFalso(respuesta(201, { cliente: ANT }))
    await clientesApi(f).crear({ nombre: 'Juan Pérez', limiteCentavos: 0, plazoDias: 60 })
    expect(JSON.parse(String(f.mock.calls[0][1]?.body)).plazo_dias).toBe(60)
  })

  it('plazo 0 y 366 tiran el error sin pedir (actualizar y crear)', async () => {
    const f = fetchFalso()
    const api = clientesApi(f)
    for (const plazoDias of [0, 366]) {
      const e1 = await capturar(api.actualizar(7, { nombre: 'Juan', limiteCentavos: 0, plazoDias }))
      expect(e1.message).toBe('El plazo de pago tiene que estar entre 1 y 365 días.')
      const e2 = await capturar(api.crear({ nombre: 'Juan', limiteCentavos: 0, plazoDias }))
      expect(e2.message).toBe('El plazo de pago tiene que estar entre 1 y 365 días.')
    }
    expect(f).not.toHaveBeenCalled()
  })
})

// T-PC6-15 (RF-21, RN-22, CP-29, CP-47): clave del cobro, 200 vs 201 y plazo.
describe('clientesApi.registrarPago: clave_solicitud', () => {
  const ok = {
    cliente: { id: 7, nombre: 'Marta', telefono: null, doc_nro: null, limite_centavos: 0, saldo_centavos: 0, estado_deuda: 'sin_deuda', activo: true, created_at: 'a', updated_at: 'a', deleted_at: null },
    movimiento: { id: 1, cliente_id: 7, venta_id: null, turno_id: 1, usuario_id: 1, tipo: 'PAGO', monto_centavos: 100, facturado: false, nota: null, fecha_hora: 'a', created_at: 'a' },
    pago: { id: 1, venta_id: null, movimiento_cc_id: 1, devolucion_id: null, turno_id: 1, medio: 'EFECTIVO', monto_centavos: 100, vuelto_centavos: 0, estado: 'CONFIRMADO', created_at: 'a' },
    efectivo_recibido_centavos: 100, saldo_anterior_centavos: 100, saldo_actual_centavos: 0,
  }
  it('manda clave_solicitud en el cuerpo y marca 201 como nuevo', async () => {
    const f = fetchFalso(respuesta(201, ok))
    const r = await clientesApi(f).registrarPago(7, { claveSolicitud: 'abc-123', montoCentavos: 100 })
    expect(JSON.parse(f.mock.calls[0]![1]!.body as string).clave_solicitud).toBe('abc-123')
    expect(r.yaRegistrado).toBe(false)
  })
  it('200 = ya estaba registrado', async () => {
    const r = await clientesApi(fetchFalso(respuesta(200, ok))).registrarPago(7, { claveSolicitud: 'abc-123', montoCentavos: 100 })
    expect(r.yaRegistrado).toBe(true)
  })
  it('lleva un plazo de 15 s en el POST', async () => {
    const f = fetchFalso(respuesta(201, ok))
    await clientesApi(f).registrarPago(7, { claveSolicitud: 'abc-123', montoCentavos: 100 })
    expect(f.mock.calls[0]![1]!.signal).toBeInstanceOf(AbortSignal)
  })
  it('clave ausente o inválida: error local sin llamar fetch', async () => {
    const f = fetchFalso()
    const api = clientesApi(f)
    for (const clave of [undefined, '', 'con espacio', 'ñandú', 'x'.repeat(101)]) {
      const e = await capturar(api.registrarPago(7, { claveSolicitud: clave as unknown as string, montoCentavos: 100 }))
      expect(e.codigo).toBe('datos_invalidos')
      expect(e.estado).toBe(0)
    }
    expect(f).not.toHaveBeenCalled()
    expect((await capturar(api.registrarPago(7, { claveSolicitud: 'x'.repeat(100), montoCentavos: 0 }))).codigo).toBe('datos_invalidos')
  })
})

// RF-21, RN-21, CP-81 (propuesta 0123, ADR 0120).
describe('corregir la deuda inicial', () => {
  const MOVIMIENTO = { id: 9, cliente_id: 7, venta_id: null, turno_id: null, usuario_id: 1, tipo: 'AJUSTE', monto_centavos: -4_500_000, facturado: false, nota: 'Error', fecha_hora: '2026-12-02T00:30:00.000Z', created_at: '2026-12-02T00:30:00.000Z' }
  const PEDIDO = { anteriorCentavos: 5_000_000, nuevaCentavos: 500_000, motivo: 'Error', claveSolicitud: 'clave-1', pin: '1234' }

  it('manda el cuerpo del contrato y devuelve la ficha', async () => {
    const f = fetchFalso(respuesta(201, { cliente: { ...CLIENTE_JSON, deuda_inicial_centavos: 500_000 }, movimiento: MOVIMIENTO, saldo_anterior_centavos: 6_000_000, saldo_actual_centavos: 1_500_000 }))
    const c = await clientesApi(f).corregirDeudaInicial(7, PEDIDO)
    expect(c.deudaInicialCentavos).toBe(500_000)
    expect(f.mock.calls[0][0]).toBe('/api/clientes/7/deuda-inicial')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({ anterior_centavos: 5_000_000, nueva_centavos: 500_000, motivo: 'Error', clave_solicitud: 'clave-1', pin: '1234' })
  })
  it('sin respuesta no reintenta solo', async () => {
    const f = fetchFalso(new TypeError('sin red'))
    await expect(clientesApi(f).corregirDeudaInicial(7, PEDIDO)).rejects.toMatchObject({ codigo: 'sin_conexion' })
    expect(f).toHaveBeenCalledTimes(1)
  })
  it('sin clave no sale', async () => {
    const f = fetchFalso()
    await expect(clientesApi(f).corregirDeudaInicial(7, { ...PEDIDO, claveSolicitud: '' })).rejects.toBeInstanceOf(ErrorApi)
    expect(f).not.toHaveBeenCalled()
  })
  it('la cuenta trae cuánto se pagó de la deuda inicial y qué ajuste es una corrección', async () => {
    const f = fetchFalso(
      respuesta(200, { cliente: CLIENTE_JSON, movimientos: [{ ...MOVIMIENTO, correccion_deuda_inicial: { anterior_centavos: 5_000_000, nueva_centavos: 500_000 } }, { ...MOVIMIENTO, id: 8, correccion_deuda_inicial: null }], deuda_inicial_pagada_centavos: 100_000 }),
    )
    const r = await clientesApi(f).listarMovimientos(7)
    expect(r.deudaInicialPagadaCentavos).toBe(100_000)
    expect(r.movimientos[0].correccionDeudaInicial).toEqual({ anteriorCentavos: 5_000_000, nuevaCentavos: 500_000 })
    expect(r.movimientos[1].correccionDeudaInicial).toBeNull()
  })
})

// RF-21, RN-21, CP-80 (propuesta 0122, ADR 0126).
describe('anular un cobro de cuenta', () => {
  const MOVIMIENTO = { id: 9, cliente_id: 7, venta_id: null, turno_id: null, usuario_id: 1, tipo: 'AJUSTE', monto_centavos: 800_000, facturado: false, nota: null, fecha_hora: '2026-12-25T15:00:00.000Z', created_at: '2026-12-25T15:00:00.000Z' }
  const ANULACION = { id: 1, pago_id: 31, movimiento_id: 9, turno_id: 4, monto_centavos: 800_000, motivo: 'Cliente equivocado', usuario_nombre: 'Marta', autorizo_nombre: 'Dueño', fecha_hora: '2026-12-25T15:00:00.000Z', cobro_fecha_hora: '2026-12-24T15:00:00.000Z' }
  const PEDIDO = { motivo: 'Cliente equivocado', claveSolicitud: 'clave-1', pin: '1234' }

  it('manda el cuerpo del contrato y devuelve la ficha y los saldos', async () => {
    const f = fetchFalso(respuesta(201, { cliente: { ...CLIENTE_JSON, saldo_centavos: 2_000_000 }, movimiento: MOVIMIENTO, pago: {}, anulacion: ANULACION, saldo_anterior_centavos: 1_200_000, saldo_actual_centavos: 2_000_000, otro_turno: true }))
    const r = await clientesApi(f).anularCobroCC(7, 31, PEDIDO)
    expect(r).toMatchObject({ saldoActualCentavos: 2_000_000, montoCentavos: 800_000, otroTurno: true })
    expect(r.cliente.saldoCentavos).toBe(2_000_000)
    expect(f.mock.calls[0][0]).toBe('/api/clientes/7/pagos/31/anular')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({ motivo: 'Cliente equivocado', clave_solicitud: 'clave-1', pin: '1234' })
  })
  it('sin respuesta no reintenta solo y sin clave no sale', async () => {
    const f = fetchFalso(new TypeError('sin red'))
    await expect(clientesApi(f).anularCobroCC(7, 31, PEDIDO)).rejects.toMatchObject({ codigo: 'sin_conexion' })
    expect(f).toHaveBeenCalledTimes(1)
    await expect(clientesApi(f).anularCobroCC(7, 31, { ...PEDIDO, claveSolicitud: '' })).rejects.toBeInstanceOf(ErrorApi)
    expect(f).toHaveBeenCalledTimes(1)
  })
  it('la cuenta trae qué cobro está anulado, qué lo frena y si era de otro turno', async () => {
    const f = fetchFalso(
      respuesta(200, {
        cliente: CLIENTE_JSON,
        movimientos: [
          { ...MOVIMIENTO, anulacion: ANULACION, bloqueo_anulacion: null, turno_cerrado: false },
          { ...MOVIMIENTO, id: 8, anulacion: null, bloqueo_anulacion: 'requiere_nota_credito', turno_cerrado: true },
        ],
      }),
    )
    const r = await clientesApi(f).listarMovimientos(7)
    expect(r.movimientos[0].anulacion).toEqual({ pagoId: 31, montoCentavos: 800_000, motivo: 'Cliente equivocado', usuarioNombre: 'Marta', autorizoNombre: 'Dueño', fechaHora: '2026-12-25T15:00:00.000Z', cobroFechaHora: '2026-12-24T15:00:00.000Z' })
    expect(r.movimientos[0].bloqueoAnulacion).toBeNull()
    expect(r.movimientos[1]).toMatchObject({ anulacion: null, bloqueoAnulacion: 'requiere_nota_credito', turnoCerrado: true })
  })
})
