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
