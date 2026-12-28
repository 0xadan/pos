// T-DIS-06 carril C: textos e insignias de Configuración.
// RF-07 (cuentas de cobro), RF-09 (certificado), RF-11/RF-70 (tope anual), RF-47 (impresión), RNF-04 (el token no se muestra).
import { describe, expect, it } from 'vitest'
import type { CuentaCobro } from './cuentasApi'
import {
  CHIPS_IMPRESION_DEFAULT,
  detalleCuenta,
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

describe('chips de 2 o 3 valores (LEEME-2, decisión 4)', () => {
  it('mismos valores que hoy, con mayúscula inicial', () => {
    expect(CHIPS_IMPRESION_DEFAULT).toEqual([
      { id: 'imprimir', texto: 'Imprimir' },
      { id: 'no_imprimir', texto: 'No imprimir' },
    ])
  })
})
