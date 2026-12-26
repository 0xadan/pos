// T-PC2-09 tanda 3: lógica pura de cobros recibidos sin DOM.
// RF-80 RN-23 RNF-03 RNF-04 CP-51 @PC-2 Acepta.
//
// Contrato esperado en frontend/src/lib/cobrosRecibidos.ts:
//   Tipos: EstadoCobroRecibido, TipoCobroRecibido, EstadoConsultaCobros,
//          CobroRecibido, EstadoCuentaCobros
//   Parseo seguro (sin payer): cobroRecibidoDeJSON(o), estadoCuentaCobrosDeJSON(o)
//   Cliente HTTP: crearClienteCobrosRecibidos(api) -> { listar, actualizar, configurarCuenta }
//   Puras:
//     fusionarCobrosRecibidos(actuales, entrantes) -> CobroRecibido[] (dedup id/operación, orden fechaPago DESC, id DESC)
//     filtrarCobrosPanel(cobros, cuentaCobroId, limite = 10) -> CobroRecibido[]
//     evaluarAvisoCobrosNuevos({ entrantes, cuentas, sonidoEvento?, modalCobroAbierto }) -> { sonar, resaltarIDs }
//     hayCuentaSinConexion(cuentas) -> boolean
//     ultimaConsultaVisible(cuentas, cuentaCobroId?) -> string | null
//     etiquetaEstadoCobro(estado) -> 'Recibido' | 'A revisar' | 'A facturar' | 'No es venta'
//     etiquetaTipoCobro(tipo) -> 'Transferencia CVU' | 'Envío MP' | 'Otro ingreso'
import { describe, expect, it, vi } from 'vitest'
import { crearApi } from './api'
import {
  cobroRecibidoDeJSON,
  crearClienteCobrosRecibidos,
  estadoCuentaCobrosDeJSON,
  etiquetaEstadoCobro,
  etiquetaTipoCobro,
  etiquetaVinculoCobro,
  contarCobrosPendientes,
  textoCobrosNuevos,
  evaluarAvisoCobrosNuevos,
  filtrarCobrosPanel,
  fusionarCobrosRecibidos,
  hayCuentaSinConexion,
  ultimaConsultaVisible,
  type CobroRecibido,
  type EstadoCuentaCobros,
} from './cobrosRecibidos'

function cobro(p: Partial<CobroRecibido> = {}): CobroRecibido {
  return {
    id: 1,
    cuentaCobroId: 10,
    cuentaNombre: 'MP Principal',
    operacionId: '900001',
    montoCentavos: 350_000,
    fechaPago: '2026-12-09T15:00:00.000Z',
    tipo: 'TRANSFERENCIA_CVU',
    estado: 'Recibido',
    pagoId: null,
    ventaNumeroTicket: null,
    e2eFin: '123456',
    ...p,
  }
}

function cuentaEstado(p: Partial<EstadoCuentaCobros> = {}): EstadoCuentaCobros {
  return {
    cuentaCobroId: 10,
    cuentaNombre: 'MP Principal',
    verCobros: true,
    sonidoCobros: true,
    ultimaConsultaEn: '2026-12-09T15:05:00.000Z',
    ultimoIntentoEn: '2026-12-09T15:05:00.000Z',
    estadoConsulta: 'OK',
    ...p,
  }
}

function armarCliente(...respuestas: unknown[]) {
  const fetch = vi.fn(
    async () =>
      new Response(JSON.stringify(respuestas.shift()), {
        headers: { 'Content-Type': 'application/json' },
      }),
  )
  const cliente = crearClienteCobrosRecibidos(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch }))
  const llamadas = () =>
    (fetch.mock.calls as unknown as Array<[string, RequestInit]>).map(([url, i]) => [
      i.method,
      url,
      i.body === undefined ? undefined : JSON.parse(String(i.body)),
    ])
  return { cliente, llamadas }
}

describe('parseo seguro y cliente HTTP de cobros recibidos (RF-80, RN-23, RNF-04)', () => {
  // RF-80 RN-23 RNF-04: nunca expone payer aunque llegue en un payload crudo.
  it('cobroRecibidoDeJSON parsea el payload y descarta payer o datos personales', () => {
    const crudo = {
      id: 42,
      cuenta_cobro_id: 7,
      cuenta_nombre: 'MP Caja 1',
      operacion_id: '1345678901234',
      monto_centavos: 120_000,
      fecha_pago: '2026-12-09T14:30:00Z',
      tipo: 'ENVIO_MP',
      estado: 'ARevisar',
      pago_id: null,
      e2e_fin: null,
      payer: { email: 'cliente@ejemplo.com', first_name: 'Juan', identification: { number: '30111222' } },
    }
    const parsed = cobroRecibidoDeJSON(crudo)
    expect(parsed).toEqual({
      id: 42,
      cuentaCobroId: 7,
      cuentaNombre: 'MP Caja 1',
      operacionId: '1345678901234',
      montoCentavos: 120_000,
      fechaPago: '2026-12-09T14:30:00Z',
      tipo: 'ENVIO_MP',
      estado: 'ARevisar',
      pagoId: null,
      e2eFin: null,
      ventaNumeroTicket: null,
    })
    expect('payer' in parsed).toBe(false)
    expect(JSON.stringify(parsed)).not.toContain('cliente@ejemplo.com')
    expect(JSON.stringify(parsed)).not.toContain('Juan')
  })

  // RF-80: parseo de estado de cuenta con última consulta nullable.
  it('estadoCuentaCobrosDeJSON parsea estado de consulta y fechas', () => {
    const parsed = estadoCuentaCobrosDeJSON({
      cuenta_cobro_id: 8,
      cuenta_nombre: 'MP Silenciosa',
      ver_cobros: true,
      sonido_cobros: false,
      ultima_consulta_en: null,
      ultimo_intento_en: '2026-12-09T15:00:00Z',
      estado_consulta: 'SIN_CONEXION',
    })
    expect(parsed).toEqual({
      cuentaCobroId: 8,
      cuentaNombre: 'MP Silenciosa',
      verCobros: true,
      sonidoCobros: false,
      ultimaConsultaEn: null,
      ultimoIntentoEn: '2026-12-09T15:00:00Z',
      estadoConsulta: 'SIN_CONEXION',
    })
  })

  // RF-80: llamadas HTTP a listar, actualizar y configurar cuenta con PIN.
  it('crearClienteCobrosRecibidos arma rutas, query y cuerpo JSON esperados', async () => {
    const { cliente, llamadas } = armarCliente(
      {
        cobros: [
          {
            id: 1,
            cuenta_cobro_id: 10,
            cuenta_nombre: 'MP Principal',
            operacion_id: '900001',
            monto_centavos: 350_000,
            fecha_pago: '2026-12-09T15:00:00Z',
            tipo: 'TRANSFERENCIA_CVU',
            estado: 'Recibido',
            pago_id: null,
            e2e_fin: '123456',
          },
        ],
        cuentas: [
          {
            cuenta_cobro_id: 10,
            cuenta_nombre: 'MP Principal',
            ver_cobros: true,
            sonido_cobros: true,
            ultima_consulta_en: '2026-12-09T15:05:00Z',
            ultimo_intento_en: '2026-12-09T15:05:00Z',
            estado_consulta: 'OK',
          },
        ],
      },
      { ok: true },
      {
        cuenta: {
          id: 10,
          cuit: '20123456786',
          tipo: 'MP',
          nombre: 'MP Principal',
          alias: null,
          cvu: null,
          terminal_id: null,
          admite_transferencia: true,
          admite_qr: true,
          admite_tarjeta: false,
          activo: true,
          created_at: '2026-12-09T10:00:00Z',
          updated_at: '2026-12-09T15:06:00Z',
          ver_cobros: true,
          sonido_cobros: false,
          tiene_token: true,
        },
        sin_cambios: false,
      },
    )

    const listado = await cliente.listar({ cuentaCobroId: 10, estado: 'Recibido', limite: 50 })
    expect(listado.cobros).toHaveLength(1)
    expect(listado.cuentas).toHaveLength(1)

    await cliente.actualizar()
    const resConfig = await cliente.configurarCuenta(10, { verCobros: true, sonidoCobros: false, pin: '7391' })
    expect(resConfig.sinCambios).toBe(false)
    expect(resConfig.cuenta.id).toBe(10)

    expect(llamadas()).toEqual([
      ['GET', '/api/cobros-recibidos?cuenta_cobro_id=10&estado=Recibido&limite=50', undefined],
      ['POST', '/api/cobros-recibidos/actualizar', {}],
      ['PUT', '/api/cuentas-cobro/10/cobros', { ver_cobros: true, sonido_cobros: false, pin: '7391' }],
    ])
  })
})

describe('fusión, deduplicación y filtro del panel (RF-80, CP-51, Acepta)', () => {
  // RF-80 CP-51 Acepta: el mismo cobro llegado por HTTP y por WS no se duplica.
  it('fusionarCobrosRecibidos deduplica por id y mantiene orden fechaPago DESC, id DESC', () => {
    const c1 = cobro({ id: 1, fechaPago: '2026-12-09T15:00:00Z', montoCentavos: 350_000 })
    const c2 = cobro({ id: 2, fechaPago: '2026-12-09T15:02:00Z', operacionId: '900002', montoCentavos: 120_000 })
    const c3 = cobro({ id: 3, fechaPago: '2026-12-09T15:02:00Z', operacionId: '900003', montoCentavos: 80_000 })

    const fusionado = fusionarCobrosRecibidos([c1, c2], [c2, c3, c1])
    expect(fusionado.map((x) => x.id)).toEqual([3, 2, 1])
  })

  // RF-80: evita duplicar si coincide cuentaCobroId + operacionId.
  it('fusionarCobrosRecibidos evita duplicados con misma cuenta y operacionId', () => {
    const a = cobro({ id: 10, cuentaCobroId: 5, operacionId: 'OP-777', fechaPago: '2026-12-09T15:00:00Z' })
    const b = cobro({ id: 10, cuentaCobroId: 5, operacionId: 'OP-777', fechaPago: '2026-12-09T15:00:00Z', estado: 'ARevisar' })
    const res = fusionarCobrosRecibidos([a], [b])
    expect(res).toHaveLength(1)
    expect(res[0].estado).toBe('ARevisar')
  })

  // RF-80: filtro por cuenta (todas vs una específica) y tope de 10 en el panel.
  it('filtrarCobrosPanel filtra por cuenta y recorta a los últimos 10', () => {
    const lista: CobroRecibido[] = []
    for (let i = 1; i <= 14; i++) {
      lista.push(
        cobro({
          id: i,
          cuentaCobroId: i % 2 === 0 ? 20 : 10,
          cuentaNombre: i % 2 === 0 ? 'Cuenta B' : 'Cuenta A',
          operacionId: String(1000 + i),
          fechaPago: `2026-12-09T15:${String(i).padStart(2, '0')}:00Z`,
        }),
      )
    }
    const ordenados = fusionarCobrosRecibidos([], lista)
    const todas = filtrarCobrosPanel(ordenados, null)
    expect(todas).toHaveLength(10)
    expect(todas[0].id).toBe(14)
    expect(todas[9].id).toBe(5)

    const soloCuentaB = filtrarCobrosPanel(ordenados, 20)
    expect(soloCuentaB.every((x) => x.cuentaCobroId === 20)).toBe(true)
    expect(soloCuentaB).toHaveLength(7)
  })
})

describe('aviso con sonido, silencio y modal de cobro abierto (RF-80, CP-51, Acepta)', () => {
  const cuentas: EstadoCuentaCobros[] = [
    cuentaEstado({ cuentaCobroId: 10, cuentaNombre: 'MP Sonido', sonidoCobros: true }),
    cuentaEstado({ cuentaCobroId: 20, cuentaNombre: 'MP Silenciosa', sonidoCobros: false }),
  ]

  // RF-80 CP-51: cuenta con sonido prendido + sin modal de cobro -> suena y resalta.
  it('suena y resalta cuando entra cobro en cuenta con sonidoCobros=true y sin modal de cobro', () => {
    const entrantes = [cobro({ id: 51, cuentaCobroId: 10 })]
    expect(
      evaluarAvisoCobrosNuevos({
        entrantes,
        cuentas,
        modalCobroAbierto: false,
      }),
    ).toEqual({
      sonar: true,
      resaltarIDs: [51],
    })
  })

  // RF-80 CP-51: cuenta con sonido apagado -> resalta sin sonar.
  it('resalta sin sonar cuando entra cobro en cuenta con sonidoCobros=false (CP-51)', () => {
    const entrantes = [cobro({ id: 52, cuentaCobroId: 20 })]
    expect(
      evaluarAvisoCobrosNuevos({
        entrantes,
        cuentas,
        modalCobroAbierto: false,
      }),
    ).toEqual({
      sonar: false,
      resaltarIDs: [52],
    })
  })

  // RF-80 CP-51 Acepta: con modal de cobro abierto no suena ni interrumpe, pero entra al panel.
  it('con modalCobroAbierto=true nunca suena pero devuelve resaltarIDs para el panel', () => {
    const entrantes = [cobro({ id: 53, cuentaCobroId: 10 })]
    expect(
      evaluarAvisoCobrosNuevos({
        entrantes,
        cuentas,
        sonidoEvento: true,
        modalCobroAbierto: true,
      }),
    ).toEqual({
      sonar: false,
      resaltarIDs: [53],
    })
  })

  // RF-80: sin cobros nuevos no suena ni resalta.
  it('sin entrantes no suena ni resalta nada', () => {
    expect(
      evaluarAvisoCobrosNuevos({
        entrantes: [],
        cuentas,
        modalCobroAbierto: false,
      }),
    ).toEqual({
      sonar: false,
      resaltarIDs: [],
    })
  })
})

describe('estado offline, última consulta y etiquetas (RF-80, RN-23, RNF-03)', () => {
  // RF-80 RNF-03: detecta caída de conexión solo en cuentas monitoreadas.
  it('hayCuentaSinConexion devuelve true si alguna cuenta monitoreada está SIN_CONEXION', () => {
    expect(
      hayCuentaSinConexion([
        cuentaEstado({ cuentaCobroId: 1, verCobros: true, estadoConsulta: 'OK' }),
        cuentaEstado({ cuentaCobroId: 2, verCobros: false, estadoConsulta: 'SIN_CONEXION' }),
      ]),
    ).toBe(false)

    expect(
      hayCuentaSinConexion([
        cuentaEstado({ cuentaCobroId: 1, verCobros: true, estadoConsulta: 'OK' }),
        cuentaEstado({ cuentaCobroId: 2, verCobros: true, estadoConsulta: 'SIN_CONEXION' }),
      ]),
    ).toBe(true)
  })

  // RF-80 RNF-03: conserva la última consulta exitosa aunque el último intento falle.
  it('ultimaConsultaVisible devuelve la última consulta exitosa más reciente', () => {
    const cuentas: EstadoCuentaCobros[] = [
      cuentaEstado({
        cuentaCobroId: 10,
        verCobros: true,
        ultimaConsultaEn: '2026-12-09T14:50:00Z',
        estadoConsulta: 'SIN_CONEXION',
      }),
      cuentaEstado({
        cuentaCobroId: 20,
        verCobros: true,
        ultimaConsultaEn: '2026-12-09T15:02:00Z',
        estadoConsulta: 'OK',
      }),
    ]
    expect(ultimaConsultaVisible(cuentas)).toBe('2026-12-09T15:02:00Z')
    expect(ultimaConsultaVisible(cuentas, 10)).toBe('2026-12-09T14:50:00Z')
    expect(ultimaConsultaVisible([cuentaEstado({ ultimaConsultaEn: null })])).toBeNull()
  })

  // RN-23 RF-80: etiquetas en español rioplatense.
  it('etiquetaEstadoCobro y etiquetaTipoCobro devuelven textos claros en español', () => {
    expect(etiquetaEstadoCobro('Recibido')).toBe('Recibido')
    expect(etiquetaEstadoCobro('ARevisar')).toBe('Para revisar')
    expect(etiquetaEstadoCobro('AFacturar')).toBe('Para facturar')
    expect(etiquetaEstadoCobro('NoEsVenta')).toBe('No es venta')

    expect(etiquetaTipoCobro('TRANSFERENCIA_CVU')).toBe('Transferencia CVU')
    expect(etiquetaTipoCobro('ENVIO_MP')).toBe('Envío MP')
    expect(etiquetaTipoCobro('OTRO_INGRESO')).toBe('Otro ingreso')
  })
})

// T-PC2-07 Tanda 1. RF-80, RN-23, RN-12, CU-01 @PC-2: cobros vinculados a una venta.
//
// Contrato nuevo (frontend/src/lib/cobrosRecibidos.ts):
//   export function etiquetaVinculoCobro(c: CobroRecibido, numeroVenta: number | null): string | null
//     - pagoId === null -> null (no está vinculado)
//     - Recibido/NoEsVenta con pagoId (transferencia integrada) -> 'vinculado a la venta N'
//     - ARevisar con pagoId (vínculo manual RN-23.3)            -> 'vinculado a la venta N' (ADR 0113)
//     - numeroVenta null (venta aún no resuelta)                 -> 'vinculado a una venta' (ADR 0113)
//   filtrarCobrosPanel NO excluye los vinculados (se muestran en el panel de caja y en Cobros recibidos).
//   evaluarAvisoCobrosNuevos no suena por cobros con pagoId (ni integrados ni manuales); si entra
//   alguno sin pagoId junto con ellos, suena como siempre.
describe('cobro vinculado a una venta (T-PC2-07, RN-23.3, RN-12)', () => {
  const cuentas: EstadoCuentaCobros[] = [cuentaEstado({ cuentaCobroId: 10, sonidoCobros: true })]

  it('las dos etiquetas de vínculo y null si no está vinculado', () => {
    expect(etiquetaVinculoCobro(cobro({ estado: 'Recibido', pagoId: 77 }), 41)).toBe('vinculado a la venta 41')
    expect(etiquetaVinculoCobro(cobro({ estado: 'ARevisar', pagoId: 77 }), 41)).toBe(
      'vinculado a la venta 41', // ADR 0113: unido a una venta ya no pide revisión
    )
    expect(etiquetaVinculoCobro(cobro({ estado: 'NoEsVenta', pagoId: 77 }), 41)).toBe('vinculado a la venta 41')
    expect(etiquetaVinculoCobro(cobro({ estado: 'ARevisar', pagoId: null }), null)).toBeNull()
    expect(etiquetaVinculoCobro(cobro({ estado: 'Recibido', pagoId: null }), 41)).toBeNull()
  })

  it('sin número de venta resuelto no inventa un número', () => {
    expect(etiquetaVinculoCobro(cobro({ estado: 'Recibido', pagoId: 77 }), null)).toBe('vinculado a una venta')
    expect(etiquetaVinculoCobro(cobro({ estado: 'ARevisar', pagoId: 77 }), null)).toBe(
      'vinculado a una venta', // ADR 0113: unido a una venta ya no pide revisión
    )
  })

  it('filtrarCobrosPanel no excluye los vinculados', () => {
    const lista = [
      cobro({ id: 3, operacionId: 'c', pagoId: 77, estado: 'ARevisar' }),
      cobro({ id: 2, operacionId: 'b', pagoId: 78, estado: 'Recibido' }),
      cobro({ id: 1, operacionId: 'a', pagoId: null }),
    ]
    expect(filtrarCobrosPanel(lista, null).map((c) => c.id)).toEqual([3, 2, 1])
  })

  it('un cobro vinculado no suena; si entra uno libre junto con él, sí', () => {
    const integrado = cobro({ id: 61, operacionId: 'x', estado: 'Recibido', pagoId: 77 })
    const manual = cobro({ id: 62, operacionId: 'y', estado: 'ARevisar', pagoId: 78 })
    const libre = cobro({ id: 63, operacionId: 'z', pagoId: null })
    expect(evaluarAvisoCobrosNuevos({ entrantes: [integrado, manual], cuentas, modalCobroAbierto: false }).sonar).toBe(false)
    expect(
      evaluarAvisoCobrosNuevos({ entrantes: [integrado, manual], cuentas, sonidoEvento: true, modalCobroAbierto: false }).sonar,
    ).toBe(false)
    expect(evaluarAvisoCobrosNuevos({ entrantes: [integrado, libre], cuentas, modalCobroAbierto: false }).sonar).toBe(true)
  })

  it('cobroRecibidoDeJSON conserva pago_id del vínculo', () => {
    const c = cobroRecibidoDeJSON({
      id: 5, cuenta_cobro_id: 10, cuenta_nombre: 'MP Principal', operacion_id: '900005', monto_centavos: 130_000,
      fecha_pago: '2026-12-09T15:00:00Z', tipo: 'TRANSFERENCIA_CVU', estado: 'ARevisar', pago_id: 77, e2e_fin: null,
    })
    expect(c.pagoId).toBe(77)
    expect(c.estado).toBe('ARevisar')
  })
})

// T-PC2-07 tanda 3. RF-80, RN-23 @PC-2: el listado trae `venta_numero_ticket` del cobro vinculado.
//   CobroRecibido suma ventaNumeroTicket: number | null (JSON `venta_numero_ticket`; ausente o null = null).
describe('cobroRecibidoDeJSON: venta del vínculo (T-PC2-07)', () => {
  const base = {
    id: 1, cuenta_cobro_id: 2, cuenta_nombre: 'MP', operacion_id: 'mp:9', monto_centavos: 350_000,
    fecha_pago: '2026-12-11T15:00:00Z', tipo: 'TRANSFERENCIA_CVU', estado: 'ARevisar', pago_id: 5,
  }
  it('mapea venta_numero_ticket', () => {
    expect(cobroRecibidoDeJSON({ ...base, venta_numero_ticket: 12 })).toMatchObject({ pagoId: 5, ventaNumeroTicket: 12 })
  })
  it('sin vínculo o sin el campo queda en null', () => {
    expect(cobroRecibidoDeJSON({ ...base, pago_id: null, venta_numero_ticket: null })).toMatchObject({ pagoId: null, ventaNumeroTicket: null })
    expect(cobroRecibidoDeJSON(base).ventaNumeroTicket).toBeNull()
  })
})

describe('contarCobrosPendientes (T-DIS-02, botón de la caja)', () => {
  it('cuenta Recibido y A revisar de las cuentas con ver_cobros', () => {
    const cuentas = [cuentaEstado({ cuentaCobroId: 10, verCobros: true }), cuentaEstado({ cuentaCobroId: 11, verCobros: false })]
    const cobros = [
      cobro({ id: 1, cuentaCobroId: 10, estado: 'Recibido' }),
      cobro({ id: 2, cuentaCobroId: 10, estado: 'ARevisar' }),
      cobro({ id: 3, cuentaCobroId: 10, estado: 'AFacturar' }),
      cobro({ id: 4, cuentaCobroId: 10, estado: 'NoEsVenta' }),
      cobro({ id: 5, cuentaCobroId: 11, estado: 'Recibido' }),
      // Atado a una venta de la caja: ya está resuelto, no cuenta.
      cobro({ id: 6, cuentaCobroId: 10, estado: 'Recibido', pagoId: 90 }),
    ]
    expect(contarCobrosPendientes(cobros, cuentas)).toBe(2)
    expect(contarCobrosPendientes([], cuentas)).toBe(0)
  })
})

describe('textoCobrosNuevos (relevamiento completo, decisión 2)', () => {
  it('singular y plural como la píldora del lienzo', () => {
    expect(textoCobrosNuevos(1)).toBe('1 nuevo')
    expect(textoCobrosNuevos(2)).toBe('2 nuevos')
    expect(textoCobrosNuevos(9)).toBe('9 nuevos')
  })
})
