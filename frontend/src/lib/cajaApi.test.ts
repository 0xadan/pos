// Cliente HTTP de movimientos y cierres de caja (RF-20, RF-50, RF-69, RN-22,
// RNF-12; @PC-1 HU-18 «Ingreso de valores», HU-20 pago a proveedor, CP-15
// retiro, CP-45; ADR 0019: X sin esperado, Z con esperado_visto). Pruebas
// Vitest sobre crearApi con fetch falso: rutas, cuerpos *_centavos enteros,
// mapeo a camelCase y errores del backend (409 esperado_cambio, 409
// ticket_en_curso, 409 sin_turno, 400 datos_invalidos, 404 no_existe). Sin
// red ni DOM. Plan T-PC1-18, tanda 3 (contrato HTTP de la tanda 2 en
// docs/tareas/T-PC1-18/03-implementacion.md).
//
// Contrato que asumen estas pruebas (frontend/src/lib/cajaApi.ts):
//
//   export type TipoMovimientoCaja = 'RETIRO' | 'INGRESO' | 'PAGO_PROVEEDOR' | 'GASTO'
//   export interface PedidoMovimiento {
//     tipo: 'RETIRO' | 'INGRESO' | 'PAGO_PROVEEDOR'
//     montoCentavos: number
//     concepto: string | null      // se manda recortado; '' o solo espacios → null
//     proveedorId: number | null
//   }
//   export interface MovimientoCaja {
//     id: number; tipo: TipoMovimientoCaja; montoCentavos: number
//     concepto: string | null; proveedorId: number | null; proveedorNombre: string | null
//     fechaHora: string
//   }
//   export interface VentaPorMedio { medio: string; montoCentavos: number }
//   export interface ResumenTurnoCaja {
//     turnoId: number; apertura: string; hasta: string; operador: string; cantidadVentas: number
//     fondoFijoCentavos: number; ventasPorMedio: VentaPorMedio[]
//     cobrosCcEfectivoCentavos: number; ingresosCentavos: number; retirosCentavos: number
//     pagosProveedorCentavos: number; gastosCentavos: number; devolucionesEfectivoCentavos: number
//     movimientos: MovimientoCaja[]
//   }
//   export interface CierreX { turnoId: number; hasta: string; resumen: ResumenTurnoCaja }   // sin esperado
//   export interface PreviaZ {
//     resumen: ResumenTurnoCaja
//     esperadoEfectivoCentavos: number; contadoEfectivoCentavos: number; diferenciaCentavos: number
//   }
//   export interface ResultadoCierreZ extends PreviaZ { turnoId: number; cierre: string; ticketsEnEspera: number }
//   export interface CierreListado { turnoId: number; apertura: string; cierre: string; diferenciaCentavos: number }
//   export interface ClienteCaja {
//     registrarMovimiento(p: PedidoMovimiento): Promise<MovimientoCaja>     // POST /api/caja/movimientos
//     cierreX(op: { imprimir: boolean; hasta?: string | null }): Promise<CierreX> // POST /api/caja/turno/cierre-x
//     previaZ(contadoCentavos: number): Promise<PreviaZ>                    // POST /api/caja/turno/cierre-z/previa
//     cerrarZ(contadoCentavos: number, esperadoVistoCentavos: number): Promise<ResultadoCierreZ> // POST …/cierre-z
//     listarCierres(limite?: number): Promise<CierreListado[]>             // GET /api/caja/cierres?limite=10 (por defecto 10)
//     reimprimirCierre(turnoId: number): Promise<void>                     // POST /api/caja/cierres/{id}/reimprimir → 202
//   }
//   export function crearClienteCaja(api: Api): ClienteCaja
//     // Los errores HTTP llegan como ErrorApi con el código y el mensaje del
//     // backend. Una respuesta 2xx con importes que no son enteros seguros (o
//     // sin los campos) → ErrorApi('error_interno', MENSAJE_GENERICO).
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, crearApi } from './api'
import { crearClienteCaja } from './cajaApi'

const MOV_INGRESO = {
  id: 1,
  tipo: 'INGRESO',
  monto_centavos: 1_000_000,
  concepto: 'Cambio del banco',
  proveedor_id: null,
  proveedor_nombre: null,
  fecha_hora: '2026-12-05T17:30:00.000Z',
}
const MOV_PAGO = {
  id: 2,
  tipo: 'PAGO_PROVEEDOR',
  monto_centavos: 4_000_000,
  concepto: null,
  proveedor_id: 9,
  proveedor_nombre: 'Distribuidora Sur',
  fecha_hora: '2026-12-05T17:35:00.000Z',
}

// Turno «completo» del plan: fondo $50.000, efectivo $1.700, fiado $2.500,
// cobro CC $3.000, ingreso $10.000, retiro $5.000, pago $40.000 → esperado $19.700.
const RESUMEN = {
  turno_id: 12,
  apertura: '2026-12-05T11:00:00.000Z',
  hasta: '2026-12-05T18:00:00.000Z',
  operador: 'Dueño',
  cantidad_ventas: 2,
  fondo_fijo_centavos: 5_000_000,
  ventas_por_medio: [
    { medio: 'EFECTIVO', monto_centavos: 170_000 },
    { medio: 'FIADO', monto_centavos: 250_000 },
  ],
  cobros_cc_efectivo_centavos: 300_000,
  ingresos_centavos: 1_000_000,
  retiros_centavos: 500_000,
  pagos_proveedor_centavos: 4_000_000,
  gastos_centavos: 0,
  devoluciones_efectivo_centavos: 0,
  movimientos: [MOV_INGRESO, MOV_PAGO],
}

const RESUMEN_CAMEL = {
  turnoId: 12,
  apertura: '2026-12-05T11:00:00.000Z',
  hasta: '2026-12-05T18:00:00.000Z',
  operador: 'Dueño',
  cantidadVentas: 2,
  fondoFijoCentavos: 5_000_000,
  ventasPorMedio: [
    { medio: 'EFECTIVO', montoCentavos: 170_000 },
    { medio: 'FIADO', montoCentavos: 250_000 },
  ],
  cobrosCcEfectivoCentavos: 300_000,
  ingresosCentavos: 1_000_000,
  retirosCentavos: 500_000,
  pagosProveedorCentavos: 4_000_000,
  gastosCentavos: 0,
  devolucionesEfectivoCentavos: 0,
  movimientos: [
    {
      id: 1,
      tipo: 'INGRESO',
      montoCentavos: 1_000_000,
      concepto: 'Cambio del banco',
      proveedorId: null,
      proveedorNombre: null,
      fechaHora: '2026-12-05T17:30:00.000Z',
    },
    {
      id: 2,
      tipo: 'PAGO_PROVEEDOR',
      montoCentavos: 4_000_000,
      concepto: null,
      proveedorId: 9,
      proveedorNombre: 'Distribuidora Sur',
      fechaHora: '2026-12-05T17:35:00.000Z',
    },
  ],
}

interface Llamada {
  ruta: string
  metodo: string | undefined
  cuerpo: unknown
}

function fetchFalso(...respuestas: Array<{ estado: number; cuerpo?: unknown } | Error>) {
  const llamadas: Llamada[] = []
  const f = vi.fn(async (ruta: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    llamadas.push({
      ruta: String(ruta),
      metodo: init?.method,
      cuerpo: typeof init?.body === 'string' ? JSON.parse(init.body) : undefined,
    })
    const r = respuestas.shift()
    if (r === undefined) throw new Error('fetch falso sin respuestas')
    if (r instanceof Error) throw r
    if (r.cuerpo === undefined) return new Response(null, { status: r.estado })
    return new Response(JSON.stringify(r.cuerpo), { status: r.estado, headers: { 'Content-Type': 'application/json' } })
  })
  return { cliente: crearClienteCaja(crearApi({ fetch: f as unknown as typeof fetch })), llamadas }
}

function errorBackend(estado: number, codigo: string, mensaje: string) {
  return { estado, cuerpo: { error: { codigo, mensaje } } }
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

/** Claves de todo el árbol (para el arqueo ciego del Cierre X). */
function clavesProfundas(v: unknown, out: string[] = []): string[] {
  if (Array.isArray(v)) {
    for (const x of v) clavesProfundas(x, out)
  } else if (typeof v === 'object' && v !== null) {
    for (const [k, x] of Object.entries(v)) {
      out.push(k)
      clavesProfundas(x, out)
    }
  }
  return out
}

// RF-50 RF-69 HU-18 HU-20 CP-15: POST /api/caja/movimientos.
describe('cajaApi: registrarMovimiento (R, Alt+I, Y)', () => {
  it('@PC-1 HU-18: Alt+I $10.000 «Cambio del banco» → cuerpo con monto_centavos entero y respuesta en camelCase', async () => {
    const { cliente, llamadas } = fetchFalso({ estado: 201, cuerpo: MOV_INGRESO })
    const m = await cliente.registrarMovimiento({
      tipo: 'INGRESO',
      montoCentavos: 1_000_000,
      concepto: '  Cambio del banco  ',
      proveedorId: null, claveSolicitud: 'k-1',
    })
    expect(llamadas).toEqual([
      {
        ruta: '/api/caja/movimientos',
        metodo: 'POST',
        cuerpo: { tipo: 'INGRESO', monto_centavos: 1_000_000, concepto: 'Cambio del banco', proveedor_id: null, clave_solicitud: 'k-1' },
      },
    ])
    expect(m).toEqual(RESUMEN_CAMEL.movimientos[0])
  })

  it('@PC-1 HU-20: Y $40.000 a Distribuidora Sur → proveedor_id y concepto null', async () => {
    const { cliente, llamadas } = fetchFalso({ estado: 201, cuerpo: MOV_PAGO })
    const m = await cliente.registrarMovimiento({ tipo: 'PAGO_PROVEEDOR', montoCentavos: 4_000_000, concepto: '', proveedorId: 9, claveSolicitud: 'k-1' })
    expect(llamadas[0].cuerpo).toEqual({ tipo: 'PAGO_PROVEEDOR', monto_centavos: 4_000_000, concepto: null, proveedor_id: 9, clave_solicitud: 'k-1' })
    expect(m).toMatchObject({ id: 2, proveedorId: 9, proveedorNombre: 'Distribuidora Sur', montoCentavos: 4_000_000 })
  })

  it('CP-15: R $50.000 sin concepto → concepto null (solo espacios también)', async () => {
    const { cliente, llamadas } = fetchFalso({
      estado: 201,
      cuerpo: { ...MOV_INGRESO, id: 3, tipo: 'RETIRO', monto_centavos: 5_000_000, concepto: null },
    })
    const m = await cliente.registrarMovimiento({ tipo: 'RETIRO', montoCentavos: 5_000_000, concepto: '   ', proveedorId: null, claveSolicitud: 'k-1' })
    expect(llamadas[0].cuerpo).toEqual({ tipo: 'RETIRO', monto_centavos: 5_000_000, concepto: null, proveedor_id: null, clave_solicitud: 'k-1' })
    expect(m).toMatchObject({ id: 3, tipo: 'RETIRO', montoCentavos: 5_000_000, concepto: null })
  })

  it('409 sin_turno, 400 datos_invalidos (proveedor de baja) → ErrorApi con el mensaje del backend', async () => {
    for (const [estado, codigo, mensaje] of [
      [409, 'sin_turno', 'Primero abrí el turno.'],
      [400, 'datos_invalidos', 'Elegí un proveedor activo.'],
      [400, 'datos_invalidos', 'Escribí un concepto de hasta 80 caracteres.'],
    ] as const) {
      const { cliente } = fetchFalso(errorBackend(estado, codigo, mensaje))
      const e = await capturar(cliente.registrarMovimiento({ tipo: 'RETIRO', montoCentavos: 100, concepto: null, proveedorId: null, claveSolicitud: 'k-1' }))
      expect(e.estado).toBe(estado)
      expect(e.codigo).toBe(codigo)
      expect(e.message).toBe(mensaje)
    }
  })

  it('ADR 0019: 200 = la clave ya estaba, no se registró otro', async () => {
    const { cliente } = fetchFalso({ estado: 200, cuerpo: MOV_INGRESO })
    const m = await cliente.registrarMovimiento({ tipo: 'INGRESO', montoCentavos: 1_000_000, concepto: 'x', proveedorId: null, claveSolicitud: 'k-1' })
    expect(m).toEqual({ ...RESUMEN_CAMEL.movimientos[0], yaRegistrado: true })
  })

  it('RNF-12: 201 con monto no entero → error genérico', async () => {
    const { cliente } = fetchFalso({ estado: 201, cuerpo: { ...MOV_INGRESO, monto_centavos: 1000.5 } })
    const e = await capturar(cliente.registrarMovimiento({ tipo: 'INGRESO', montoCentavos: 1000, concepto: 'x', proveedorId: null, claveSolicitud: 'k-1' }))
    expect(e.codigo).toBe('error_interno')
    expect(e.message).toBe(MENSAJE_GENERICO)
  })
})

// RF-20, supuestos 1 y 14, ADR 0019: el X no trae esperado ni diferencia; lo
// que se imprime con Enter es lo que se vio (mismo «hasta»).
describe('cajaApi: cierreX (X)', () => {
  it('ver: {imprimir:false, hasta:null} → resumen mapeado; imprimir: manda el hasta del resumen visto', async () => {
    const { cliente, llamadas } = fetchFalso(
      { estado: 200, cuerpo: { turno_id: 12, hasta: RESUMEN.hasta, resumen: RESUMEN } },
      { estado: 200, cuerpo: { turno_id: 12, hasta: RESUMEN.hasta, resumen: RESUMEN } },
    )
    const visto = await cliente.cierreX({ imprimir: false })
    expect(visto).toEqual({ turnoId: 12, hasta: RESUMEN.hasta, resumen: RESUMEN_CAMEL })
    await cliente.cierreX({ imprimir: true, hasta: visto.hasta })
    expect(llamadas.map((l) => [l.metodo, l.ruta, l.cuerpo])).toEqual([
      ['POST', '/api/caja/turno/cierre-x', { imprimir: false, hasta: null }],
      ['POST', '/api/caja/turno/cierre-x', { imprimir: true, hasta: RESUMEN.hasta }],
    ])
  })

  it('RN-22 (0122): trae los cobros de cuenta anulados en el turno, por medio y cuenta', async () => {
    const resumen = {
      ...RESUMEN,
      cobros_cc_anulados_efectivo_centavos: 800_000,
      cobros_cc_anulados: [
        { medio: 'EFECTIVO', cuenta_cobro_id: null, cuenta_nombre: null, cantidad: 1, monto_centavos: 800_000 },
        { medio: 'TRANSFERENCIA', cuenta_cobro_id: 3, cuenta_nombre: 'Mercado Pago', cantidad: 2, monto_centavos: 500_000 },
      ],
    }
    const { cliente } = fetchFalso({ estado: 200, cuerpo: { turno_id: 12, hasta: RESUMEN.hasta, resumen } })
    const visto = await cliente.cierreX({ imprimir: false })
    expect(visto.resumen.cobrosCcAnuladosEfectivoCentavos).toBe(800_000)
    expect(visto.resumen.cobrosCcAnulados).toEqual([
      { medio: 'EFECTIVO', cuentaNombre: null, cantidad: 1, montoCentavos: 800_000 },
      { medio: 'TRANSFERENCIA', cuentaNombre: 'Mercado Pago', cantidad: 2, montoCentavos: 500_000 },
    ])
  })

  it('RN-28.1: trae las ventas sin sistema; sin ninguna no viene nada', async () => {
    const s = { cantidad: 3, monto_centavos: 2_130_000, por_medio: [{ medio: 'EFECTIVO', monto_centavos: 1_380_000 }, { medio: 'TRANSFERENCIA', monto_centavos: 750_000 }], efectivo_ya_contado_centavos: 1_380_000 }
    const leer = async (sin_sistema: object | null) =>
      (await fetchFalso({ estado: 200, cuerpo: { turno_id: 12, hasta: RESUMEN.hasta, resumen: { ...RESUMEN, sin_sistema } } }).cliente.cierreX({ imprimir: false })).resumen.sinSistema
    expect(await leer(s)).toEqual({
      cantidad: 3,
      montoCentavos: 2_130_000,
      porMedio: [{ medio: 'EFECTIVO', montoCentavos: 1_380_000 }, { medio: 'TRANSFERENCIA', montoCentavos: 750_000 }],
      efectivoYaContadoCentavos: 1_380_000,
    })
    expect(await leer(null)).toBeUndefined()
  })

  it('RF-20: trae las deudas cobradas con medios digitales, por medio y cuenta', async () => {
    const resumen = { ...RESUMEN, cobros_cc_digitales: [{ medio: 'TRANSFERENCIA', cuenta_cobro_id: 3, cuenta_nombre: 'Banco Beto', monto_centavos: 50_000 }] }
    const { cliente } = fetchFalso({ estado: 200, cuerpo: { turno_id: 12, hasta: RESUMEN.hasta, resumen } })
    const visto = await cliente.cierreX({ imprimir: false })
    expect(visto.resumen.cobrosCcDigitales).toEqual([{ medio: 'TRANSFERENCIA', cuentaNombre: 'Banco Beto', montoCentavos: 50_000 }])
  })

  it('arqueo ciego: aunque el backend mandara un esperado, el X no lo expone', async () => {
    const { cliente } = fetchFalso({
      estado: 200,
      cuerpo: {
        turno_id: 12,
        hasta: RESUMEN.hasta,
        resumen: { ...RESUMEN, esperado_efectivo_centavos: 1_970_000 },
        esperado_efectivo_centavos: 1_970_000,
        diferencia_centavos: 0,
      },
    })
    const x = await cliente.cierreX({ imprimir: false })
    for (const k of clavesProfundas(x)) {
      expect(k.toLowerCase(), k).not.toMatch(/esperado|diferencia|contado/)
    }
  })

  it('409 sin_turno → ErrorApi', async () => {
    const { cliente } = fetchFalso(errorBackend(409, 'sin_turno', 'Primero abrí el turno.'))
    const e = await capturar(cliente.cierreX({ imprimir: false }))
    expect(e.codigo).toBe('sin_turno')
  })
})

// RF-20, decisión del Dueño (F2 no guarda), ADR 0019 (esperado_visto).
describe('cajaApi: previaZ (F2 y paso 1 del Z) y cerrarZ', () => {
  it('F2 $30.000 en el turno de HU-18 → esperado, contado y diferencia en centavos', async () => {
    const { cliente, llamadas } = fetchFalso({
      estado: 200,
      cuerpo: { resumen: RESUMEN, esperado_efectivo_centavos: 3_000_000, contado_efectivo_centavos: 3_000_000, diferencia_centavos: 0 },
    })
    const p = await cliente.previaZ(3_000_000)
    expect(llamadas).toEqual([{ ruta: '/api/caja/turno/cierre-z/previa', metodo: 'POST', cuerpo: { contado_efectivo_centavos: 3_000_000 } }])
    expect(p).toEqual({
      resumen: RESUMEN_CAMEL,
      esperadoEfectivoCentavos: 3_000_000,
      contadoEfectivoCentavos: 3_000_000,
      diferenciaCentavos: 0,
    })
  })

  it('RF-20, RF-21 (I10): la previa trae los cobros de cuenta que esperan una transferencia', async () => {
    const { cliente } = fetchFalso({
      estado: 200,
      cuerpo: {
        resumen: RESUMEN, esperado_efectivo_centavos: 1, contado_efectivo_centavos: 1, diferencia_centavos: 0,
        esperas_cuenta: [{ espera_id: 4, cliente_id: 9, cliente_nombre: 'Rosa', monto_centavos: 500_000, llego: true }],
      },
    })
    expect((await cliente.previaZ(1)).esperasCuenta).toEqual([{ esperaId: 4, clienteId: 9, clienteNombre: 'Rosa', montoCentavos: 500_000, llego: true }])
  })

  it('Z con diferencia calculada: contado $19.500, esperado visto $19.700 → faltante −$200 y tickets en espera', async () => {
    const { cliente, llamadas } = fetchFalso({
      estado: 200,
      cuerpo: {
        turno_id: 12,
        resumen: RESUMEN,
        esperado_efectivo_centavos: 1_970_000,
        contado_efectivo_centavos: 1_950_000,
        diferencia_centavos: -20_000,
        cierre: '2026-12-05T18:01:00.000Z',
        tickets_en_espera: 1,
      },
    })
    const z = await cliente.cerrarZ(1_950_000, 1_970_000)
    expect(llamadas).toEqual([
      {
        ruta: '/api/caja/turno/cierre-z',
        metodo: 'POST',
        cuerpo: { contado_efectivo_centavos: 1_950_000, esperado_visto_centavos: 1_970_000 },
      },
    ])
    expect(z).toEqual({
      turnoId: 12,
      resumen: RESUMEN_CAMEL,
      esperadoEfectivoCentavos: 1_970_000,
      contadoEfectivoCentavos: 1_950_000,
      diferenciaCentavos: -20_000,
      cierre: '2026-12-05T18:01:00.000Z',
      ticketsEnEspera: 1,
    })
  })

  it('T-PC6-14: cerrarZ no manda frase_backup y mapea backup {estado, texto} (frase_ignorada no se expone)', async () => {
    const { cliente, llamadas } = fetchFalso({
      estado: 200,
      cuerpo: {
        turno_id: 12,
        resumen: RESUMEN,
        esperado_efectivo_centavos: 1_970_000,
        contado_efectivo_centavos: 1_950_000,
        diferencia_centavos: -20_000,
        cierre: '2026-12-05T18:01:00.000Z',
        tickets_en_espera: 0,
        backup: { estado: 'SIN_FRASE', texto: 'No se hizo: faltó la contraseña de las copias', frase_ignorada: true },
      },
    })
    const z = await cliente.cerrarZ(1_950_000, 1_970_000)
    expect(llamadas[0].cuerpo).toEqual({ contado_efectivo_centavos: 1_950_000, esperado_visto_centavos: 1_970_000 })
    expect(z.backup).toEqual({ estado: 'SIN_FRASE', texto: 'No se hizo: faltó la contraseña de las copias' })
  })

  it('409 esperado_cambio y 409 ticket_en_curso → ErrorApi con código y mensaje del backend (la pantalla decide)', async () => {
    for (const [codigo, mensaje] of [
      ['esperado_cambio', 'La caja cambió mientras contabas. Revisá el resumen de nuevo.'],
      ['ticket_en_curso', 'Cobrá, cancelá o poné en espera el ticket antes de cerrar.'],
    ]) {
      const { cliente } = fetchFalso(errorBackend(409, codigo, mensaje))
      const e = await capturar(cliente.cerrarZ(1_950_000, 1_970_000))
      expect(e.estado).toBe(409)
      expect(e.codigo).toBe(codigo)
      expect(e.message).toBe(mensaje)
    }
  })

  it('400 datos_invalidos del contado → ErrorApi', async () => {
    const { cliente } = fetchFalso(errorBackend(400, 'datos_invalidos', 'El efectivo contado tiene que ser un importe entre $0 y $100.000.000.'))
    const e = await capturar(cliente.previaZ(0))
    expect(e.codigo).toBe('datos_invalidos')
  })

  it('RNF-12: diferencia no entera o tickets_en_espera inválido → error genérico', async () => {
    const malo1 = fetchFalso({
      estado: 200,
      cuerpo: { resumen: RESUMEN, esperado_efectivo_centavos: 1, contado_efectivo_centavos: 1, diferencia_centavos: 0.5 },
    })
    expect((await capturar(malo1.cliente.previaZ(1))).codigo).toBe('error_interno')
    const malo2 = fetchFalso({
      estado: 200,
      cuerpo: {
        turno_id: 12,
        resumen: RESUMEN,
        esperado_efectivo_centavos: 1,
        contado_efectivo_centavos: 1,
        diferencia_centavos: 0,
        cierre: '2026-12-05T18:01:00.000Z',
        tickets_en_espera: '1',
      },
    })
    expect((await capturar(malo2.cliente.cerrarZ(1, 1))).codigo).toBe('error_interno')
  })
})

// Supuesto 6: F6 lista los últimos 10 Z (más reciente primero) y reimprime.
describe('cajaApi: listarCierres y reimprimirCierre (F6)', () => {
  it('GET /api/caja/cierres?limite=10 por defecto; respeta el orden del backend', async () => {
    const { cliente, llamadas } = fetchFalso({
      estado: 200,
      cuerpo: [
        { turno_id: 12, apertura: '2026-12-05T11:00:00.000Z', cierre: '2026-12-05T18:01:00.000Z', diferencia_centavos: -20_000 },
        { turno_id: 11, apertura: '2026-12-04T11:00:00.000Z', cierre: '2026-12-04T18:00:00.000Z', diferencia_centavos: 0 },
      ],
    })
    const l = await cliente.listarCierres()
    expect(llamadas).toEqual([{ ruta: '/api/caja/cierres?limite=10', metodo: 'GET', cuerpo: undefined }])
    expect(l).toEqual([
      { turnoId: 12, apertura: '2026-12-05T11:00:00.000Z', cierre: '2026-12-05T18:01:00.000Z', diferenciaCentavos: -20_000 },
      { turnoId: 11, apertura: '2026-12-04T11:00:00.000Z', cierre: '2026-12-04T18:00:00.000Z', diferenciaCentavos: 0 },
    ])
  })

  it('lista vacía → []', async () => {
    const { cliente } = fetchFalso({ estado: 200, cuerpo: [] })
    await expect(cliente.listarCierres()).resolves.toEqual([])
  })

  // RN-21, ADR 0141: el Cajero no ve la diferencia del cierre de otro.
  it('último cierre: con diferencia, sin ella (null) y sin cierres', async () => {
    const u = { cierre: '2026-12-05T18:01:00.000Z', cerrado_por: 'Ana', contado_efectivo_centavos: 5_000_000, diferencia_centavos: null }
    const a = fetchFalso({ estado: 200, cuerpo: { ultimo: u } })
    await expect(a.cliente.ultimoCierre()).resolves.toEqual({ cierre: u.cierre, cerradoPor: 'Ana', contadoEfectivoCentavos: 5_000_000, diferenciaCentavos: null })
    expect(a.llamadas).toEqual([{ ruta: '/api/caja/ultimo-cierre', metodo: 'GET', cuerpo: undefined }])
    const b = fetchFalso({ estado: 200, cuerpo: { ultimo: { ...u, diferencia_centavos: -100 } } })
    expect((await b.cliente.ultimoCierre())?.diferenciaCentavos).toBe(-100)
    await expect(fetchFalso({ estado: 200, cuerpo: { ultimo: null } }).cliente.ultimoCierre()).resolves.toBeNull()
  })

  it('reimprimir: POST /api/caja/cierres/12/reimprimir sin cuerpo; 202 vacío resuelve', async () => {
    const { cliente, llamadas } = fetchFalso({ estado: 202 })
    await expect(cliente.reimprimirCierre(12)).resolves.toBeUndefined()
    expect(llamadas).toEqual([{ ruta: '/api/caja/cierres/12/reimprimir', metodo: 'POST', cuerpo: undefined }])
  })

  it('404 no_existe → ErrorApi «Ese cierre no existe.»', async () => {
    const { cliente } = fetchFalso(errorBackend(404, 'no_existe', 'Ese cierre no existe.'))
    const e = await capturar(cliente.reimprimirCierre(99))
    expect(e.estado).toBe(404)
    expect(e.codigo).toBe('no_existe')
    expect(e.message).toBe('Ese cierre no existe.')
  })

  it('turnoId que no es entero positivo → no pide nada', async () => {
    const { cliente, llamadas } = fetchFalso({ estado: 202 })
    for (const id of [0, -1, 1.5, Number.NaN]) {
      await expect(cliente.reimprimirCierre(id), String(id)).rejects.toThrow()
    }
    expect(llamadas).toHaveLength(0)
  })
})

// RF-20 (propuesta 0135, T-NUE-130): el aviso de retiro es sí o no; cualquier otra cosa no avisa.
describe('cajaApi: conviene un retiro', () => {
  it.each([[{ avisar: true }, true], [{ avisar: false }, false], [{}, false], [{ avisar: 1 }, false]])('%j → %s', async (cuerpo, quiero) => {
    const f = vi.fn(async () => new Response(JSON.stringify(cuerpo), { status: 200, headers: { 'Content-Type': 'application/json' } }))
    expect(await crearClienteCaja(crearApi({ fetch: f as unknown as typeof fetch })).convieneRetiro()).toBe(quiero)
    expect(f).toHaveBeenCalledWith('/api/caja/turno/aviso-retiro', expect.objectContaining({ method: 'GET' }))
  })
})
