// T-DIS-03 tanda 3: tono, ícono y título de la espera (QR, transferencia, Point), sin DOM.
// RF-08, RF-53, RF-77, RN-14, ADR 0028 (nunca solo color: cada tono lleva ícono y título).
//
// Contrato (frontend/src/lib/estadoVisualEspera.ts):
//   estadoVisualEspera(cobro: CobroQR, ahoraMs: number) → { tono: 'espera' | 'aviso' | 'error', icono: '…' | '!' | '✕', titulo: string }
//   Tono: 'error' = Rechazado; 'aviso' = Vencido, sin conexión, MP pide esperar (429), pago a revisar,
//   o ventana de la transferencia terminada; el resto (pendiente, cancelación en curso) = 'espera'.
//   Ícono: espera '…', aviso '!', error '✕'. Títulos: los de hoy de cada espera.
import { describe, expect, it } from 'vitest'
import type { CobroQR } from './cobroQR'
import { estadoVisualEspera } from './estadoVisualEspera'

const AHORA = Date.parse('2026-12-13T15:00:00Z')

function cobro(parcial: Partial<CobroQR>): CobroQR {
  return {
    ventaId: 1, numero: 1, estado: 'EsperandoPago', cuentaCobroId: 1, montoCentavos: 1_300_000,
    venceEn: '2026-12-13T15:10:00Z', sinConexion: false, mensaje: '', imprimir: false, revisarPago: false,
    limitado: false, reintentoEn: null, medio: 'QR', candidatas: [], ventanaHasta: null, cuotas: 0,
    recargoPb: 0, recargoCentavos: 0, requiereAccion: false, cancelacionPendiente: false,
    ...parcial,
  }
}

describe('estadoVisualEspera: QR', () => {
  it('esperando el pago: tono espera, «…»', () => {
    for (const estado of ['Creado', 'EsperandoPago', 'Timeout']) {
      expect(estadoVisualEspera(cobro({ estado }), AHORA)).toEqual({ tono: 'espera', icono: '…', titulo: 'Esperando el pago' })
    }
  })
  it('vencido: aviso «!»', () => {
    expect(estadoVisualEspera(cobro({ estado: 'Vencido' }), AHORA)).toEqual({ tono: 'aviso', icono: '!', titulo: 'El QR venció' })
  })
  it('rechazado: error «✕»', () => {
    expect(estadoVisualEspera(cobro({ estado: 'Rechazado' }), AHORA)).toEqual({ tono: 'error', icono: '✕', titulo: 'Cobro rechazado' })
  })
  it('sin conexión, 429 o pago a revisar: aviso «!» y el título de la espera', () => {
    const esperado = { tono: 'aviso', icono: '!', titulo: 'Esperando el pago' }
    expect(estadoVisualEspera(cobro({ estado: 'Timeout', sinConexion: true }), AHORA)).toEqual(esperado)
    expect(estadoVisualEspera(cobro({ limitado: true }), AHORA)).toEqual(esperado)
    expect(estadoVisualEspera(cobro({ revisarPago: true }), AHORA)).toEqual(esperado)
  })
})

describe('estadoVisualEspera: Point', () => {
  const point = (p: Partial<CobroQR>) => cobro({ medio: 'POINT', cuotas: 1, ...p })
  it('esperando la terminal: espera', () => {
    expect(estadoVisualEspera(point({}), AHORA)).toEqual({ tono: 'espera', icono: '…', titulo: 'Esperando la terminal Point' })
  })
  it('cancelando en la terminal: espera (no es un problema)', () => {
    expect(estadoVisualEspera(point({ cancelacionPendiente: true }), AHORA)).toEqual({ tono: 'espera', icono: '…', titulo: 'Cancelando en la terminal' })
  })
  it('vencido y rechazado', () => {
    expect(estadoVisualEspera(point({ estado: 'Vencido' }), AHORA)).toEqual({ tono: 'aviso', icono: '!', titulo: 'El cobro venció' })
    expect(estadoVisualEspera(point({ estado: 'Rechazado' }), AHORA)).toEqual({ tono: 'error', icono: '✕', titulo: 'Cobro rechazado en terminal' })
  })
  it('sin conexión o requiere acción: sin conexión es aviso; requiereAccion solo habilita Manual (espera)', () => {
    expect(estadoVisualEspera(point({ sinConexion: true }), AHORA)).toEqual({ tono: 'aviso', icono: '!', titulo: 'Esperando la terminal Point' })
    expect(estadoVisualEspera(point({ requiereAccion: true }), AHORA).tono).toBe('espera')
  })
})

describe('estadoVisualEspera: transferencia', () => {
  const transf = (p: Partial<CobroQR>) => cobro({ medio: 'TRANSFERENCIA', ventanaHasta: '2026-12-13T15:05:00Z', ...p })
  it('buscando dentro de la ventana: espera', () => {
    expect(estadoVisualEspera(transf({}), AHORA)).toEqual({ tono: 'espera', icono: '…', titulo: 'Esperando la transferencia' })
  })
  it('ventana terminada: aviso «!»; justo en el límite también', () => {
    const despues = Date.parse('2026-12-13T15:05:00Z')
    expect(estadoVisualEspera(transf({}), despues)).toEqual({ tono: 'aviso', icono: '!', titulo: 'Esperando la transferencia' })
    expect(estadoVisualEspera(transf({}), despues - 1).tono).toBe('espera')
  })
  it('sin conexión, 429 o pago a revisar: aviso', () => {
    expect(estadoVisualEspera(transf({ sinConexion: true }), AHORA).tono).toBe('aviso')
    expect(estadoVisualEspera(transf({ limitado: true }), AHORA).tono).toBe('aviso')
    expect(estadoVisualEspera(transf({ revisarPago: true }), AHORA).tono).toBe('aviso')
  })
  it('el título no cambia con el estado', () => {
    expect(estadoVisualEspera(transf({ estado: 'Vencido' }), AHORA).titulo).toBe('Esperando la transferencia')
  })
})

describe('estadoVisualEspera: transferencia rechazada (corrección ronda 1)', () => {
  it('Rechazado en transferencia no es error: sigue esperando', () => {
    const v = estadoVisualEspera(cobro({ medio: 'TRANSFERENCIA', ventanaHasta: '2026-12-13T15:05:00Z', estado: 'Rechazado' }), AHORA)
    expect(v.tono).toBe('espera')
    expect(v.icono).toBe('…')
  })
})
