// T-PC3-11 tanda 1 (frontend): lógica pura de facturación de cobros recibidos, sin DOM.
// RF-81 RN-23 RN-21 CP-48 CP-49 CP-50 (sin escenario Gherkin @PC-3: hueco 1 del plan).
//
// Contrato esperado en frontend/src/lib/cobrosFacturacion.ts (ver 03-pruebas-frontend.md):
//   comprobanteCobroDeJSON(o) -> ComprobanteCobro | null
//   motivoARevisarDeJSON(v) -> MotivoARevisar | null
//   etiquetaMotivoARevisar(m) -> string
//   etiquetaFiscalCobro(cobro) -> string | null
//   accionesCobro(cobro, cuenta) -> { facturar, noEsVenta, volverARevisar, notaCredito, aviso }
//   estadoFacturacionCuenta(cuenta) -> 'APAGADA' | 'ACTIVA' | 'PAUSADA'
//   accionesCuenta(cuenta) -> { activar, pausar, reanudar } (cada una pide PIN)
//   crearClienteCobrosFacturacion(api) -> { configurarFacturacion, facturar, noEsVenta, volverARevisar, notaCredito }
import { describe, expect, it, vi } from 'vitest'
import { crearApi, ErrorApi } from './api'
import {
  accionesCobro,
  avisoFacturarSolos,
  comprobanteCobroDeJSON,
  crearClienteCobrosFacturacion,
  pideElPin,
  datosFacturacion,
  estadoFacturacionCuenta,
  etiquetaFiscalCobro,
  llavesAlFacturar,
  llavesAlVer,
  etiquetaMotivoARevisar,
  motivoARevisarDeJSON,
  pagosPosiblesDe,
  type CobroConFactura,
  type ComprobanteCobro,
  type CuentaFacturacion,
  dudasDe,
  confirmacionFacturar,
  facturarConDudasVistas,
  importeAFacturar,
} from './cobrosFacturacion'
import { cobroComoFactura, type CobroRecibido } from './cobrosRecibidos'
import { avisoDeDuda } from './cobrosRecibidosVista'

function comp(p: Partial<ComprobanteCobro> = {}): ComprobanteCobro {
  return { id: 5, estado: 'FacturadaCAE', numero: 12, montoCentavos: 350_000, cobroRecibidoId: 1, ...p }
}
function cobro(p: Partial<CobroConFactura> = {}): CobroConFactura {
  return { id: 1, estado: 'Recibido', pagoId: null, comprobante: null, motivoARevisar: null, ...p }
}
const cuentaConRubro: Pick<CuentaFacturacion, 'rubroId'> = { rubroId: 3 }
const TOPE = 1_000_000_000

describe('accionesCobro: botones por estado, vínculo y comprobante (RF-81, RN-23.3)', () => {
  // CP-48: Recibido sin vínculo ni factura: se puede facturar a mano, marcar «No es venta»; sin NC.
  it('Recibido libre: facturar y No es venta', () => {
    expect(accionesCobro(cobro(), cuentaConRubro, TOPE)).toMatchObject({
      facturar: true, noEsVenta: true, volverARevisar: false, notaCredito: false,
    })
  })
  // Hueco 13: facturar a mano exige el rubro de la cuenta; avisa por qué no.
  it('sin rubro en la cuenta no se puede facturar y avisa', () => {
    const a = accionesCobro(cobro(), { rubroId: null })
    expect(a.facturar).toBe(false)
    expect(a.freno).toBe('sin_rubro')
    expect(a.noEsVenta).toBe(true)
  })
  // RF-81 RN-23.3 (T7): AFacturar sin comprobante cargado (aún no llegó) no se ofrece facturar ni marcar No es venta.
  it('AFacturar sin comprobante: no se factura ni se marca No es venta', () => {
    expect(accionesCobro(cobro({ estado: 'AFacturar', comprobante: null }), cuentaConRubro, TOPE)).toMatchObject({
      facturar: false, noEsVenta: false, volverARevisar: false, notaCredito: false,
    })
  })
  it('ARevisar sin vínculo: facturar y No es venta', () => {
    expect(accionesCobro(cobro({ estado: 'ARevisar', motivoARevisar: 'tope' }), cuentaConRubro, TOPE)).toMatchObject({
      facturar: true, noEsVenta: true,
    })
  })
  // ADR 0035: un cobro vinculado a una venta no se factura a mano (CP-49).
  it('vinculado a una venta: no se factura ni se marca No es venta', () => {
    expect(accionesCobro(cobro({ estado: 'ARevisar', pagoId: 9 }), cuentaConRubro, TOPE)).toMatchObject({
      facturar: false, noEsVenta: false, volverARevisar: false,
    })
  })
  // AFacturar es final (hueco 4): sin facturar, sin No es venta, sin volver.
  it('AFacturar con factura autorizada: solo nota de crédito', () => {
    expect(accionesCobro(cobro({ estado: 'AFacturar', comprobante: comp() }), cuentaConRubro, TOPE)).toMatchObject({
      facturar: false, noEsVenta: false, volverARevisar: false, notaCredito: true,
    })
  })
  it('NC también para un cobro vinculado cuya factura es del cobro (hueco 10)', () => {
    expect(
      accionesCobro(cobro({ estado: 'AFacturar', pagoId: 9, comprobante: comp({ cobroRecibidoId: 1 }) }), cuentaConRubro, TOPE).notaCredito,
    ).toBe(true)
  })
  // 12′: si la factura es de la venta (sin cobro_recibido_id), la NC sale por la devolución.
  it('factura de la venta: sin NC en la pantalla y avisa que sale por la devolución', () => {
    const a = accionesCobro(
      cobro({ estado: 'AFacturar', pagoId: 9, comprobante: comp({ cobroRecibidoId: null }) }),
      cuentaConRubro,
    )
    expect(a.notaCredito).toBe(false)
    expect(a.aviso).toMatch(/devoluci/i)
  })
  it('NC con nota parcial previa sigue habilitada', () => {
    expect(
      accionesCobro(cobro({ estado: 'AFacturar', comprobante: comp({ estado: 'ConNCParcial' }) }), cuentaConRubro, TOPE).notaCredito,
    ).toBe(true)
  })
  // ADR 0044: factura en trámite o rechazada no admite NC.
  it.each(['PendienteCAE', 'RechazadaARCA', 'Descartado', 'AnuladaConNC'] as const)('comprobante %s: sin NC', (estado) => {
    expect(accionesCobro(cobro({ estado: 'AFacturar', comprobante: comp({ estado }) }), cuentaConRubro, TOPE).notaCredito).toBe(false)
  })
  // RN-09 / F2: «Facturar» a mano se deshabilita desde el tope (>=) o sin tope conocido.
  it('Facturar con tope: habilitado bajo el tope, no en el tope ni sobre él, ni sin tope conocido', () => {
    const c = (m: number) => cobro({ montoCentavos: m })
    expect(accionesCobro(c(TOPE - 1), cuentaConRubro, TOPE).facturar).toBe(true)
    const igual = accionesCobro(c(TOPE), cuentaConRubro, TOPE)
    expect(igual.facturar).toBe(false)
    expect(igual.aviso).toMatch(/tope/i)
    expect(accionesCobro(c(TOPE + 1), cuentaConRubro, TOPE).facturar).toBe(false)
    const sinSaber = accionesCobro(c(100), cuentaConRubro, null)
    expect(sinSaber.facturar).toBe(false)
    expect(sinSaber.freno).toBe('sin_tope')
    expect(accionesCobro(c(TOPE * 2), cuentaConRubro, 0).facturar).toBe(true)
  })
  // Descartado no se refactura (ADR 0045) y no hay estado nuevo.
  it('comprobante Descartado: no se factura de nuevo', () => {
    expect(
      accionesCobro(cobro({ estado: 'AFacturar', comprobante: comp({ estado: 'Descartado' }) }), cuentaConRubro, TOPE).facturar,
    ).toBe(false)
  })
  it('NoEsVenta: solo Volver a revisar', () => {
    expect(accionesCobro(cobro({ estado: 'NoEsVenta' }), cuentaConRubro, TOPE)).toMatchObject({
      facturar: false, noEsVenta: false, volverARevisar: true, notaCredito: false,
    })
  })
  // Hueco 11: la pausa no afecta a mano; la función ni recibe la pausa.
  it('Recibido en cuenta pausada sigue facturable a mano', () => {
    expect(accionesCobro(cobro(), { rubroId: 3, pausada: true } as CuentaFacturacion, TOPE).facturar).toBe(true)
  })
})

describe('etiquetas fiscales del cobro (RF-81)', () => {
  it('sin comprobante no hay etiqueta fiscal', () => {
    expect(etiquetaFiscalCobro(cobro())).toBeNull()
  })
  it('autorizada: «Factura C N° 12»', () => {
    expect(etiquetaFiscalCobro(cobro({ estado: 'AFacturar', comprobante: comp() }))).toBe('Factura C N° 12')
  })
  it('en trámite', () => {
    expect(etiquetaFiscalCobro(cobro({ estado: 'AFacturar', comprobante: comp({ estado: 'PendienteCAE', numero: null }) }))).toBe(
      'Factura en trámite',
    )
  })
  it('rechazada', () => {
    expect(etiquetaFiscalCobro(cobro({ estado: 'AFacturar', comprobante: comp({ estado: 'RechazadaARCA' }) }))).toBe(
      'Factura rechazada por ARCA',
    )
  })
  it('descartada: revisar a mano (sin estado nuevo)', () => {
    expect(etiquetaFiscalCobro(cobro({ estado: 'AFacturar', comprobante: comp({ estado: 'Descartado' }) }))).toBe(
      'Factura descartada: revisar a mano',
    )
  })
  it('con NC parcial y anulada', () => {
    expect(etiquetaFiscalCobro(cobro({ estado: 'AFacturar', comprobante: comp({ estado: 'ConNCParcial' }) }))).toBe(
      'Factura C N° 12 · con nota de crédito parcial',
    )
    expect(etiquetaFiscalCobro(cobro({ estado: 'AFacturar', comprobante: comp({ estado: 'AnuladaConNC' }) }))).toBe(
      'Factura C N° 12 · anulada con nota de crédito',
    )
  })
})

describe('motivo de «A revisar» (RN-23.4)', () => {
  it('parsea los motivos conocidos y descarta lo desconocido', () => {
    // Códigos que emite el backend (pagos/dominio/facturacion_cobro.go) + rubro_no_habilitado.
    for (const m of ['tope', 'vencido', 'tipo', 'cuenta_apagada', 'antes_de_activar', 'vinculado', 'rubro_no_habilitado']) {
      expect(motivoARevisarDeJSON(m)).toBe(m)
    }
    expect(motivoARevisarDeJSON('MONTO_DESDE_TOPE')).toBeNull()
    expect(motivoARevisarDeJSON(null)).toBeNull()
    expect(motivoARevisarDeJSON('<script>')).toBeNull()
    expect(motivoARevisarDeJSON(42)).toBeNull()
  })
  it.each([
      ['tope', /tope/i],
      ['vencido', /5 días/],
      ['tipo', /transferencia/i],
      ['cuenta_apagada', /apagada/i],
      ['antes_de_activar', /antes de activar/i],
      ['vinculado', /venta/i],
      ['rubro_no_habilitado', /rubro/i],
    ] as const)('texto de %s', (m, re) => {
      expect(etiquetaMotivoARevisar(m)).toMatch(re)
    })
  it('un código desconocido tiene texto genérico', () => {
    expect(etiquetaMotivoARevisar('algo_nuevo')).toBe('Hay que revisarlo a mano')
  })
})

describe('parseo del comprobante asociado', () => {
  it('lee estado, número, monto y cobro_recibido_id; null si no hay', () => {
    expect(
      comprobanteCobroDeJSON({ id: 5, estado: 'FacturadaCAE', numero: 12, monto_centavos: 350000, cobro_recibido_id: 1, cae: '123', extra: 'x' }),
    ).toEqual({ id: 5, estado: 'FacturadaCAE', numero: 12, montoCentavos: 350_000, cobroRecibidoId: 1 })
    expect(comprobanteCobroDeJSON(null)).toBeNull()
    expect(comprobanteCobroDeJSON(undefined)).toBeNull()
  })
  it('estado desconocido o importe no entero se rechaza', () => {
    expect(() => comprobanteCobroDeJSON({ id: 5, estado: 'Rara', numero: 1, monto_centavos: 1, cobro_recibido_id: 1 })).toThrow()
    expect(() => comprobanteCobroDeJSON({ id: 5, estado: 'FacturadaCAE', numero: 1, monto_centavos: 1.5, cobro_recibido_id: 1 })).toThrow()
  })
  it('número nulo mientras está en trámite', () => {
    expect(comprobanteCobroDeJSON({ id: 5, estado: 'PendienteCAE', numero: null, monto_centavos: 100, cobro_recibido_id: 1 })?.numero).toBeNull()
  })
})

describe('estado de la facturación automática por cuenta (RF-81, RN-23.2)', () => {
  const base: CuentaFacturacion = { facturarAutomatico: false, facturarDesde: null, rubroId: null, pausada: false }
  it('apagada de fábrica: solo activar', () => {
    expect(estadoFacturacionCuenta(base)).toBe('APAGADA')
  })
  it('activa: solo pausar', () => {
    const c = { ...base, facturarAutomatico: true, facturarDesde: '2026-12-12T10:00:00Z', rubroId: 3 }
    expect(estadoFacturacionCuenta(c)).toBe('ACTIVA')
  })
  it('pausada: solo reanudar', () => {
    const c = { ...base, facturarAutomatico: true, facturarDesde: '2026-12-12T10:00:00Z', rubroId: 3, pausada: true }
    expect(estadoFacturacionCuenta(c)).toBe('PAUSADA')
  })
})

function armar(...respuestas: unknown[]) {
  const fetch = vi.fn(
    async () => new Response(JSON.stringify(respuestas.shift() ?? {}), { headers: { 'Content-Type': 'application/json' } }),
  )
  const cliente = crearClienteCobrosFacturacion(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch }))
  const llamadas = () =>
    (fetch.mock.calls as unknown as Array<[string, RequestInit]>).map(([url, i]) => [
      i.method,
      url,
      i.body === undefined ? undefined : JSON.parse(String(i.body)),
    ])
  return { cliente, llamadas }
}

describe('cliente HTTP de facturación de cobros (RF-81, RN-21)', () => {
  it('arma rutas, métodos y cuerpos del plan', async () => {
    const { cliente, llamadas } = armar({}, {}, {}, {}, {})
    await cliente.configurarFacturacion(7, { activo: true, rubroId: 3, pin: '1234' })
    await cliente.facturar(42, '1234')
    await cliente.noEsVenta(42)
    await cliente.volverARevisar(42)
    await cliente.notaCredito(42, { montoCentavos: 150_000, pin: '1234' })
    expect(llamadas()).toEqual([
      ['PUT', '/api/cuentas-cobro/7/facturacion', { activo: true, rubro_id: 3, pin: '1234' }],
      ['POST', '/api/cobros-recibidos/42/facturar', { pin: '1234' }],
      ['POST', '/api/cobros-recibidos/42/no-es-venta', undefined],
      ['POST', '/api/cobros-recibidos/42/volver-a-revisar', undefined],
      ['POST', '/api/fiscal/cobros-recibidos/42/nota-credito', { monto_centavos: 150_000, pin: '1234' }],
    ])
  })
  // N-37, RN-21, ADR 0084: «No es venta» va sin cuerpo; tras `pin_requerido` se repite con el PIN del Dueño.
  it('no es venta: sin PIN no manda cuerpo; con PIN lo manda', async () => {
    const { cliente, llamadas } = armar({}, {})
    await cliente.noEsVenta(42, '')
    await cliente.noEsVenta(42, '1234')
    expect(llamadas()).toEqual([
      ['POST', '/api/cobros-recibidos/42/no-es-venta', undefined],
      ['POST', '/api/cobros-recibidos/42/no-es-venta', { pin: '1234' }],
    ])
  })
  // N-37: solo `pin_requerido` abre la ventana del PIN, con la frase del backend.
  it('pideElPin reconoce solo pin_requerido', () => {
    const frase = 'Ingresá el PIN del Dueño para marcar que no es venta.'
    expect(pideElPin(new ErrorApi('pin_requerido', frase, 403))).toBe(frase)
    expect(pideElPin(new ErrorApi('estado_invalido', 'No.', 409))).toBeNull()
    expect(pideElPin(new Error('x'))).toBeNull()
  })
  // N-08, D20, ADR 0114: con una devolución parcial se dice por cuánto sale la factura, no «por el total».
  it('devuelto: el aviso dice el importe que queda', () => {
    const e = new ErrorApi('pago_anotado', 'x', 409, {
      motivos: [{ motivo: 'devuelto', mensaje: 'm', monto_devuelto_centavos: 50_000, monto_a_facturar_centavos: 300_050 }],
    })
    const [d] = dudasDe(e)
    expect(d.aFacturarCentavos).toBe(300_050)
    expect(avisoDeDuda(d, new Date()).texto).toBe('Si lo facturás, sale por $3.000,50.')
  })
  // D20 (ADR 0114): la primera ventana ya dice el importe que va a salir.
  it('confirmacionFacturar: con plata devuelta, lo que queda; sin devolución, lo que entró', () => {
    const c = { montoCentavos: 350_050, cuentaNombre: 'MP Local' }
    expect(importeAFacturar(c)).toBe(350_050)
    expect(confirmacionFacturar(c)).toMatchObject({ titulo: '¿Facturar $3.500,50?', resto: 'por lo que entró en MP Local.' })
    const devuelto = { ...c, montoAFacturarCentavos: 300_050 }
    expect(importeAFacturar(devuelto)).toBe(300_050)
    expect(confirmacionFacturar(devuelto)).toMatchObject({ titulo: '¿Facturar $3.000,50?', resto: 'por lo que quedó en MP Local después de la devolución.' })
    expect(importeAFacturar({ ...c, montoAFacturarCentavos: 0 })).toBe(0)
  })
  // U-141 (propuesta 0161, punto 12): las dudas se leen antes, sin PIN.
  it('leerDudas pide la lectura del cobro y la entiende como el 409', async () => {
    const { cliente, llamadas } = armar({ motivos: [{ motivo: 'cobro_abierto', mensaje: 'm' }], candidatos: [] })
    expect(await cliente.leerDudas(42)).toMatchObject({ candidatos: [], dudas: [{ motivo: 'cobro_abierto', mensaje: 'm' }] })
    expect(llamadas()[0].slice(0, 2)).toEqual(['GET', '/api/cobros-recibidos/42/dudas'])
  })
  // U-141: «Facturar igual» confirma solo lo que el Dueño ya vio. Mercado Pago se consulta recién después del PIN: si ahí
  // aparece una devolución u otra duda, se muestra antes de confirmar.
  describe('facturarConDudasVistas', () => {
    const anotado = { pago_id: 5, fecha_hora: '2026-12-24T13:31:00Z', medio: 'QR', monto_centavos: 850_000, cuenta: 'Local', venta_numero_ticket: 1284, cobro_de_cuenta: false, cliente: '', factura: null }
    const aviso = (motivos: unknown[], candidatos: unknown[] = [anotado]) => new ErrorApi('pago_anotado', 'x', 409, { motivos, candidatos })
    const PAGO = { motivo: 'pago_anotado', mensaje: 'm' }
    const devuelto = (quedan: number) => ({ motivo: 'devuelto', mensaje: 'm', monto_devuelto_centavos: 850_000 - quedan, monto_a_facturar_centavos: quedan })
    const vistas = (e: ErrorApi) => ({ dudas: dudasDe(e), candidatos: pagosPosiblesDe(e) })
    const probar = async (visto: ErrorApi, rechazo: unknown) => {
      const pedidos: [string, boolean][] = []
      const facturar = async (pin: string, confirmar: boolean) => {
        pedidos.push([pin, confirmar])
        if (!confirmar && rechazo) throw rechazo
      }
      const error = await facturarConDudasVistas(facturar, '1234', vistas(visto)).then(() => null, (e: unknown) => e)
      return { pedidos, error }
    }

    it('las mismas dudas, o menos: confirma', async () => {
      expect(await probar(aviso([PAGO]), aviso([PAGO]))).toEqual({ pedidos: [['1234', false], ['1234', true]], error: null })
      expect((await probar(aviso([PAGO, devuelto(1)]), aviso([PAGO]))).pedidos).toHaveLength(2)
      expect((await probar(aviso([PAGO]), null)).pedidos).toEqual([['1234', false]])
    })
    it('una duda nueva, otro importe u otro pago: no confirma y devuelve el aviso', async () => {
      const otro = { ...anotado, pago_id: 6 }
      for (const [visto, nuevo] of [
        [aviso([PAGO]), aviso([PAGO, { motivo: 'sin_comprobar', mensaje: 'm' }])],
        [aviso([devuelto(500_000)]), aviso([devuelto(300_000)])],
        [aviso([PAGO]), aviso([PAGO], [anotado, otro])],
      ]) {
        expect(await probar(visto, nuevo)).toEqual({ pedidos: [['1234', false]], error: nuevo })
      }
    })
    it('un 409 sin motivos legibles u otro error no se confirman solos', async () => {
      for (const e of [new ErrorApi('pago_anotado', 'x', 409), new ErrorApi('cobro_devuelto', 'x', 409), new ErrorApi('pin_incorrecto', 'x', 403)]) {
        expect(await probar(aviso([PAGO]), e)).toEqual({ pedidos: [['1234', false]], error: e })
      }
    })
  })
  // RF-81, RN-21, ADR 0111: «Facturar igual» repite con confirmar y el PIN; el 409 trae los pagos anotados.
  it('facturar igual manda pin y confirmar, y lee los candidatos del 409', async () => {
    const { cliente, llamadas } = armar({})
    await cliente.facturar(42, '1234', true)
    expect(llamadas()[0][2]).toEqual({ pin: '1234', confirmar: true })
    const e = new ErrorApi('pago_anotado', 'Puede ser un pago anotado.', 409, {
      candidatos: [
        {
          pago_id: 5, fecha_hora: '2026-12-24T13:31:00Z', medio: 'QR', monto_centavos: 850_000, cuenta_cobro_id: 1, cuenta: 'Local',
          venta_numero_ticket: 1284, cobro_de_cuenta: false, cliente: '', factura: { estado: 'FacturadaCAE', numero: 1902, punto_venta: 3 },
        },
      ],
    })
    expect(pagosPosiblesDe(e)).toEqual([
      {
        pagoId: 5, fechaHora: '2026-12-24T13:31:00Z', medio: 'QR', montoCentavos: 850_000, cuenta: 'Local', ventaNumeroTicket: 1284,
        cobroDeCuenta: false, cliente: '', factura: { estado: 'FacturadaCAE', numero: 1902, puntoVenta: 3 },
      },
    ])
    expect(pagosPosiblesDe(new Error('x'))).toEqual([])
  })
  it('NC total: sin monto_centavos en el cuerpo', async () => {
    const { cliente, llamadas } = armar({})
    await cliente.notaCredito(42, { pin: '1234' })
    expect(llamadas()[0][2]).toEqual({ pin: '1234' })
  })
  it('pausar mantiene el rubro y manda activo=false', async () => {
    const { cliente, llamadas } = armar({})
    await cliente.configurarFacturacion(7, { activo: false, rubroId: 3, pin: '1234' })
    expect(llamadas()[0][2]).toEqual({ activo: false, rubro_id: 3, pin: '1234' })
  })
  it('la NC rechaza montos no enteros antes de enviar', async () => {
    const { cliente } = armar({})
    await expect(cliente.notaCredito(42, { montoCentavos: 10.5, pin: '1234' })).rejects.toThrow()
  })
})

describe('leerTopeConsumidorFinal', () => {
  const apiCon = (r: unknown, falla = false) => ({ pedir: vi.fn(async () => { if (falla) throw new Error('x'); return r }) }) as never
  it('lee el tope de la sección flags; null si falta o falla', async () => {
    const { leerTopeConsumidorFinal } = await import('./cobrosFacturacion')
    expect(await leerTopeConsumidorFinal(apiCon({ flags: { valores: { arca_tope_consumidor_final_centavos: 1_000_000_000 } } }))).toBe(1_000_000_000)
    expect(await leerTopeConsumidorFinal(apiCon({ flags: { valores: {} } }))).toBeNull()
    expect(await leerTopeConsumidorFinal(apiCon(null, true))).toBeNull()
  })
})

// RN-09 CP-08 (corrección H3 de PC-3): «sobre el tope» usa exigeReceptor de cobro.ts (igual o superior; tope 0 = nunca).
describe('accionesCobro: tope de RN-09 con la regla compartida (RN-09, CP-08)', () => {
  it.each([
    ['un centavo menos', TOPE - 1, TOPE, true],
    ['igual al tope', TOPE, TOPE, false],
    ['un centavo más', TOPE + 1, TOPE, false],
    ['tope 0 = sin tope', TOPE * 5, 0, true],
  ] as const)('%s', (_n, monto, tope, facturar) => {
    const a = accionesCobro(cobro({ estado: 'ARevisar', montoCentavos: monto }), cuentaConRubro, tope)
    expect(a.facturar).toBe(facturar)
    if (!facturar) expect(a.aviso).toBe('El monto llega al tope de consumidor final: no se factura desde acá.')
  })

  // ADR 0114: con una parte devuelta la factura sale por lo que quedó, y el servidor compara eso con el tope.
  it.each([
    ['lo que quedó no llega al tope', TOPE - 1, true],
    ['lo que quedó es igual al tope', TOPE, false],
    ['lo que quedó pasa el tope', TOPE + 1, false],
  ] as const)('con devolución parcial: %s', (_n, aFacturar, facturar) => {
    const recibido: CobroRecibido = {
      id: 1, cuentaCobroId: 1, cuentaNombre: 'MP', operacionId: 'x', montoCentavos: TOPE * 2, fechaPago: '2026-12-22T14:00:00.000Z',
      tipo: 'TRANSFERENCIA_CVU', estado: 'ARevisar', pagoId: null, ventaNumeroTicket: null, e2eFin: null, montoAFacturarCentavos: aFacturar,
    }
    const a = accionesCobro(cobroComoFactura(recibido), cuentaConRubro, TOPE)
    expect(a.facturar).toBe(facturar)
    expect(a.aviso).toBe(facturar ? null : 'El monto llega al tope de consumidor final: no se factura desde acá.')
  })
})

// RF-81 RN-23 (ADR 0114): el 409 de «Facturar» trae un motivo por cada duda.
describe('dudasDe y los motivos nuevos', () => {
  it('lee los motivos con sus datos', () => {
    const e = new ErrorApi('pago_anotado', 'x', 409, {
      motivos: [
        { motivo: 'devuelto', mensaje: 'm', monto_devuelto_centavos: 100 },
        { motivo: 'ticket_en_espera', mensaje: 'm', tickets: [{ venta_id: 1, numero_ticket: 12, hora: '2026-12-22T14:00:00.000Z', total_centavos: 850000, en_espera: true }] },
        { motivo: 'monto_distinto_venta', mensaje: 'm', venta_numero_ticket: 7 },
      ],
    })
    expect(dudasDe(e)).toMatchObject([
      { motivo: 'devuelto', devueltoCentavos: 100 },
      { motivo: 'ticket_en_espera', tickets: [{ numeroTicket: 12, totalCentavos: 850000, enEspera: true }] },
      { motivo: 'monto_distinto_venta', ventaNumeroTicket: 7 },
    ])
    expect(dudasDe(new ErrorApi('pago_anotado', 'x', 409))).toEqual([])
    const ahora = new Date('2026-12-22T18:00:00.000Z')
    const avisos = dudasDe(e).map((d) => avisoDeDuda(d, ahora))
    expect(avisos[0]?.titulo).toBe('Mercado Pago devolvió $1 de este cobro.')
    expect(avisos[1]?.texto).toContain('Ticket 12 de hoy 11:00 · $8.500 · en espera.')
    expect(avisos[2]?.titulo).toBe('A esa hora está la venta 7, por otro monto.')
  })

  // Auditoría 2026-12-26, B-007: «Facturar» a mano pregunta antes a Mercado Pago; si no contesta, avisa.
  it('avisa cuando no se pudo preguntar a Mercado Pago por la devolución', () => {
    const e = new ErrorApi('pago_anotado', 'x', 409, { motivos: [{ motivo: 'sin_comprobar', mensaje: 'm' }] })
    expect(dudasDe(e).map((d) => avisoDeDuda(d, new Date('2026-12-22T18:00:00.000Z')))).toEqual([
      { titulo: 'No se pudo preguntar a Mercado Pago si este cobro se devolvió.', texto: 'Revisalo en la app antes de facturarlo.' },
    ])
  })

  it('textos de «no figura» y «restaurado» en la lista', () => {
    expect(etiquetaMotivoARevisar('no_figura')).toBe('Mercado Pago no lo muestra: revisalo en la app')
    expect(etiquetaMotivoARevisar('restaurado')).toBe('Puede haberse facturado antes de recuperar la copia')
  })
})

describe('«Ver los cobros» y «Facturarlos solos» van atadas (RF-80, RF-81, RN-23.2)', () => {
  it('apagar «Ver» apaga «Facturarlos solos»; prenderla no la prende', () => {
    expect(llavesAlVer({ verCobros: true, facturar: true }, false)).toEqual({ verCobros: false, facturar: false })
    expect(llavesAlVer({ verCobros: false, facturar: false }, true)).toEqual({ verCobros: true, facturar: false })
  })
  it('prender «Facturarlos solos» prende «Ver»; apagarla no la toca', () => {
    expect(llavesAlFacturar({ verCobros: false, facturar: false }, true)).toEqual({ verCobros: true, facturar: true })
    expect(llavesAlFacturar({ verCobros: true, facturar: true }, false)).toEqual({ verCobros: true, facturar: false })
  })
  it('avisa antes de guardar que la cuenta deja de facturar y qué pasa al volver a prenderla', () => {
    const antes = { verCobros: true, facturar: true }
    expect(avisoFacturarSolos(antes, antes)).toBeNull()
    expect(avisoFacturarSolos({ verCobros: true, facturar: false }, { verCobros: false, facturar: false })).toBeNull()
    const sinVer = avisoFacturarSolos(antes, { verCobros: false, facturar: false })
    expect(sinVer?.titulo).toBe('Esta cuenta deja de facturar sola.')
    expect(sinVer?.texto).toContain('Sin ver los cobros')
    expect(sinVer?.texto).toContain('solo se factura lo que entre desde ese momento')
    expect(avisoFacturarSolos(antes, { verCobros: true, facturar: false })?.texto).not.toContain('Sin ver los cobros')
  })
  it('avisa al prenderla que lo anterior no se factura solo', () => {
    expect(avisoFacturarSolos({ verCobros: true, facturar: false }, { verCobros: true, facturar: true })?.titulo).toBe('Se factura solo lo que entre desde que guardes.')
  })
  it('avisa si la cuenta ya venía facturando sin ver los cobros', () => {
    const suelta = { verCobros: false, facturar: true }
    expect(avisoFacturarSolos(suelta, suelta)?.titulo).toBe('Esta cuenta no factura los cobros nuevos.')
  })
})

// RF-81 RN-23.2 (auditoría 2026-12-26, U-081): lo que manda «Guardar» de la ficha. El rubro va también con la
// facturación automática apagada: sin él no se puede facturar a mano.
describe('datosFacturacion: lo que se manda al guardar la ficha', () => {
  it.each<[string, boolean, string, unknown]>([
    ['apagada y con rubro', false, '7', { activo: false, rubro_id: 7, pin: '1234' }],
    ['apagada y sin rubro', false, '', { activo: false, rubro_id: null, pin: '1234' }],
    ['prendida y con rubro', true, '7', { activo: true, rubro_id: 7, pin: '1234' }],
  ])('%s', async (_n, facturar, rubro, cuerpo) => {
    const fetch = vi.fn(async (_url: string, _i: RequestInit) => new Response(null, { status: 204 }))
    const cliente = crearClienteCobrosFacturacion(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch }))
    await cliente.configurarFacturacion(3, { ...datosFacturacion(facturar, rubro), pin: '1234' })
    expect(fetch.mock.calls[0]?.[0]).toBe('/api/cuentas-cobro/3/facturacion')
    expect(JSON.parse(String(fetch.mock.calls[0]?.[1].body))).toEqual(cuerpo)
  })
})

// Revisión de dinero de la Tanda 8 (U-081): con el rubro siempre a la vista se podía dejar en «Elegí…» y guardar. El
// backend conserva el rubro anterior, pero la ficha decía «Guardado.» y quedaba vacía.
describe('errorRubroFactura', () => {
  it('no deja prender la facturación sin rubro ni vaciar un rubro ya guardado', async () => {
    const { errorRubroFactura } = await import('./cobrosFacturacion')
    expect(errorRubroFactura(true, '', '')).toBe('Elegí el rubro de facturación antes de activar.')
    expect(errorRubroFactura(false, '', '7')).toBe('El rubro de la factura no se puede dejar vacío: elegí uno.')
    expect(errorRubroFactura(false, '', '')).toBeNull()
    expect(errorRubroFactura(false, '7', '')).toBeNull()
    expect(errorRubroFactura(true, '8', '7')).toBeNull()
  })
})
