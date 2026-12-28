// T-PC2-04 tanda 4, pregunta 1: el store del cobro QR ignora el mensaje
// cobro_visor (es del visor de PC-5) y sigue aplicando cobro_qr con la espera
// por límite de Mercado Pago (429, RF-77). Contrato: cobroQR.alMensajeWS(m)
// toma { tipo, datos }; cobroQR.estado.cobro.{limitado, reintentoEn}.
import { describe, expect, it } from 'vitest'
import { cobroQR } from './cobroQR.svelte'

const COBRO = {
  venta_id: 7, numero: 1, estado: 'EsperandoPago', cuenta_cobro_id: 3, monto_centavos: 1_300_000,
  vence_en: '2026-12-08T15:10:00Z', sin_conexion: false, mensaje: '', imprimir: false, revisar_pago: false,
  limitado: false, reintento_en: null,
}

describe('store cobroQR (T-PC2-04)', () => {
  it('ignora cobro_visor: ni estado ni versión cambian', () => {
    cobroQR.respuesta({
      ventaId: 7, numero: 1, estado: 'EsperandoPago', cuentaCobroId: 3, montoCentavos: 1_300_000,
      venceEn: '2026-12-08T15:10:00Z', sinConexion: false, mensaje: '', imprimir: false, revisarPago: false,
      limitado: false, reintentoEn: null, medio: 'QR', candidatas: [], ventanaHasta: null,
      cuotas: 0, recargoPb: 0, recargoCentavos: 0, requiereAccion: false, cancelacionPendiente: false,
    })
    const antes = cobroQR.estado
    const version = cobroQR.version()
    cobroQR.alMensajeWS({
      tipo: 'cobro_visor',
      datos: { venta_id: 7, monto_centavos: 1_300_000, estado: 'Aprobado', vence_en: '2026-12-08T15:10:00Z' },
    })
    expect(cobroQR.estado).toBe(antes)
    expect(cobroQR.version()).toBe(version)
    expect(cobroQR.estado.cobro?.estado).toBe('EsperandoPago')
  })

  it('cobro_qr con limitado entra y sale de la espera', () => {
    cobroQR.alMensajeWS({ tipo: 'cobro_qr', datos: { ...COBRO, limitado: true, reintento_en: '2026-12-08T15:00:04Z' } })
    expect(cobroQR.estado.cobro).toMatchObject({ limitado: true, reintentoEn: '2026-12-08T15:00:04Z' })
    cobroQR.alMensajeWS({ tipo: 'cobro_qr', datos: COBRO })
    expect(cobroQR.estado.cobro).toMatchObject({ limitado: false, reintentoEn: null })
  })
})

// T-NUE-131 (RF-53, CP-85): el aviso de cuotas entra al store y cerrarlo lo saca.
it('store cobroQR: guarda y cierra el aviso de cuotas distintas', () => {
  cobroQR.alMensajeWS({
    tipo: 'cobro_point_cuotas',
    datos: { intento_id: 8, venta_id: 12, mensaje: 'Ticket 12: se eligieron 3 cuotas y se pagó en 1.', detalle: '' },
  })
  expect(cobroQR.estado.avisosCuotas).toEqual([
    { intentoId: 8, ventaId: 12, mensaje: 'Ticket 12: se eligieron 3 cuotas y se pagó en 1.', detalle: '' },
  ])
  cobroQR.entendido([], 8)
  expect(cobroQR.estado.avisosCuotas).toEqual([])
})

// T-PC2-06 tanda 3: estado de cobro POINT (RF-53, RN-08, RN-14, CP-22).
describe('store cobroQR con MP Point (T-PC2-06)', () => {
  const COBRO_POINT = {
    ...COBRO,
    venta_id: 9,
    numero: 1,
    medio: 'POINT',
    monto_centavos: 1_150_000,
    cuotas: 3,
    recargo_pb: 1500,
    recargo_centavos: 150_000,
    requiere_accion: false,
    cancelacion_pendiente: false,
  }

  it('guarda medio POINT, cuotas, recargo, requiere_accion y cancelacion_pendiente por WS', () => {
    const version = cobroQR.version()
    cobroQR.leido(
      {
        cobro: {
          ventaId: 9,
          numero: 1,
          estado: 'EsperandoPago',
          cuentaCobroId: 3,
          montoCentavos: 1_150_000,
          venceEn: '2026-12-08T15:10:00Z',
          sinConexion: false,
          mensaje: '',
          imprimir: false,
          revisarPago: false,
          limitado: false,
          reintentoEn: null,
          medio: 'POINT',
          candidatas: [],
          ventanaHasta: null,
          cuotas: 3,
          recargoPb: 1500,
          recargoCentavos: 150_000,
          requiereAccion: false,
          cancelacionPendiente: false,
        } as unknown as Parameters<typeof cobroQR.respuesta>[0],
        pagosSinCobrar: [],
        pagosSinVenta: [],
        ultimoFallido: null,
      },
      version,
    )

    cobroQR.alMensajeWS({
      tipo: 'cobro_qr',
      datos: { ...COBRO_POINT, requiere_accion: true, cancelacion_pendiente: true },
    })
    expect(cobroQR.estado.cobro).toMatchObject({
      medio: 'POINT',
      montoCentavos: 1_150_000,
      cuotas: 3,
      recargoPb: 1500,
      recargoCentavos: 150_000,
      requiereAccion: true,
      cancelacionPendiente: true,
    })

    cobroQR.alMensajeWS({
      tipo: 'cobro_qr',
      datos: { ...COBRO_POINT, estado: 'Aprobado', requiere_accion: false, cancelacion_pendiente: false },
    })
    expect(cobroQR.estado.cobro).toMatchObject({
      estado: 'Aprobado',
      medio: 'POINT',
      cuotas: 3,
      recargoCentavos: 150_000,
      requiereAccion: false,
      cancelacionPendiente: false,
    })
    cobroQR.cerrar()
  })

  it('reabre un cobro POINT en Timeout al leer el estado tras recargar (CP-22, RN-14)', () => {
    cobroQR.cerrar()
    const version = cobroQR.version()
    const cobroLeido = {
      ventaId: 10,
      numero: 2,
      estado: 'Timeout',
      cuentaCobroId: 3,
      montoCentavos: 1_000_000,
      venceEn: '2026-12-08T15:10:00Z',
      sinConexion: true,
      mensaje: 'Mercado Pago no responde.',
      imprimir: false,
      revisarPago: false,
      limitado: false,
      reintentoEn: null,
      medio: 'POINT',
      candidatas: [],
      ventanaHasta: null,
      cuotas: 1,
      recargoPb: 0,
      recargoCentavos: 0,
      requiereAccion: true,
      cancelacionPendiente: false,
    } as unknown as Parameters<typeof cobroQR.respuesta>[0]
    cobroQR.leido({ cobro: cobroLeido, pagosSinCobrar: [], pagosSinVenta: [], ultimoFallido: null }, version)
    expect(cobroQR.estado.cobro).toMatchObject({
      ventaId: 10,
      estado: 'Timeout',
      medio: 'POINT',
      sinConexion: true,
      requiereAccion: true,
    })
    cobroQR.cerrar()
  })
})
