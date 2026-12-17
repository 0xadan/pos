// RF-44 (enlaces wa.me con texto prearmado de saldo de fiado), RF-71 (lista de
// deudores con wa.me por cliente), sección 1.5 [S9] (WhatsApp personal sin API
// ni credenciales) y RNF-12 (importes enteros en centavos sin float): pruebas
// Vitest de normalización telefónica AR y armado de URLs wa.me. Plan T-PC1-15.
//
// Contrato que asumen estas pruebas (frontend/src/lib/whatsapp.ts):
//
//   export function normalizarTelefonoAR(telefono: string | null | undefined): string | null
//   export function urlWhatsAppSaldo(
//     telefono: string | null | undefined,
//     nombre: string,
//     saldoCentavos: number,
//   ): string | null
//   export function urlWhatsAppPago(
//     telefono: string | null | undefined,
//     nombre: string,
//     montoPagoCentavos: number,
//     saldoActualCentavos: number,
//   ): string | null
import { describe, expect, it } from 'vitest'
import { normalizarTelefonoAR, urlWhatsAppFactura, urlWhatsAppPago, urlWhatsAppRecordatorio, urlWhatsAppSaldo } from './whatsapp'

// RF-44, RF-71, 1.5 [S9]: normalización de números locales/AR a prefijo 549.
describe('whatsapp: normalizarTelefonoAR', () => {
  it('normaliza móviles argentinos con 0, 15, espacios, paréntesis o +54', () => {
    expect(normalizarTelefonoAR('11 5555-1234')).toBe('5491155551234')
    expect(normalizarTelefonoAR('(011) 15-5555-1234')).toBe('5491155551234')
    expect(normalizarTelefonoAR('0351 15 5551234')).toBe('5493515551234')
    expect(normalizarTelefonoAR('02920 15-412345')).toBe('5492920412345')
    expect(normalizarTelefonoAR('+54 9 11 5555-1234')).toBe('5491155551234')
    expect(normalizarTelefonoAR('5491155551234')).toBe('5491155551234')
    expect(normalizarTelefonoAR('+54 11 15 5555-1234')).toBe('5491155551234')
  })

  it('devuelve null si falta, está vacío o tiene caracteres inválidos / pocos dígitos', () => {
    expect(normalizarTelefonoAR(null)).toBeNull()
    expect(normalizarTelefonoAR(undefined)).toBeNull()
    expect(normalizarTelefonoAR('')).toBeNull()
    expect(normalizarTelefonoAR('   ')).toBeNull()
    expect(normalizarTelefonoAR('sin teléfono')).toBeNull()
    expect(normalizarTelefonoAR('11-5555-abcd')).toBeNull()
    expect(normalizarTelefonoAR('12345')).toBeNull()
  })
})

// RF-44, RF-71, 1.5 [S9], RNF-12: armado de enlaces https://wa.me/... sin float.
describe('whatsapp: urlWhatsAppSaldo y urlWhatsAppPago', () => {
  it('construye URL wa.me de recordatorio de saldo con texto URL-encoded', () => {
    const url = urlWhatsAppSaldo('(011) 15-5555-1234', 'Juan Pérez', 1_500_000)
    expect(url).not.toBeNull()
    const parsed = new URL(url!)
    expect(parsed.origin).toBe('https://wa.me')
    expect(parsed.pathname).toBe('/5491155551234')
    const texto = parsed.searchParams.get('text')
    expect(texto).toBe('Hola Juan Pérez, te recordamos tu saldo actual en cuenta corriente: $15.000.')
  })

  it('construye URL wa.me tras cobro Alt+W con monto pagado y nuevo saldo en centavos formateados', () => {
    const url = urlWhatsAppPago('11 5555-1234', 'Juan Pérez', 1_000_000, 500_050)
    expect(url).not.toBeNull()
    const parsed = new URL(url!)
    expect(parsed.origin).toBe('https://wa.me')
    expect(parsed.pathname).toBe('/5491155551234')
    const texto = parsed.searchParams.get('text')
    expect(texto).toBe('Hola Juan Pérez, registramos tu pago de $10.000. Tu saldo actual es $5.000,50.')
  })

  it('devuelve null sin teléfono válido o si el importe no es entero seguro', () => {
    expect(urlWhatsAppSaldo(null, 'Juan Pérez', 1_500_000)).toBeNull()
    expect(urlWhatsAppPago('', 'Juan Pérez', 1_000_000, 500_000)).toBeNull()
    expect(() => urlWhatsAppSaldo('11 5555-1234', 'Juan', 100.5)).toThrow()
    expect(() => urlWhatsAppPago('11 5555-1234', 'Juan', 100.5, 0)).toThrow()
  })
})

// T-PC3-06. RF-55, RN-13, 1.5 [S9] (decisión 1 y enmienda 2): enlace wa.me de una factura con CAE.
// Contrato (lib/whatsapp.ts):
//   export interface DatosFacturaWhatsApp {
//     tipo: string                // 'Factura C'
//     puntoVenta: number; numero: number
//     fechaCbte: string           // AAAA-MM-DD
//     montoCentavos: number; cae: string; caeVto: string  // AAAA-MM-DD
//     razonSocial: string; urlQr: string
//   }
//   export function urlWhatsAppFactura(telefono: string | null | undefined, datos: DatosFacturaWhatsApp): string | null
//   // null sin teléfono válido (nunca wa.me/?text=); el texto lleva tipo, PV-número, fecha, monto, CAE, vencimiento y el enlace del QR.
describe('whatsapp: urlWhatsAppFactura', () => {
  const DATOS = {
    tipo: 'Factura C', puntoVenta: 2, numero: 123, fechaCbte: '2026-12-05', montoCentavos: 495_000,
    cae: '70123456789012', caeVto: '2026-12-15', razonSocial: 'Pérez Juan Carlos',
    urlQr: 'https://www.afip.gob.ar/fe/qr/?p=eyJ2ZXIiOjF9',
  }

  it('importe cero o negativo no arma enlace (revisión ronda 1)', () => {
    expect(urlWhatsAppFactura('11 5555-1234', { ...DATOS, montoCentavos: 0 })).toBeNull()
    expect(urlWhatsAppFactura('11 5555-1234', { ...DATOS, montoCentavos: -100 })).toBeNull()
  })

  it('arma el enlace con el texto completo y el enlace del QR de ARCA', () => {
    const url = urlWhatsAppFactura('11 5555-1234', DATOS)
    expect(url).not.toBeNull()
    const parsed = new URL(url!)
    expect(parsed.origin).toBe('https://wa.me')
    expect(parsed.pathname).toBe('/5491155551234')
    expect(parsed.searchParams.get('text')).toBe(
      'Hola, te enviamos tu Factura C 00002-00000123 del 05/12/2026 por $4.950 de Pérez Juan Carlos. ' +
        'CAE 70123456789012 (vence 15/12/2026). Verificala acá: https://www.afip.gob.ar/fe/qr/?p=eyJ2ZXIiOjF9',
    )
  })

  it('el importe con centavos se formatea sin float', () => {
    const url = urlWhatsAppFactura('+54 9 11 5555-1234', { ...DATOS, montoCentavos: 123_456 })
    expect(new URL(url!).searchParams.get('text')).toContain('por $1.234,56 de')
  })

  it('sin teléfono válido devuelve null: nunca wa.me/?text= (enmienda 2)', () => {
    for (const t of [null, undefined, '', '   ', 'sin teléfono', '12345']) {
      expect(urlWhatsAppFactura(t, DATOS)).toBeNull()
    }
  })

  it('un importe que no es entero seguro es un error', () => {
    expect(() => urlWhatsAppFactura('11 5555-1234', { ...DATOS, montoCentavos: 100.5 })).toThrow()
  })
})

// CP-63, RF-86, HU-07 @PC-4 (T-PC4-07): recordatorio de saldo con vencido.
describe('whatsapp: urlWhatsAppRecordatorio (CP-63)', () => {
  const TEL = '11 4444-2020'
  it('con vencido > 0 agrega «Tu cuenta tiene $3.000 vencidos.»', () => {
    const texto =
      'Hola Juan Pérez, te recordamos tu saldo actual en cuenta corriente: $6.000. Tu cuenta tiene $3.000 vencidos.'
    expect(urlWhatsAppRecordatorio(TEL, 'Juan Pérez', 600_000, 300_000)).toBe(
      `https://wa.me/5491144442020?text=${encodeURIComponent(texto)}`,
    )
  })
  it('con vencido 0 o null da lo mismo que urlWhatsAppSaldo', () => {
    const base = urlWhatsAppSaldo(TEL, 'Juan Pérez', 600_000)
    expect(base).not.toBeNull()
    expect(urlWhatsAppRecordatorio(TEL, 'Juan Pérez', 600_000, 0)).toBe(base)
    expect(urlWhatsAppRecordatorio(TEL, 'Juan Pérez', 600_000, null)).toBe(base)
  })
  it('con vencido negativo da el texto de saldo', () => {
    expect(urlWhatsAppRecordatorio(TEL, 'Juan Pérez', 600_000, -1)).toBe(urlWhatsAppSaldo(TEL, 'Juan Pérez', 600_000))
  })
  it('sin teléfono da null', () => {
    expect(urlWhatsAppRecordatorio(null, 'Juan Pérez', 600_000, 300_000)).toBeNull()
  })
  it('un importe con decimales tira RangeError', () => {
    expect(() => urlWhatsAppRecordatorio(TEL, 'Juan Pérez', 600_000, 1.5)).toThrow(RangeError)
  })
})
