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
//     export interface EfectivoEsperadoTurno {
//       turnoId: number
//       fondoFijoCentavos: number
//       pagosEfectivoVentasCentavos: number
//       cobrosCcEfectivoCentavos: number
//       devolucionesEfectivoCentavos: number
//       esperadoEfectivoCentavos: number
//     }
//     export function crearClienteClientesApi(api: Api): ClienteClientesApi
//
//   ticket.ts suma:
//     ClienteVentaEnTicket en VentaTicket.cliente: ClienteTicket | null
//     ClienteTicket.asignarCliente(clienteId: number | null): Promise<VentaTicket | null>
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteClientesApi } from './clientesApi'
import { crearClienteTicket } from './ticket'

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
  it('features, efectivo esperado, ABM, movimientos, deudores y cobro CC', async () => {
    const cliPostPago = { ...CLIENTE_JSON, saldo_centavos: 500_000 }
    const f = fetchFalso(
      respuesta(200, { fiado_enabled: true, impresion_modo: 'preguntar', impresion_default: 'no_imprimir' }),
      respuesta(200, {
        turno_id: 3,
        fondo_fijo_centavos: 2_000_000,
        pagos_efectivo_ventas_centavos: 300_000,
        cobros_cc_efectivo_centavos: 1_000_000,
        devoluciones_efectivo_centavos: 0,
        esperado_efectivo_centavos: 3_300_000,
      }),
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
      impresionModo: 'preguntar',
      impresionDefault: 'no_imprimir',
    })

    const esp = await api.obtenerEfectivoEsperado()
    expect(f.mock.calls[1][0]).toBe('/api/caja/turno/efectivo-esperado')
    expect(esp.esperadoEfectivoCentavos).toBe(3_300_000)
    expect(esp.cobrosCcEfectivoCentavos).toBe(1_000_000)

    const list = await api.listar({ q: 'perez', incluirBajas: true })
    expect(f.mock.calls[2][0]).toContain('/api/clientes?')
    expect(f.mock.calls[2][0]).toContain('q=perez')
    expect(f.mock.calls[2][0]).toContain('incluir_bajas=true')
    expect(list[0]).toMatchObject({ id: 7, saldoCentavos: 1_500_000, estadoDeuda: 'dentro_limite' })

    const creado = await api.crear({
      nombre: 'Juan Pérez',
      telefono: '11 5555-1234',
      docNro: '30111222',
      limiteCentavos: 2_000_000,
      saldoInicialCentavos: 1_500_000,
    })
    expect(f.mock.calls[3][0]).toBe('/api/clientes')
    expect(f.mock.calls[3][1]?.method).toBe('POST')
    expect(creado.id).toBe(7)

    const editado = await api.actualizar(7, { nombre: 'Juan A. Pérez', limiteCentavos: 2_000_000 })
    expect(f.mock.calls[4][0]).toBe('/api/clientes/7')
    expect(f.mock.calls[4][1]?.method).toBe('PUT')
    expect(editado.nombre).toBe('Juan A. Pérez')

    await api.darDeBaja(7)
    expect(f.mock.calls[5][0]).toBe('/api/clientes/7/baja')
    await api.reactivar(7)
    expect(f.mock.calls[6][0]).toBe('/api/clientes/7/reactivar')

    const movs = await api.listarMovimientos(7)
    expect(f.mock.calls[7][0]).toBe('/api/clientes/7/movimientos')
    expect(movs.movimientos[0].montoCentavos).toBe(1_500_000)

    const deud = await api.listarDeudores(7)
    expect(f.mock.calls[8][0]).toBe('/api/clientes/deudores?min_dias=7')
    expect(deud[0].diasDeuda).toBe(8)

    const pago = await api.registrarPago(7, {
      montoCentavos: 1_000_000,
      efectivoRecibidoCentavos: 2_000_000,
      nota: 'Abono',
    })
    expect(f.mock.calls[9][0]).toBe('/api/clientes/7/pagos')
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
      () => api.registrarPago(7, { montoCentavos: 0 }),
      () => api.registrarPago(7, { montoCentavos: 100.5 }),
      () => api.registrarPago(7, { montoCentavos: 100_000, efectivoRecibidoCentavos: 50_000 }),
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
      const e = await capturar(clientesApi(f).registrarPago(7, { montoCentavos: 100_000 }))
      expect(e.estado).toBe(409)
      expect(e.codigo).toBe(codigo)
    }

    const fRed = fetchFalso(new TypeError('Failed to fetch'), respuesta(201, {}))
    const eRed = await capturar(clientesApi(fRed).registrarPago(7, { montoCentavos: 100_000 }))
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

    expect(await api.obtenerFeatures()).toEqual({
      fiadoEnabled: false,
      impresionModo: 'siempre',
      impresionDefault: 'imprimir',
    })
    expect(await api.obtenerFeatures()).toEqual({
      fiadoEnabled: true,
      impresionModo: 'nunca',
      impresionDefault: 'no_imprimir',
    })

    const eModo = await capturar(api.obtenerFeatures())
    expect(eModo.codigo).toBe('error_interno')

    const eDef = await capturar(api.obtenerFeatures())
    expect(eDef.codigo).toBe('error_interno')
  })
})
