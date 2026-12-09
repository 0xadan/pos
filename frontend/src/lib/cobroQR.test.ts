// T-PC2-03 tanda 3: lógica de la espera del QR, sin DOM.
// RF-08 RN-03 RF-77 CU-01 CP-05 CP-36 @PC-2. Decisiones 6, D1, D4 y D6.
//
// Contrato (frontend/src/lib/cobroQR.ts):
//   crearClienteCobroQR(api) → { integrado(), ver(), iniciar(p), verificar(), cancelar(), manual(), entendido(id) }
//     integrado: GET /api/caja/features → mp_integracion_enabled === true
//     iniciar({ cuentaCobroId, montoCentavos, imprimir }); imprimir null no se manda.
//   usaQRIntegrado(flag, cuenta): boolean
//   segundosRestantes(venceEn, ahoraMs): number; formatoCuenta(seg): 'm:ss'
//   botonesDe(cobro): Array<'cancelar'|'verificar'|'manual'|'otro'|'volver'>
//   Estado { cobro, pagados, sinVenta }, puro (devuelve uno nuevo):
//     estadoInicialQR(); alLeer(e, {cobro, pagosSinCobrar}); alRespuesta(e, cobro);
//     alMensajeQR(e, mensajeWS) → { estado, aprobado: boolean }; alEntendido(e, pagosSinVenta)
//   avisosNuevos(e, vistos), mensajeEspera(cobro), textoVentaCobrada(numeroTicket)
import { describe, expect, it, vi } from 'vitest'
import { crearApi } from './api'
import {
  alEntendido,
  alLeer,
  avisosNuevos,
  mensajeEspera,
  textoVentaCobrada,
  alMensajeQR,
  alRespuesta,
  botonesDe,
  crearClienteCobroQR,
  estadoInicialQR,
  formatoCuenta,
  segundosRestantes,
  usaQRIntegrado,
  type CobroQR,
  type EstadoQR,
} from './cobroQR'
import type { CuentaCobro } from './cuentasApi'

const JSON_COBRO = {
  venta_id: 7, numero: 1, estado: 'EsperandoPago', cuenta_cobro_id: 3,
  monto_centavos: 1_300_000, vence_en: '2026-12-08T15:10:00Z', sin_conexion: false, mensaje: '', imprimir: false, revisar_pago: false,
}
const COBRO: CobroQR = {
  ventaId: 7, numero: 1, estado: 'EsperandoPago', cuentaCobroId: 3,
  montoCentavos: 1_300_000, venceEn: '2026-12-08T15:10:00Z', sinConexion: false, mensaje: '', imprimir: false, revisarPago: false,
}
const JSON_PAGADO = {
  venta_id: 7, numero_ticket: 12, cuenta_cobro_id: 3, monto_centavos: 1_300_000,
  mensaje: 'El cliente ya pagó $13.000 con QR, no le cobres de otra forma',
}
const JSON_SIN_VENTA = {
  intento_id: 5, venta_id: 7, numero_ticket: 12, cuenta_cobro_id: 3, monto_centavos: 1_300_000,
  mensaje: 'Entró un pago QR de $13.000 sin venta: devolvelo desde MP',
}
const SIN_VENTA = {
  intentoId: 5, ventaId: 7, numeroTicket: 12, cuentaCobroId: 3, montoCentavos: 1_300_000, mensaje: JSON_SIN_VENTA.mensaje,
}
const lectura = (r: object = {}) => ({ cobro: null, pagosSinCobrar: [], pagosSinVenta: [], ultimoFallido: null, ...r })
const ws = (tipo: string, datos: object) => ({ tipo, datos })
const conCobro = (c: Partial<CobroQR> = {}): EstadoQR => alRespuesta(estadoInicialQR(), { ...COBRO, ...c })

function armar(...cuerpos: unknown[]) {
  const fetch = vi.fn(async () => new Response(JSON.stringify(cuerpos.shift()), { headers: { 'Content-Type': 'application/json' } }))
  const cliente = crearClienteCobroQR(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch }))
  const llamadas = () =>
    (fetch.mock.calls as unknown as Array<[string, RequestInit]>).map(([url, i]) => [
      i.method, url, i.body === undefined ? undefined : JSON.parse(String(i.body)),
    ])
  return { cliente, llamadas }
}

describe('cliente del cobro QR (RF-08)', () => {
  it('iniciar manda cuenta, monto en centavos e imprimir', async () => {
    const { cliente, llamadas } = armar({ cobro: JSON_COBRO }, { cobro: JSON_COBRO })
    expect(await cliente.iniciar({ cuentaCobroId: 3, montoCentavos: 1_300_000, imprimir: false })).toEqual(COBRO)
    await cliente.iniciar({ cuentaCobroId: 3, montoCentavos: 1_300_000, imprimir: null })
    expect(llamadas()).toEqual([
      ['POST', '/api/caja/ticket/cobro-qr', { cuenta_cobro_id: 3, monto_centavos: 1_300_000, imprimir: false }],
      ['POST', '/api/caja/ticket/cobro-qr', { cuenta_cobro_id: 3, monto_centavos: 1_300_000 }],
    ])
  })

  it('verificar, cancelar y manual', async () => {
    const r = { cobro: JSON_COBRO }
    const { cliente, llamadas } = armar(r, r, r)
    await cliente.verificar()
    await cliente.cancelar()
    await cliente.manual()
    expect(llamadas()).toEqual(['verificar', 'cancelar', 'manual'].map((a) => ['POST', `/api/caja/ticket/cobro-qr/${a}`, undefined]))
  })

  it('ver: cobro abierto y pagos sin cobrar (D6)', async () => {
    const { cliente } = armar({ cobro: null, pagos_sin_cobrar: [JSON_PAGADO], pagos_sin_venta: [JSON_SIN_VENTA], ultimo_fallido: JSON_COBRO })
    expect(await cliente.ver()).toEqual({
      cobro: null,
      pagosSinCobrar: [{ ventaId: 7, numeroTicket: 12, cuentaCobroId: 3, montoCentavos: 1_300_000, mensaje: JSON_PAGADO.mensaje }],
      pagosSinVenta: [SIN_VENTA],
      ultimoFallido: COBRO,
    })
  })

  it('entendido manda el intento y devuelve lo que queda', async () => {
    const { cliente, llamadas } = armar({ pagos_sin_venta: [JSON_SIN_VENTA] })
    expect(await cliente.entendido(9)).toEqual([SIN_VENTA])
    expect(llamadas()).toEqual([['POST', '/api/caja/ticket/cobro-qr/entendido', { intento_id: 9 }]])
  })

  it('integrado según el flag', async () => {
    const { cliente, llamadas } = armar({ mp_integracion_enabled: true }, { fiado_enabled: true })
    expect(await cliente.integrado()).toBe(true)
    expect(await cliente.integrado()).toBe(false)
    expect(llamadas()[0]).toEqual(['GET', '/api/caja/features', undefined])
  })
})

// Decisión 6: integrado solo con flag y cuenta MP con caja.
describe('usaQRIntegrado', () => {
  const mp = { tipo: 'MP', tieneToken: true, admiteQr: true, mpExternalPosId: 'CAJA2' } as CuentaCobro
  it.each([
    ['flag y caja', true, mp, true],
    ['flag apagado (HU-16)', false, mp, false],
    ['sin caja', true, { ...mp, mpExternalPosId: null }, false],
    ['sin token', true, { ...mp, tieneToken: false }, false],
    ['manual', true, { ...mp, tipo: 'MANUAL' }, false],
    ['no admite QR', true, { ...mp, admiteQr: false }, false],
  ])('%s', (_, flag, cuenta, quiere) => {
    expect(usaQRIntegrado(flag, cuenta)).toBe(quiere)
  })
})

describe('cuenta regresiva', () => {
  const vence = Date.parse(COBRO.venceEn)
  it.each([
    [600_000, 600, '10:00'],
    [9_200, 10, '0:10'],
    [9_000, 9, '0:09'],
    [0, 0, '0:00'],
    [-5_000, 0, '0:00'],
  ])('faltan %i ms', (ms, seg, texto) => {
    expect(segundosRestantes(COBRO.venceEn, vence - ms)).toBe(seg)
    expect(formatoCuenta(seg)).toBe(texto)
  })
})

describe('botones según el estado (CP-36, RF-77)', () => {
  it.each([
    ['Creado', false, ['cancelar', 'verificar']],
    ['EsperandoPago', false, ['cancelar', 'verificar']],
    ['EsperandoPago', true, ['cancelar', 'verificar', 'manual']],
    ['Timeout', true, ['cancelar', 'verificar', 'manual']],
    ['Vencido', false, ['otro', 'volver']],
    ['Rechazado', false, ['otro', 'volver']],
    ['Aprobado', false, []],
    ['Cancelado', false, []],
  ])('%s sin conexión=%s', (estado, sinConexion, botones) => {
    expect(botonesDe({ ...COBRO, estado, sinConexion })).toEqual(botones)
  })
})

describe('eventos WS (RN-03)', () => {
  it('aprobado se informa una sola vez', () => {
    const m = ws('cobro_qr', { ...JSON_COBRO, estado: 'Aprobado' })
    const a = alMensajeQR(conCobro(), m)
    expect(a.aprobado).toBe(true)
    expect(a.estado.cobro?.estado).toBe('Aprobado')
    expect(alMensajeQR(a.estado, m).aprobado).toBe(false)
  })

  it.each([
    ['intento anterior', { numero: 1, estado: 'Aprobado' }, conCobro({ numero: 2 })],
    ['otra venta', { venta_id: 8, estado: 'Aprobado' }, conCobro()],
    ['pendiente tras un final', { estado: 'EsperandoPago' }, conCobro({ estado: 'Vencido' })],
    ['sin cobro en pantalla', { estado: 'Aprobado' }, estadoInicialQR()],
  ])('ignora: %s', (_, datos, antes) => {
    const r = alMensajeQR(antes, ws('cobro_qr', { ...JSON_COBRO, ...datos }))
    expect(r.aprobado).toBe(false)
    expect(r.estado.cobro).toEqual(antes.cobro)
  })

  it('ignora otros mensajes', () => {
    const e = conCobro()
    expect(alMensajeQR(e, ws('impresora', {}))).toEqual({ estado: e, aprobado: false })
  })

  // D6: puede ser un ticket pausado, distinto del que está en pantalla.
  it('aviso "ya pagó": se agrega una vez y se quita al resolver', () => {
    let e = alMensajeQR(estadoInicialQR(), ws('cobro_qr_pagado', JSON_PAGADO)).estado
    e = alMensajeQR(e, ws('cobro_qr_pagado', JSON_PAGADO)).estado
    expect(e.pagados.map((p) => p.mensaje)).toEqual([JSON_PAGADO.mensaje])
    for (const estado of ['Aprobado', 'Cancelado']) {
      expect(alMensajeQR(e, ws('cobro_qr', { ...JSON_COBRO, estado })).estado.pagados).toEqual([])
    }
    expect(alMensajeQR(e, ws('cobro_qr', { ...JSON_COBRO, estado: 'Timeout' })).estado.pagados).toHaveLength(1)
  })

  // D1, H1: queda a la vista hasta el «Entendido»; uno por intento.
  it('pago sin venta: reemplaza al aviso "ya pagó" y se quita con Entendido', () => {
    let e = alMensajeQR(estadoInicialQR(), ws('cobro_qr_pagado', JSON_PAGADO)).estado
    e = alMensajeQR(e, ws('cobro_qr_sin_venta', JSON_SIN_VENTA)).estado
    e = alMensajeQR(e, ws('cobro_qr_sin_venta', { ...JSON_SIN_VENTA, intento_id: 6, mensaje: 'revisá en Mercado Pago' })).estado
    expect(e.pagados).toEqual([])
    expect(e.sinVenta.map((p) => p.intentoId)).toEqual([5, 6])
    expect(alEntendido(e, []).sinVenta).toEqual([])
  })
})

describe('lectura del estado (recarga o reconexión)', () => {
  it('reabre la espera', () => {
    expect(alLeer(estadoInicialQR(), lectura({ cobro: COBRO })).cobro).toEqual(COBRO)
  })
  it('un cobro que ya no está abierto se cierra', () => {
    expect(alLeer(conCobro(), lectura()).cobro).toBeNull()
  })
  it('la vista de vencido se conserva', () => {
    expect(alLeer(conCobro({ estado: 'Vencido' }), lectura()).cobro?.estado).toBe('Vencido')
  })
  // H1: lo guardado en el backend es lo que vale.
  it('trae los pagos sin venta pendientes', () => {
    expect(alLeer(estadoInicialQR(), lectura({ pagosSinVenta: [SIN_VENTA] })).sinVenta).toEqual([SIN_VENTA])
  })
  // H7: el cobro falló con la pantalla desconectada.
  it.each([
    ['mismo intento', { estado: 'Cancelado', mensaje: 'El cobro se canceló.' }, 'Cancelado'],
    ['otro intento', { estado: 'Cancelado', numero: 2 }, undefined],
    ['otra venta', { estado: 'Cancelado', ventaId: 8 }, undefined],
  ])('último fallido: %s', (_, datos, estado) => {
    const r = alLeer(conCobro(), lectura({ ultimoFallido: { ...COBRO, ...datos } }))
    expect(r.cobro?.estado).toBe(estado)
  })
  it('sin cobro en pantalla, el último fallido no reabre nada', () => {
    expect(alLeer(estadoInicialQR(), lectura({ ultimoFallido: { ...COBRO, estado: 'Cancelado' } })).cobro).toBeNull()
  })
})

// H6: cada aviso suena una sola vez.
describe('avisos nuevos', () => {
  it('suena al llegar y no al releer', () => {
    const vistos = new Set<string>()
    expect(avisosNuevos(estadoInicialQR(), vistos)).toBe(false)
    const e = alLeer(estadoInicialQR(), lectura({ pagosSinVenta: [SIN_VENTA] }))
    expect(avisosNuevos(e, vistos)).toBe(true)
    expect(avisosNuevos(e, vistos)).toBe(false)
    expect(avisosNuevos(alMensajeQR(e, ws('cobro_qr_pagado', { ...JSON_PAGADO, venta_id: 8 })).estado, vistos)).toBe(true)
  })
})

// H2: un pago que no sirve no se muestra como falta de conexión.
describe('mensaje de la espera', () => {
  it.each([
    [{}, ''],
    [{ sinConexion: true }, 'Mercado Pago no responde.'],
    [{ sinConexion: true, revisarPago: true, mensaje: 'El pago no coincide' }, 'El pago no coincide'],
    [{ sinConexion: true, revisarPago: true }, ''],
  ])('%o', (datos, texto) => {
    expect(mensajeEspera({ ...COBRO, ...datos })).toBe(texto)
  })
})

// M4
it('texto de venta cobrada, con y sin número', () => {
  expect(textoVentaCobrada(12)).toBe('Venta #12 cobrada')
  expect(textoVentaCobrada(null)).toBe('Venta cobrada')
})
