// T-DIS-06 carril C: textos e insignias de Configuración como el lienzo y los bocetos (LEEME-2).
// RF-07 (cuentas de cobro), RF-09 (certificado), RF-11/RF-70 (tope anual), RF-47 (impresión), RNF-04 (el token no se muestra).
import { describe, expect, it } from 'vitest'
import type { CuentaCobro } from './cuentasApi'
import {
  CHIPS_COLUMNAS,
  CHIPS_IMPRESION_DEFAULT,
  CHIPS_IMPRESION_MODO,
  CHIPS_PIN_CAJON,
  detalleCuenta,
  insigniaCertificado,
  insigniaCuenta,
  insigniaTope,
} from './configuracionVista'

const base: CuentaCobro = {
  id: 1,
  cuit: '20111111112',
  tipo: 'MANUAL',
  nombre: 'Mercado Pago Adán',
  admiteTransferencia: false,
  admiteQr: false,
  admiteTarjeta: false,
  activo: true,
}

describe('tarjeta de cuenta de cobro (RF-07, lienzo Configuracion)', () => {
  it('conectada: «✓ Conectada» verde; manual: «Manual» neutra; dada de baja: neutra', () => {
    expect(insigniaCuenta({ ...base, tieneToken: true })).toEqual({ tono: 'exito', texto: '✓ Conectada' })
    expect(insigniaCuenta(base)).toEqual({ tono: 'neutra', texto: 'Manual' })
    expect(insigniaCuenta({ ...base, activo: false, tieneToken: true })).toEqual({ tono: 'neutra', texto: 'Dada de baja' })
  })

  it('la prueba fallida pide revisar la conexión (ámbar)', () => {
    expect(insigniaCuenta({ ...base, tieneToken: true }, 'fallo')).toEqual({ tono: 'aviso', texto: '! Revisar conexión' })
  })

  it('segunda línea: CUIT, medios, caja, Point y cobros sin venta', () => {
    const c = { ...base, tieneToken: true, admiteQr: true, mpExternalPosId: 'CAJA1', admiteTarjeta: true, terminalId: 'T1', verCobros: true }
    expect(detalleCuenta(c)).toBe('CUIT 20-11111111-2 · QR de la caja · Point · avisa cobros que no son de una venta')
  })

  it('manual con transferencia: lo dice; QR sin caja también', () => {
    expect(detalleCuenta({ ...base, admiteTransferencia: true })).toBe('CUIT 20-11111111-2 · Solo transferencias cargadas a mano')
    expect(detalleCuenta({ ...base, admiteTransferencia: true, admiteQr: true })).toBe('CUIT 20-11111111-2 · Transferencias cargadas a mano · QR')
    expect(detalleCuenta({ ...base, tieneToken: true, admiteQr: true, admiteTransferencia: true })).toBe(
      'CUIT 20-11111111-2 · Transferencia · QR sin caja elegida',
    )
    expect(detalleCuenta({ ...base, admiteTarjeta: true })).toBe('CUIT 20-11111111-2 · Tarjeta')
    // Con terminal elegida dice «Point» (como el lienzo), aunque la tarjeta no esté marcada.
    expect(detalleCuenta({ ...base, tieneToken: true, terminalId: 'TERM-1' })).toBe('CUIT 20-11111111-2 · Point')
  })

  it('nunca muestra el token ni el usuario de Mercado Pago (RNF-04)', () => {
    const c = { ...base, tieneToken: true, mpUserId: '123456789', admiteQr: true }
    expect(detalleCuenta(c)).not.toContain('123456789')
  })
})

describe('insignia del certificado (RF-09, boceto ConfigFacturacion)', () => {
  it.each([
    [{ estado: 'POR_VENCER', diasRestantes: 29 }, { tono: 'aviso', texto: '! Vence en 29 días' }],
    [{ estado: 'VENCIDO', diasRestantes: 0 }, { tono: 'error', texto: '✕ Certificado vencido' }],
    [{ estado: 'SIN_CERTIFICADO', diasRestantes: 0 }, { tono: 'neutra', texto: 'Sin certificado' }],
    [{ estado: 'VIGENTE', diasRestantes: 200 }, null],
  ])('%j → %j', (cert, quiero) => {
    expect(insigniaCertificado(cert as never)).toEqual(quiero)
  })
})

describe('insignia del tope anual (RF-11, RF-70, boceto ConfigTopeAnual)', () => {
  it.each([
    ['sin_tope', null, { tono: 'neutra', texto: '— Sin tope' }],
    ['normal', 4550, { tono: 'neutra', texto: '45,5%' }],
    ['amarilla', 8000, { tono: 'aviso', texto: '! 80%' }],
    ['roja', 9200, { tono: 'error', texto: '! 92%' }],
    ['superado', 10100, { tono: 'error', texto: '✕ 101%' }],
  ])('%s %s', (nivel, pb, quiero) => {
    expect(insigniaTope(nivel as never, pb)).toEqual(quiero)
  })
})

describe('chips de 2 o 3 valores (LEEME-2, decisión 4)', () => {
  it('mismos valores que hoy, con mayúscula inicial', () => {
    expect(CHIPS_IMPRESION_MODO).toEqual([
      { id: 'preguntar', texto: 'Preguntar' },
      { id: 'siempre', texto: 'Siempre' },
      { id: 'nunca', texto: 'Nunca' },
    ])
    expect(CHIPS_IMPRESION_DEFAULT).toEqual([
      { id: 'imprimir', texto: 'Imprimir' },
      { id: 'no_imprimir', texto: 'No imprimir' },
    ])
    expect(CHIPS_COLUMNAS.map((c) => c.id)).toEqual(['42', '48'])
    expect(CHIPS_PIN_CAJON.map((c) => c.id)).toEqual(['2', '5'])
  })
})
