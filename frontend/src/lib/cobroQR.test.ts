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
//   avisosNuevos(e, vistos), mensajeEspera(cobro, ahoraMs?), textoVentaCobrada(numeroTicket)
// T-PC2-04 tanda 4 (429, RF-77): CobroQR suma limitado: boolean y reintentoEn: string | null
//   (JSON limitado, reintento_en; ausentes = false / null). mensajeEspera(c, ahoraMs) con
//   limitado y sin sinConexion devuelve «Volvemos a revisar en N segundos.»
//   (N = segundosRestantes(reintentoEn, ahoraMs), nunca negativo). Con sinConexion manda c.mensaje.
//   Manual solo con sinConexion. El store ignora cobro_visor (es del visor de PC-5).
import { describe, expect, it, vi } from 'vitest'
import { crearApi } from './api'
import {
  diaHoraCandidata,
  alEntendido,
  alLeer,
  avisosNuevos,
  mensajeEspera,
  textoCuotasPoint,
  textoVentaCobrada,
  alMensajeQR,
  alRespuesta,
  botonesDe,
  crearClienteCobroQR,
  estadoInicialQR,
  formatoCuenta,
  segundosRestantes,
  usaQRIntegrado,
  usaTransferenciaIntegrada,
  usaPointIntegrado,
  tarjetaDeCandidata,
  moverCandidata,
  teclaEspera,
  candidataElegida,
  reaperturaParcial,
  ventaCerrada,
  primerTramoIntegrado,
  puedeSumarMedio,
  type CobroQR,
  type EstadoQR,
  type PedidoPoint,
} from './cobroQR'
import type { CuentaCobro } from './cuentasApi'
import { AVISO_COBRO, destinoLectura } from '../teclado/modos'

const JSON_COBRO = {
  venta_id: 7, numero: 1, estado: 'EsperandoPago', cuenta_cobro_id: 3,
  monto_centavos: 1_300_000, vence_en: '2026-12-08T15:10:00Z', sin_conexion: false, mensaje: '', imprimir: false, revisar_pago: false,
  limitado: false, reintento_en: null,
  medio: 'QR', candidatas: [], ventana_hasta: null,
}
const COBRO: CobroQR = {
  ventaId: 7, numero: 1, estado: 'EsperandoPago', cuentaCobroId: 3,
  montoCentavos: 1_300_000, venceEn: '2026-12-08T15:10:00Z', sinConexion: false, mensaje: '', imprimir: false, revisarPago: false,
  limitado: false, reintentoEn: null,
  medio: 'QR', candidatas: [], ventanaHasta: null,
  cuotas: 0, recargoPb: 0, recargoCentavos: 0, requiereAccion: false, cancelacionPendiente: false,
  parcial: false, restanteCentavos: 0,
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
const JSON_CUOTAS = {
  intento_id: 8, venta_id: 12, numero_ticket: 1286, cuotas_elegidas: 3, cuotas_pagadas: 1, recargo_centavos: 367_590,
  mensaje: 'Ticket 1.286: se eligieron 3 cuotas y se pagó en 1.', detalle: 'Se cobró un recargo de $3.675,90.',
}
const CUOTAS = { intentoId: 8, ventaId: 12, mensaje: JSON_CUOTAS.mensaje, detalle: JSON_CUOTAS.detalle }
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

  // RF-08: Cancelado porque no se supo si se pagó, distinto de cancelado.
  it('sin_confirmar llega a la pantalla solo cuando viene', async () => {
    const cancelado = { ...JSON_COBRO, estado: 'Cancelado' }
    const { cliente } = armar({ cobro: { ...cancelado, sin_confirmar: true } }, { cobro: cancelado })
    expect(await cliente.verificar()).toEqual({ ...COBRO, estado: 'Cancelado', sinConfirmar: true })
    expect(await cliente.verificar()).toEqual({ ...COBRO, estado: 'Cancelado' })
  })

  it('entendido manda el intento y devuelve lo que queda', async () => {
    const { cliente, llamadas } = armar({ pagos_sin_venta: [JSON_SIN_VENTA] })
    expect(await cliente.entendido(9)).toEqual([SIN_VENTA])
    expect(llamadas()).toEqual([['POST', '/api/caja/ticket/cobro-qr/entendido', { intento_id: 9 }]])
  })

  // CP-85: el aviso de cuotas distintas queda guardado en el servidor; la misma ruta lo cierra.
  it('ver trae los avisos de cuotas distintas', async () => {
    const { cliente } = armar({ cobro: null, avisos_cuotas: [JSON_CUOTAS] })
    expect((await cliente.ver()).avisosCuotas).toEqual([CUOTAS])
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

// T-NUE-131 RF-53 CP-85: cuotas pagadas distintas de las elegidas en el Point.
describe('aviso de cuotas distintas', () => {
  it('llega por /ws una sola vez aunque se repita, sin tocar el cobro en curso', () => {
    const antes = conCobro()
    const uno = alMensajeQR(antes, ws('cobro_point_cuotas', JSON_CUOTAS))
    expect(uno.aprobado).toBe(false)
    expect(uno.estado.cobro).toEqual(antes.cobro)
    expect(alMensajeQR(uno.estado, ws('cobro_point_cuotas', JSON_CUOTAS)).estado.avisosCuotas).toEqual([CUOTAS])
  })
  it('sobrevive a recargar y vale lo guardado en el servidor', () => {
    const e = alLeer(estadoInicialQR(), lectura({ avisosCuotas: [CUOTAS] }))
    expect(e.avisosCuotas).toEqual([CUOTAS])
    expect(alLeer(e, lectura({ avisosCuotas: [] })).avisosCuotas).toEqual([])
  })
  it('cerrarlo saca solo ese', () => {
    const e = alLeer(estadoInicialQR(), lectura({ avisosCuotas: [CUOTAS, { ...CUOTAS, intentoId: 9 }], pagosSinVenta: [SIN_VENTA] }))
    const r = alEntendido(e, [SIN_VENTA], 8)
    expect(r.avisosCuotas.map((a) => a.intentoId)).toEqual([9])
    expect(r.sinVenta).toEqual([SIN_VENTA])
  })
  it('la espera dice cuántas cuotas tienen que ser', () => {
    expect(textoCuotasPoint(1)).toBe('Tiene que ser en 1 cuota')
    expect(textoCuotasPoint(3)).toBe('Tiene que ser en 3 cuotas')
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
  expect(textoVentaCobrada(12)).toBe('Venta 12 cobrada')
  expect(textoVentaCobrada(1284)).toBe('Venta 1.284 cobrada')
  expect(textoVentaCobrada(null)).toBe('Venta cobrada')
})

describe('espera por límite de Mercado Pago (429, RF-77)', () => {
  const t0 = Date.parse('2026-12-08T15:00:00Z')
  const limitado = (c: Partial<CobroQR> = {}): CobroQR => ({ ...COBRO, limitado: true, reintentoEn: '2026-12-08T15:00:04Z', ...c })

  it('lee limitado y reintento_en del cobro y del mensaje WS', async () => {
    const { cliente } = armar({ cobro: { ...JSON_COBRO, limitado: true, reintento_en: '2026-12-08T15:00:04Z' } }, { cobro: JSON_COBRO })
    expect(await cliente.verificar()).toMatchObject({ limitado: true, reintentoEn: '2026-12-08T15:00:04Z' })
    expect(await cliente.verificar()).toMatchObject({ limitado: false, reintentoEn: null })
    const r = alMensajeQR(conCobro(), ws('cobro_qr', { ...JSON_COBRO, limitado: true, reintento_en: '2026-12-08T15:00:04Z' }))
    expect(r.estado.cobro).toMatchObject({ limitado: true, reintentoEn: '2026-12-08T15:00:04Z' })
  })

  it('un mensaje sin esos campos los deja en false y null', () => {
    const r = alMensajeQR(conCobro(limitado()), ws('cobro_qr', JSON_COBRO))
    expect(r.estado.cobro).toMatchObject({ limitado: false, reintentoEn: null })
  })

  // reintento_en está a 4 s de t0; los segundos que faltan se redondean hacia arriba.
  it.each([
    [0, 4],
    [1_500, 3],
    [3_999, 1],
    [4_000, 0],
  ])('con %i ms transcurridos faltan %i s', (ms, faltan) => {
    expect(mensajeEspera(limitado(), t0 + ms)).toBe(`Volvemos a revisar en ${faltan} ${faltan === 1 ? 'segundo' : 'segundos'}.`)
  })

  it('cuenta regresiva: con reintento_en pasado es 0, sin números negativos', () => {
    expect(mensajeEspera(limitado(), t0 + 4_000)).toBe('Volvemos a revisar en 0 segundos.')
    expect(mensajeEspera(limitado(), t0 + 60_000)).toBe('Volvemos a revisar en 0 segundos.')
    expect(segundosRestantes('2026-12-08T15:00:04Z', t0 + 9_000)).toBe(0)
  })

  it('limitado sin reintento_en: texto fijo, sin número', () => {
    expect(mensajeEspera(limitado({ reintentoEn: null }), t0)).toBe('Volvemos a revisar enseguida.')
  })

  it('el aviso de espera no es un corte de red: sin Manual ni «Verificar» (se consulta solo)', () => {
    const c = limitado()
    expect(c.sinConexion).toBe(false)
    expect(botonesDe(c)).toEqual(['cancelar'])
    expect(mensajeEspera(c, t0)).not.toBe('Mercado Pago no responde.')
  })

  it('a los 60 s: sinConexion habilita Manual y manda el mensaje del backend', () => {
    const mensaje = 'Mercado Pago sigue pidiendo esperar. Si el cliente ya pagó con el QR, cobrá QR a mano en esta cuenta; si no, que no escanee el QR de la caja.'
    const c = limitado({ sinConexion: true, mensaje })
    expect(botonesDe(c)).toEqual(['cancelar', 'verificar', 'manual'])
    expect(mensajeEspera(c, t0)).toBe(mensaje)
  })

  it('fuera de la espera no hay aviso de límite', () => {
    expect(mensajeEspera(COBRO, t0)).toBe('')
    expect(mensajeEspera({ ...COBRO, sinConexion: true }, t0)).toBe('Mercado Pago no responde.')
  })

  it('cobro_visor no cambia el estado (es para el visor de PC-5)', () => {
    const e = conCobro(limitado())
    const visor = ws('cobro_visor', { venta_id: 7, monto_centavos: 1_300_000, estado: 'Aprobado', vence_en: COBRO.venceEn })
    const r = alMensajeQR(e, visor)
    expect(r.aprobado).toBe(false)
    expect(r.estado).toEqual(e)
  })
})

// ---------------------------------------------------------------------------
// T-PC2-05 tanda 3: transferencia automática, lógica sin DOM.
// RF-08 RF-77 CP-06 CP-21 RN-03 RN-15 ADR 0002 @PC-2. Contrato nuevo (lib/cobroQR.ts):
//   CobroQR suma medio: 'QR' | 'TRANSFERENCIA', candidatas: CandidataTransferencia[],
//     ventanaHasta: string | null (JSON medio, candidatas, ventana_hasta; ausentes = 'QR', [], null).
//   CandidataTransferencia { id, montoCentavos, creado, e2eFin } (JSON id, monto_centavos, creado, e2e_fin).
//   usaTransferenciaIntegrada(flag, cuenta): flag + tipo MP + tieneToken + admiteTransferencia (sin exigir caja).
//   botonesDe(c) con medio TRANSFERENCIA pendiente: ['cancelar','verificar','manual'] siempre
//     (Pasar a Manual no depende de sinConexion; «verificar» se rotula «Revisar ahora»).
//   cliente.iniciarTransferencia({cuentaCobroId, montoCentavos, imprimir}) POST .../cobro-transferencia;
//   cliente.confirmarTransferencia(pagoId) POST .../cobro-transferencia/confirmar {pago_id}; ambos → CobroQR.
//   tarjetaDeCandidata(c) → { id, monto, hora, coelsa, operacion }: SOLO esas claves (sin payer).
//   moverCandidata(indice, tecla, total): ↑/↓ acotado a [0, total-1] (acelerador de teclado de la espera).
const CUENTA_MP = {
  id: 3, tipo: 'MP', tieneToken: true, admiteTransferencia: true, admiteQr: false, mpExternalPosId: null,
} as unknown as CuentaCobro
const JSON_CANDIDATA = { id: 1001, monto_centavos: 1_300_000, creado: '2026-12-08T15:02:07Z', e2e_fin: '48213A' }
const CANDIDATA = { id: 1001, montoCentavos: 1_300_000, creado: '2026-12-08T15:02:07Z', e2eFin: '48213A' }
const JSON_TRANSF = {
  ...JSON_COBRO, medio: 'TRANSFERENCIA', vence_en: '2026-12-08T15:05:00Z', ventana_hasta: '2026-12-08T15:05:00Z',
  candidatas: [JSON_CANDIDATA],
}

describe('transferencia automática: estado', () => {
  it('parsea medio, candidatas y ventana_hasta (WS y GET)', () => {
    const { estado } = alMensajeQR(conCobro(), ws('cobro_qr', JSON_TRANSF))
    expect(estado.cobro).toMatchObject({ medio: 'TRANSFERENCIA', candidatas: [CANDIDATA], ventanaHasta: '2026-12-08T15:05:00Z' })
  })
  it('sin los campos nuevos vale QR, sin candidatas y sin ventana', () => {
    const { medio, candidatas, ventana_hasta, ...viejo } = JSON_COBRO
    void medio; void candidatas; void ventana_hasta
    const { estado } = alMensajeQR(conCobro(), ws('cobro_qr', viejo))
    expect(estado.cobro).toMatchObject({ medio: 'QR', candidatas: [], ventanaHasta: null })
  })
  it('las candidatas nunca traen datos del pagador (RN-03)', () => {
    const { estado } = alMensajeQR(conCobro(), ws('cobro_qr', { ...JSON_TRANSF, candidatas: [{ ...JSON_CANDIDATA, payer: { nombre: 'X' } }] }))
    expect(JSON.stringify(estado.cobro?.candidatas)).not.toContain('payer')
  })
  it('una confirmación (Aprobado) por WS avisa al cajero', () => {
    const e = alMensajeQR(conCobro(), ws('cobro_qr', JSON_TRANSF)).estado
    expect(alMensajeQR(e, ws('cobro_qr', { ...JSON_TRANSF, estado: 'Aprobado' })).aprobado).toBe(true)
  })
})

describe('usaTransferenciaIntegrada (decisión 6, RF-77)', () => {
  it.each([
    ['flag y cuenta MP con token que admite transferencia (sin caja)', true, {}, true],
    ['sin flag', false, {}, false],
    ['cuenta manual', true, { tipo: 'MANUAL' }, false],
    ['sin token', true, { tieneToken: false }, false],
    ['no admite transferencia', true, { admiteTransferencia: false }, false],
  ])('%s', (_n, flag, cambio, quiero) => {
    expect(usaTransferenciaIntegrada(flag, { ...CUENTA_MP, ...cambio } as CuentaCobro)).toBe(quiero)
  })
})

describe('botonesDe según el medio', () => {
  const t = (c: Partial<CobroQR> = {}): CobroQR => ({ ...COBRO, medio: 'TRANSFERENCIA', candidatas: [CANDIDATA], ...c })
  it('transferencia pendiente: Pasar a Manual siempre, aun con conexión (RN-03)', () => {
    expect(botonesDe(t())).toEqual(['cancelar', 'verificar', 'manual'])
    expect(botonesDe(t({ sinConexion: true }))).toEqual(['cancelar', 'verificar', 'manual'])
  })
  it('transferencia pasada la ventana sigue abierta con los mismos botones', () => {
    expect(botonesDe(t({ estado: 'EsperandoPago', ventanaHasta: '2026-12-08T15:05:00Z' }))).toContain('manual')
  })
  it('QR no cambia: Manual solo sin conexión', () => {
    expect(botonesDe({ ...COBRO })).toEqual(['cancelar', 'verificar'])
    expect(botonesDe({ ...COBRO, sinConexion: true })).toEqual(['cancelar', 'verificar', 'manual'])
  })
})

describe('cliente de transferencia', () => {
  it('iniciarTransferencia y confirmarTransferencia llaman a las rutas nuevas (CP-06)', async () => {
    const { cliente, llamadas } = armar({ cobro: JSON_TRANSF }, { cobro: { ...JSON_TRANSF, estado: 'Aprobado' } })
    const c = await cliente.iniciarTransferencia({ cuentaCobroId: 3, montoCentavos: 1_300_000, imprimir: null })
    expect(c).toMatchObject({ medio: 'TRANSFERENCIA', candidatas: [CANDIDATA] })
    const ok = await cliente.confirmarTransferencia(1001)
    expect(ok.estado).toBe('Aprobado')
    expect(llamadas()).toEqual([
      ['POST', '/api/caja/ticket/cobro-transferencia', { cuenta_cobro_id: 3, monto_centavos: 1_300_000 }],
      ['POST', '/api/caja/ticket/cobro-transferencia/confirmar', { pago_id: 1001 }],
    ])
  })
})

describe('tarjetaDeCandidata (ADR 0002, RN-03)', () => {
  it('monto, hora al segundo en Buenos Aires, 6 del COELSA y n.º de operación', () => {
    expect(tarjetaDeCandidata(CANDIDATA)).toEqual({
      id: 1001, monto: '$13.000', hora: '12:02:07', coelsa: '48213A', operacion: '1001',
    })
  })
  it('no expone al pagador', () => {
    expect(Object.keys(tarjetaDeCandidata(CANDIDATA)).sort()).toEqual(['coelsa', 'hora', 'id', 'monto', 'operacion'])
  })
  it('con centavos: $4.950,50', () => {
    expect(tarjetaDeCandidata({ ...CANDIDATA, montoCentavos: 495_050 }).monto).toBe('$4.950,50')
  })
  it('la hora cruza de día en Buenos Aires (UTC-3)', () => {
    expect(tarjetaDeCandidata({ ...CANDIDATA, creado: '2026-12-09T02:59:59Z' }).hora).toBe('23:59:59')
  })
})

describe('moverCandidata: ↑/↓ de la espera', () => {
  it.each([
    [0, 'ArrowDown', 2, 1], [1, 'ArrowDown', 2, 1], [1, 'ArrowUp', 2, 0], [0, 'ArrowUp', 2, 0],
  ])('desde %i con %s y %i tarjetas queda en %i', (i, k, n, quiero) => {
    expect(moverCandidata(i, k as 'ArrowUp' | 'ArrowDown', n)).toBe(quiero)
  })
})

describe('candidataElegida: preselección (RN-03, CP-06)', () => {
  it('con una sola candidata queda preseleccionada', () => expect(candidataElegida([7], null)).toBe(7))
  it('con 2 o más no hay elegida hasta que el cajero elige', () => {
    expect(candidataElegida([7, 8], null)).toBeNull()
    expect(candidataElegida([7, 8], 8)).toBe(8)
  })
  it('sin candidatas, nada; una elegida que ya no está se descarta', () => {
    expect(candidataElegida([], null)).toBeNull()
    expect(candidataElegida([7, 8], 9)).toBeNull()
  })
})

describe('teclaEspera: ↑/↓/Enter de la espera (RN-15, CP-06)', () => {
  const t = (key: string, extra = {}) => ({ key, repeat: false, alt: false, ctrl: false, meta: false, rafaga: false, enviando: false, ...extra })
  it('con 2 tarjetas sin elegida, ↓ elige la primera y ↑ la última', () => {
    expect(teclaEspera(t('ArrowDown'), [7, 8], null)).toEqual({ tipo: 'elegir', id: 7 })
    expect(teclaEspera(t('ArrowUp'), [7, 8], null)).toEqual({ tipo: 'elegir', id: 8 })
  })
  it('↓ avanza y se acota', () => {
    expect(teclaEspera(t('ArrowDown'), [7, 8], 7)).toEqual({ tipo: 'elegir', id: 8 })
    expect(teclaEspera(t('ArrowDown'), [7, 8], 8)).toEqual({ tipo: 'elegir', id: 8 })
  })
  it('Enter sin elegida (2+) no hace nada', () => expect(teclaEspera(t('Enter'), [7, 8], null)).toEqual({ tipo: 'nada' }))
  it('Enter con una sola candidata (preseleccionada) confirma', () => {
    expect(teclaEspera(t('Enter'), [7], null)).toEqual({ tipo: 'confirmar', id: 7 })
  })
  it('Enter con elegida confirma esa', () => expect(teclaEspera(t('Enter'), [7, 8], 8)).toEqual({ tipo: 'confirmar', id: 8 }))
  it('sin tarjetas no hace nada', () => {
    expect(teclaEspera(t('ArrowDown'), [], null)).toEqual({ tipo: 'nada' })
    expect(teclaEspera(t('Enter'), [], null)).toEqual({ tipo: 'nada' })
  })
  it.each([['rafaga'], ['repeat'], ['alt'], ['ctrl'], ['meta'], ['enviando']])('se ignora con %s', (k) => {
    expect(teclaEspera(t('Enter', { [k]: true }), [7], null)).toEqual({ tipo: 'nada' })
  })
  it('otras teclas no hacen nada', () => expect(teclaEspera(t('x'), [7, 8], 7)).toEqual({ tipo: 'nada' }))
})

describe('el lector en la espera de transferencia (RN-15)', () => {
  it('se ignora con sonido de error: la espera es del modal de cobro', () => {
    expect(destinoLectura({ modal: 'cobro', busqueda: false, turno: 'abierto' })).toEqual({ tipo: 'ignorar', aviso: AVISO_COBRO })
  })
})

// ---------------------------------------------------------------------------
// T-PC2-06 tanda 3: Mercado Pago Point, lógica sin DOM.
// RF-53 RF-07 RN-08 RN-14 CP-22 @PC-2. Contrato nuevo (lib/cobroQR.ts):
//   MedioCobro suma 'POINT'.
//   CobroQR suma cuotas: number, recargoPb: number, recargoCentavos: number,
//     requiereAccion: boolean, cancelacionPendiente: boolean (JSON cuotas, recargo_pb,
//     recargo_centavos, requiere_accion, cancelacion_pendiente; ausentes = 0 / false).
//   PedidoPoint { cuentaCobroId, montoCentavos, cuotas, recargoPb, imprimir }.
//   cliente.iniciarCobroPoint(p) POST /api/caja/ticket/cobro-point con
//     { cuenta_cobro_id, monto_centavos, cuotas, recargo_pb, imprimir? } (imprimir null no se manda).
//   cliente.pointIntegrado(): Promise<boolean> GET /api/caja/features ->
//     mp_integracion_enabled === true && terminales incluye 'mp_point'.
//   usaPointIntegrado(flagMP, flagPoint, cuenta): ambos flags + MP + tieneToken + admiteTarjeta + terminalId.
//   botonesDe(c) con medio 'POINT' pendiente: incluye 'manual' si sinConexion || requiereAccion.
const JSON_POINT = {
  ...JSON_COBRO,
  medio: 'POINT',
  monto_centavos: 1_150_000,
  cuotas: 3,
  recargo_pb: 1500,
  recargo_centavos: 150_000,
  requiere_accion: false,
  cancelacion_pendiente: false,
}

const CUENTA_POINT = {
  id: 3,
  tipo: 'MP',
  tieneToken: true,
  admiteTarjeta: true,
  terminalId: 'TERM-1',
} as unknown as CuentaCobro

describe('cliente de MP Point (RF-53, RN-08)', () => {
  it('iniciarCobroPoint manda cuenta, monto, cuotas, recargo_pb e imprimir opcional, y mapea la respuesta POINT', async () => {
    const resp = {
      cobro: {
        ...JSON_POINT,
        requiere_accion: true,
        cancelacion_pendiente: true,
      },
    }
    const { cliente, llamadas } = armar(resp, { cobro: JSON_POINT })
    const p1: PedidoPoint = {
      cuentaCobroId: 3,
      montoCentavos: 1_000_000,
      cuotas: 3,
      recargoPb: 1500,
      imprimir: true,
    }
    const c1 = await cliente.iniciarCobroPoint(p1)
    expect(c1).toMatchObject({
      ventaId: 7,
      numero: 1,
      estado: 'EsperandoPago',
      cuentaCobroId: 3,
      montoCentavos: 1_150_000,
      medio: 'POINT',
      cuotas: 3,
      recargoPb: 1500,
      recargoCentavos: 150_000,
      requiereAccion: true,
      cancelacionPendiente: true,
    })

    await cliente.iniciarCobroPoint({ ...p1, cuotas: 1, recargoPb: 0, imprimir: null })
    expect(llamadas()).toEqual([
      [
        'POST',
        '/api/caja/ticket/cobro-point',
        { cuenta_cobro_id: 3, monto_centavos: 1_000_000, cuotas: 3, recargo_pb: 1500, imprimir: true },
      ],
      [
        'POST',
        '/api/caja/ticket/cobro-point',
        { cuenta_cobro_id: 3, monto_centavos: 1_000_000, cuotas: 1, recargo_pb: 0 },
      ],
    ])
  })

  it('pointIntegrado exige mp_integracion_enabled y "mp_point" en terminales (RF-53, RF-07)', async () => {
    const { cliente, llamadas } = armar(
      { mp_integracion_enabled: true, terminales: ['manual', 'mp_point'] },
      { mp_integracion_enabled: true, terminales: ['manual'] },
      { mp_integracion_enabled: false, terminales: ['manual', 'mp_point'] },
    )
    expect(await cliente.pointIntegrado()).toBe(true)
    expect(await cliente.pointIntegrado()).toBe(false)
    expect(await cliente.pointIntegrado()).toBe(false)
    expect(llamadas()[0]).toEqual(['GET', '/api/caja/features', undefined])
  })
})

describe('usaPointIntegrado (RF-53, RF-07)', () => {
  it.each([
    ['todo habilitado con terminal', true, true, {}, true],
    ['sin mp_integracion_enabled', false, true, {}, false],
    ['sin mp_point en terminales', true, false, {}, false],
    ['cuenta manual', true, true, { tipo: 'MANUAL' }, false],
    ['sin token MP', true, true, { tieneToken: false }, false],
    ['no admite tarjeta', true, true, { admiteTarjeta: false }, false],
    ['sin terminal_id', true, true, { terminalId: null }, false],
    ['terminal_id vacía', true, true, { terminalId: '' }, false],
  ])('%s', (_n, flagMP, flagPoint, cambio, quiero) => {
    expect(usaPointIntegrado(flagMP, flagPoint, { ...CUENTA_POINT, ...cambio } as CuentaCobro)).toBe(quiero)
  })
})

describe('estado y botones de Point (RN-14, CP-22)', () => {
  // T-NUE-131 CU-05
  it('rechazado: lee cuotas_rechazadas', () => {
    const r = alMensajeQR(conCobro(), ws('cobro_qr', { ...JSON_POINT, estado: 'Rechazado', cuotas_rechazadas: true }))
    expect(r.estado.cobro?.cuotasRechazadas).toBe(true)
  })
  it('mapea campos POINT en WS cobro_qr y deja defaults en 0/false si faltan', () => {
    const r1 = alMensajeQR(conCobro(), ws('cobro_qr', { ...JSON_POINT, requiere_accion: true, cancelacion_pendiente: true }))
    expect(r1.estado.cobro).toMatchObject({
      medio: 'POINT',
      cuotas: 3,
      recargoPb: 1500,
      recargoCentavos: 150_000,
      requiereAccion: true,
      cancelacionPendiente: true,
    })
    const r2 = alMensajeQR(conCobro(), ws('cobro_qr', JSON_COBRO))
    expect(r2.estado.cobro).toMatchObject({
      medio: 'QR',
      cuotas: 0,
      recargoPb: 0,
      recargoCentavos: 0,
      requiereAccion: false,
      cancelacionPendiente: false,
    })
  })

  it('botonesDe con Point habilita Pasar a Manual ante sinConexion o requiereAccion (RN-14, CP-22)', () => {
    const base = {
      ...COBRO,
      medio: 'POINT',
      cuotas: 3,
      recargoPb: 1500,
      recargoCentavos: 150_000,
      requiereAccion: false,
      cancelacionPendiente: false,
    } as CobroQR
    expect(botonesDe(base)).toEqual(['cancelar', 'verificar'])
    expect(botonesDe({ ...base, estado: 'Timeout', sinConexion: true })).toEqual(['cancelar', 'verificar', 'manual'])
    expect(botonesDe({ ...base, requiereAccion: true })).toEqual(['cancelar', 'verificar', 'manual'])
    expect(botonesDe({ ...base, estado: 'Rechazado' })).toEqual(['otro', 'volver'])
  })
})

// T-PC2-07 tanda 3: tramos, reapertura con `parcial` y «Confirmar a mano».
// RF-06 RF-08 RF-53 RF-77 RN-04 RN-15 CP-36 @PC-2.
// Contrato nuevo (frontend/src/lib/cobroQR.ts):
//   CobroQR suma parcial: boolean y restanteCentavos: number (WS cobro_qr `parcial`, `restante_centavos`;
//     ausentes = false / 0).
//   reaperturaParcial(c): { reabrir: boolean; restanteCentavos: number }: reabrir solo con Aprobado + parcial + resto > 0.
//   ventaCerrada(c): boolean: Aprobado y no parcial (la única que dice «Venta cobrada»).
//   primerTramoIntegrado(tramos, esIntegrado): índice del primer tramo que va por MP, o -1 (los demás se cierran después).
//   mostrarConfirmarAMano(tramos, esIntegrado): hay al menos un tramo integrado.
//   puedeSumarMedio(medio, tramos, parciales): cabe otro tramo (máx. 5 con parciales) y el medio se puede repetir:
//     EFECTIVO y FIADO una vez; QR, TRANSFERENCIA y TARJETA siguen disponibles (otra cuenta).
describe('cobro mixto digital: WS parcial y reapertura (RF-06, RF-08, RN-04)', () => {
  const PARCIAL = { ...JSON_COBRO, estado: 'Aprobado', monto_centavos: 600_000, parcial: true, restante_centavos: 700_000 }

  it('cobro_qr con parcial mapea parcial y restante; sin los campos quedan false y 0', () => {
    const r = alMensajeQR(conCobro(), ws('cobro_qr', PARCIAL))
    expect(r.estado.cobro).toMatchObject({ estado: 'Aprobado', parcial: true, restanteCentavos: 700_000 })
    expect(r.aprobado).toBe(true)
    const sin = alMensajeQR(conCobro(), ws('cobro_qr', { ...JSON_COBRO, estado: 'Aprobado' }))
    expect(sin.estado.cobro).toMatchObject({ parcial: false, restanteCentavos: 0 })
  })

  it('reaperturaParcial: reabre solo con un tramo aprobado que deja resto', () => {
    const parcial = { ...COBRO, estado: 'Aprobado', parcial: true, restanteCentavos: 700_000 }
    expect(reaperturaParcial(parcial)).toEqual({ reabrir: true, restanteCentavos: 700_000 })
    expect(reaperturaParcial({ ...parcial, parcial: false, restanteCentavos: 0 }).reabrir).toBe(false)
    expect(reaperturaParcial({ ...parcial, estado: 'EsperandoPago' }).reabrir).toBe(false)
    expect(reaperturaParcial({ ...parcial, estado: 'Cancelado' }).reabrir).toBe(false)
    expect(reaperturaParcial({ ...parcial, restanteCentavos: 0 }).reabrir).toBe(false)
  })

  it('ventaCerrada: un aprobado parcial no cierra la venta; el último sí', () => {
    expect(ventaCerrada({ ...COBRO, estado: 'Aprobado', parcial: true, restanteCentavos: 700_000 })).toBe(false)
    expect(ventaCerrada({ ...COBRO, estado: 'Aprobado' })).toBe(true)
    expect(ventaCerrada({ ...COBRO, estado: 'EsperandoPago' })).toBe(false)
  })

  it('un parcial aprobado no deja botones en la espera (se reabre el cobro, no la espera)', () => {
    expect(botonesDe({ ...COBRO, estado: 'Aprobado', parcial: true, restanteCentavos: 700_000 })).toEqual([])
  })
})

describe('tramos del mixto digital (RF-06, RF-53, RN-04)', () => {
  const qrA = { medio: 'QR', cuentaCobroId: 3 } as const
  const qrB = { medio: 'QR', cuentaCobroId: 4 } as const
  const efectivo = { medio: 'EFECTIVO' } as const
  const point = { medio: 'TARJETA', cuentaCobroId: 5 } as const
  const integrada = (t: { medio: string; cuentaCobroId?: number | null }) => t.cuentaCobroId === 3 || t.cuentaCobroId === 5

  it('primerTramoIntegrado: el primero que va por MP en el orden del cobro, o -1', () => {
    expect(primerTramoIntegrado([efectivo, qrA], integrada)).toBe(1)
    expect(primerTramoIntegrado([qrB, qrA], integrada)).toBe(1) // QR B es manual: no espera nada
    expect(primerTramoIntegrado([qrA, point], integrada)).toBe(0)
    expect(primerTramoIntegrado([efectivo, qrB], integrada)).toBe(-1)
    expect(primerTramoIntegrado([], integrada)).toBe(-1)
  })

  it('puedeSumarMedio: efectivo y fiado una vez; los digitales se repiten por cuenta; máximo 5 con parciales', () => {
    expect(puedeSumarMedio('QR', [qrA], [])).toBe(true)
    expect(puedeSumarMedio('TARJETA', [qrA, point], [])).toBe(true)
    expect(puedeSumarMedio('EFECTIVO', [qrA, efectivo], [])).toBe(false)
    expect(puedeSumarMedio('FIADO', [{ medio: 'FIADO' }], [])).toBe(false)
    expect(puedeSumarMedio('QR', [qrA, qrB, point, efectivo], [])).toBe(true) // 5.º
    expect(puedeSumarMedio('QR', [qrA, qrB, point, efectivo, { medio: 'TRANSFERENCIA', cuentaCobroId: 9 }], [])).toBe(false)
    const parcial = { medio: 'QR', cuentaCobroId: 3, montoCentavos: 600_000 } as const
    expect(puedeSumarMedio('QR', [qrB, point, efectivo], [parcial])).toBe(true) // 1 + 3 = 4 < 5
    expect(puedeSumarMedio('QR', [qrB, point, efectivo, qrA], [parcial])).toBe(false) // 1 + 4 = 5
    // Un parcial pasado a mano no cuenta para el máximo.
    expect(puedeSumarMedio('QR', [qrB, point, efectivo, qrA], [{ ...parcial, pasadoManual: true }])).toBe(true)
  })
})

// ADR 0113: nombre corto y «Ya facturada»; el aviso de /ws no trae el nombre y no tiene que borrarlo.
describe('candidatas con nombre y ya facturada (RF-08)', () => {
  it('se conservan cuando llega el aviso sin ellos', () => {
    const antes: CobroQR = { ...COBRO, medio: 'TRANSFERENCIA', candidatas: [{ ...CANDIDATA, nombrePagador: 'Juan P.', facturada: true }] }
    const e = alRespuesta(estadoInicialQR(), antes)
    const { estado } = alMensajeQR(e, ws('cobro_qr', { ...JSON_COBRO, medio: 'TRANSFERENCIA', candidatas: [JSON_CANDIDATA] }))
    expect(estado.cobro?.candidatas[0]).toMatchObject({ nombrePagador: 'Juan P.', facturada: true })
  })
  it('la hora lleva el día solo si no es de hoy', () => {
    const ahora = new Date('2026-12-24T15:00:00Z')
    expect(diaHoraCandidata('2026-12-24T14:20:00Z', ahora)).toBe('11:20')
    expect(diaHoraCandidata('2026-12-24T01:10:00Z', ahora)).toBe('23/12 22:10')
  })
})

// B-058, F-046: el Point vencido lo dice el servidor con `vencido`, no el texto del mensaje.
describe('Point vencido', () => {
  const point = { ...JSON_COBRO, medio: 'POINT', estado: 'Cancelado' }
  it.each([
    [{ vencido: true, mensaje: 'Se pasó el tiempo.' }, 'Vencido'],
    [{ mensaje: 'El cobro venció.' }, 'Cancelado'],
    [{ vencido: false, mensaje: 'El cobro venció.' }, 'Cancelado'],
  ])('%j → %s', async (extra, estado) => {
    const { cliente } = armar({ cobro: { ...point, ...extra } })
    expect((await cliente.verificar()).estado).toBe(estado)
  })
})

// N-39: QR, transferencia y Point dicen de qué venta son, como el cobro común (N-31).
describe('inicio de un cobro integrado con venta_id', () => {
  it('viaja en los tres', async () => {
    const r = { cobro: JSON_COBRO }
    const { cliente, llamadas } = armar(r, r, r)
    const p = { cuentaCobroId: 3, montoCentavos: 1_300_000, imprimir: null, ventaId: 7, totalCentavos: 1_300_000 }
    await cliente.iniciar(p)
    await cliente.iniciarTransferencia(p)
    await cliente.iniciarCobroPoint({ ...p, cuotas: 1, recargoPb: 0 })
    expect(llamadas().map((l) => (l[2] as { venta_id?: number }).venta_id)).toEqual([7, 7, 7])
    // M6: y con qué total a la vista se confirmó.
    expect(llamadas().map((l) => (l[2] as { total_centavos?: number }).total_centavos)).toEqual([1_300_000, 1_300_000, 1_300_000])
  })
})
