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
import { crearApi } from './api'
import {
  accionesCobro,
  accionesCuenta,
  comprobanteCobroDeJSON,
  crearClienteCobrosFacturacion,
  estadoFacturacionCuenta,
  etiquetaFiscalCobro,
  etiquetaMotivoARevisar,
  motivoARevisarDeJSON,
  type CobroConFactura,
  type ComprobanteCobro,
  type CuentaFacturacion,
} from './cobrosFacturacion'

function comp(p: Partial<ComprobanteCobro> = {}): ComprobanteCobro {
  return { id: 5, estado: 'FacturadaCAE', numero: 12, montoCentavos: 350_000, cobroRecibidoId: 1, ...p }
}
function cobro(p: Partial<CobroConFactura> = {}): CobroConFactura {
  return { id: 1, estado: 'Recibido', pagoId: null, comprobante: null, motivoARevisar: null, ...p }
}
const cuentaConRubro: Pick<CuentaFacturacion, 'rubroId'> = { rubroId: 3 }

describe('accionesCobro: botones por estado, vínculo y comprobante (RF-81, RN-23.3)', () => {
  // CP-48: Recibido sin vínculo ni factura: se puede facturar a mano, marcar «No es venta»; sin NC.
  it('Recibido libre: facturar y No es venta', () => {
    expect(accionesCobro(cobro(), cuentaConRubro)).toMatchObject({
      facturar: true, noEsVenta: true, volverARevisar: false, notaCredito: false,
    })
  })
  // Hueco 13: facturar a mano exige el rubro de la cuenta; avisa por qué no.
  it('sin rubro en la cuenta no se puede facturar y avisa', () => {
    const a = accionesCobro(cobro(), { rubroId: null })
    expect(a.facturar).toBe(false)
    expect(a.aviso).toMatch(/rubro/i)
    expect(a.noEsVenta).toBe(true)
  })
  it('ARevisar sin vínculo: facturar y No es venta', () => {
    expect(accionesCobro(cobro({ estado: 'ARevisar', motivoARevisar: 'MONTO_DESDE_TOPE' }), cuentaConRubro)).toMatchObject({
      facturar: true, noEsVenta: true,
    })
  })
  // ADR 0035: un cobro vinculado a una venta no se factura a mano (CP-49).
  it('vinculado a una venta: no se factura ni se marca No es venta', () => {
    expect(accionesCobro(cobro({ estado: 'ARevisar', pagoId: 9 }), cuentaConRubro)).toMatchObject({
      facturar: false, noEsVenta: false, volverARevisar: false,
    })
  })
  // AFacturar es final (hueco 4): sin facturar, sin No es venta, sin volver.
  it('AFacturar con factura autorizada: solo nota de crédito', () => {
    expect(accionesCobro(cobro({ estado: 'AFacturar', comprobante: comp() }), cuentaConRubro)).toMatchObject({
      facturar: false, noEsVenta: false, volverARevisar: false, notaCredito: true,
    })
  })
  it('NC también para un cobro vinculado cuya factura es del cobro (hueco 10)', () => {
    expect(
      accionesCobro(cobro({ estado: 'AFacturar', pagoId: 9, comprobante: comp({ cobroRecibidoId: 1 }) }), cuentaConRubro).notaCredito,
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
      accionesCobro(cobro({ estado: 'AFacturar', comprobante: comp({ estado: 'ConNCParcial' }) }), cuentaConRubro).notaCredito,
    ).toBe(true)
  })
  // ADR 0044: factura en trámite o rechazada no admite NC.
  it.each(['PendienteCAE', 'RechazadaARCA', 'Descartado', 'AnuladaConNC'] as const)('comprobante %s: sin NC', (estado) => {
    expect(accionesCobro(cobro({ estado: 'AFacturar', comprobante: comp({ estado }) }), cuentaConRubro).notaCredito).toBe(false)
  })
  it('NC pendiente bloquea otra NC', () => {
    const a = accionesCobro(cobro({ estado: 'AFacturar', comprobante: comp(), ncPendiente: true }), cuentaConRubro)
    expect(a.notaCredito).toBe(false)
  })
  // Descartado no se refactura (ADR 0045) y no hay estado nuevo.
  it('comprobante Descartado: no se factura de nuevo', () => {
    expect(
      accionesCobro(cobro({ estado: 'AFacturar', comprobante: comp({ estado: 'Descartado' }) }), cuentaConRubro).facturar,
    ).toBe(false)
  })
  it('NoEsVenta: solo Volver a revisar', () => {
    expect(accionesCobro(cobro({ estado: 'NoEsVenta' }), cuentaConRubro)).toMatchObject({
      facturar: false, noEsVenta: false, volverARevisar: true, notaCredito: false,
    })
  })
  // Hueco 11: la pausa no afecta a mano; la función ni recibe la pausa.
  it('Recibido en cuenta pausada sigue facturable a mano', () => {
    expect(accionesCobro(cobro(), { rubroId: 3, pausada: true } as CuentaFacturacion).facturar).toBe(true)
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
    expect(motivoARevisarDeJSON('MONTO_DESDE_TOPE')).toBe('MONTO_DESDE_TOPE')
    expect(motivoARevisarDeJSON('MAS_DE_5_DIAS')).toBe('MAS_DE_5_DIAS')
    expect(motivoARevisarDeJSON('RUBRO_NO_HABILITADO')).toBe('RUBRO_NO_HABILITADO')
    expect(motivoARevisarDeJSON(null)).toBeNull()
    expect(motivoARevisarDeJSON('<script>')).toBeNull()
    expect(motivoARevisarDeJSON(42)).toBeNull()
  })
  it('etiquetas en rioplatense', () => {
    expect(etiquetaMotivoARevisar('MONTO_DESDE_TOPE')).toMatch(/tope/i)
    expect(etiquetaMotivoARevisar('MAS_DE_5_DIAS')).toMatch(/5 días/)
    expect(etiquetaMotivoARevisar('RUBRO_NO_HABILITADO')).toMatch(/rubro/i)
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
    expect(accionesCuenta(base)).toEqual({ activar: true, pausar: false, reanudar: false })
  })
  it('activa: solo pausar', () => {
    const c = { ...base, facturarAutomatico: true, facturarDesde: '2026-12-12T10:00:00Z', rubroId: 3 }
    expect(estadoFacturacionCuenta(c)).toBe('ACTIVA')
    expect(accionesCuenta(c)).toEqual({ activar: false, pausar: true, reanudar: false })
  })
  it('pausada: solo reanudar', () => {
    const c = { ...base, facturarAutomatico: true, facturarDesde: '2026-12-12T10:00:00Z', rubroId: 3, pausada: true }
    expect(estadoFacturacionCuenta(c)).toBe('PAUSADA')
    expect(accionesCuenta(c)).toEqual({ activar: false, pausar: false, reanudar: true })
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
    await cliente.facturar(42)
    await cliente.noEsVenta(42)
    await cliente.volverARevisar(42)
    await cliente.notaCredito(42, { montoCentavos: 150_000, pin: '1234' })
    expect(llamadas()).toEqual([
      ['PUT', '/api/cuentas-cobro/7/facturacion', { activo: true, rubro_id: 3, pin: '1234' }],
      ['POST', '/api/cobros-recibidos/42/facturar', undefined],
      ['POST', '/api/cobros-recibidos/42/no-es-venta', undefined],
      ['POST', '/api/cobros-recibidos/42/volver-a-revisar', undefined],
      ['POST', '/api/fiscal/cobros-recibidos/42/nota-credito', { monto_centavos: 150_000, pin: '1234' }],
    ])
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
