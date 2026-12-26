// Aspecto de la espera (QR, transferencia, Point), sin DOM. Láminas K-Espera-* (T-CERO-03). RF-08, RF-53, RF-77,
// RN-14, ADR 0028 (nunca solo color: cada tono lleva ícono y título).
//
// Contrato (frontend/src/lib/estadoVisualEspera.ts):
//   estadoVisualEspera(cobro, ahoraMs, destino?) → { tono, titulo, texto, destacado }
//   Tono: 'error' = Rechazado o Vencido (no en transferencia); 'aviso' = sin conexión, 429, pago a revisar o ventana
//   de la transferencia terminada; el resto = 'espera'.
//   tituloBanda(cobro): la franja amarilla. botonesEspera(botones) → { cuerpo, pie }. pie: 'esperando' o final.
import { describe, expect, it } from 'vitest'
import type { CobroQR } from './cobroQR'
import { botonesEspera, estadoVisualEspera, textoBotonEspera, tituloBanda } from './estadoVisualEspera'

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

const SIN_FACTURA = /factura se hace sola/i
const SIN_INTERNET = /sin internet/i

describe('estadoVisualEspera: QR', () => {
  it('esperando el pago: que escanee el QR, con el monto', () => {
    for (const estado of ['EsperandoPago', 'Timeout']) {
      expect(estadoVisualEspera(cobro({ estado }), AHORA)).toEqual({
        tono: 'espera', titulo: 'Que escanee el QR de la caja',
        texto: 'Le aparece $13.000 en el celular. Cuando paga, la venta se cierra sola.', destacado: '',
      })
    }
  })
  it('hasta que Mercado Pago toma el cobro no dice que el cliente ya lo ve (QR y Point)', () => {
    for (const medio of ['QR', 'POINT'] as const) {
      expect(estadoVisualEspera(cobro({ medio, estado: 'Creado' }), AHORA)).toEqual({ tono: 'espera', titulo: 'Preparando el cobro…', texto: '', destacado: '' })
    }
  })
  it('vencido: error, «El QR venció sin pago»', () => {
    expect(estadoVisualEspera(cobro({ estado: 'Vencido' }), AHORA)).toEqual({
      tono: 'error', titulo: 'El QR venció sin pago',
      texto: 'No se cobró nada. Podés cobrar de nuevo o elegir otro medio acá arriba.', destacado: '',
    })
  })
  it('rechazado: error', () => {
    expect(estadoVisualEspera(cobro({ estado: 'Rechazado' }), AHORA)).toMatchObject({ tono: 'error', titulo: 'Mercado Pago rechazó el pago' })
  })
  it('sin conexión: el título dice el problema, sin «Sin internet»', () => {
    const v = estadoVisualEspera(cobro({ estado: 'Timeout', sinConexion: true }), AHORA)
    expect(v).toMatchObject({ tono: 'aviso', titulo: 'Mercado Pago no responde' })
    expect(v.texto).toBe('No sabemos si pagó. Miralo en el celular del cliente antes de seguir.')
  })
  it('pago a revisar con sinConexion: Mercado Pago contestó, no es «no responde»', () => {
    const c = cobro({ sinConexion: true, revisarPago: true })
    expect(estadoVisualEspera(c, AHORA)).toMatchObject({ tono: 'aviso', titulo: 'Revisá el pago' })
  })
  it('429: aviso de esperar', () => {
    expect(estadoVisualEspera(cobro({ limitado: true }), AHORA)).toMatchObject({ tono: 'aviso', titulo: 'Mercado Pago pide esperar un momento' })
  })
})

describe('estadoVisualEspera: Point', () => {
  const point = (p: Partial<CobroQR>) => cobro({ medio: 'POINT', cuotas: 1, ...p })
  it('esperando la terminal', () => {
    expect(estadoVisualEspera(point({}), AHORA)).toEqual({
      tono: 'espera', titulo: 'Pasá la tarjeta por el Point', texto: 'Seguí las instrucciones de la terminal.', destacado: '',
    })
  })
  it('cancelando: espera (no es un problema)', () => {
    expect(estadoVisualEspera(point({ cancelacionPendiente: true }), AHORA)).toMatchObject({ tono: 'espera', titulo: 'Cancelando en el Point…' })
  })
  it('rechazado y vencido: error', () => {
    expect(estadoVisualEspera(point({ estado: 'Rechazado' }), AHORA)).toMatchObject({ tono: 'error', titulo: 'El Point rechazó la tarjeta' })
    expect(estadoVisualEspera(point({ estado: 'Vencido' }), AHORA)).toMatchObject({ tono: 'error', titulo: 'El cobro en el Point venció' })
  })
  it('sin conexión: aviso «Mercado Pago no responde»; requiereAccion sigue en espera', () => {
    expect(estadoVisualEspera(point({ sinConexion: true }), AHORA)).toMatchObject({ tono: 'aviso', titulo: 'Mercado Pago no responde' })
    expect(estadoVisualEspera(point({ requiereAccion: true }), AHORA).tono).toBe('espera')
  })
})

describe('estadoVisualEspera: transferencia', () => {
  const transf = (p: Partial<CobroQR>) => cobro({ medio: 'TRANSFERENCIA', ventanaHasta: '2026-12-13T15:05:00Z', ...p })
  it('buscando: «Que transfiera el monto exacto a …» con el alias destacado aparte (lámina 0128-1)', () => {
    expect(estadoVisualEspera(transf({}), AHORA, { alias: 'local.adan.mp', cvu: '000123' })).toEqual({
      tono: 'espera', titulo: 'Todavía no llegó', texto: 'Que transfiera el monto exacto a ', destacado: 'local.adan.mp',
    })
  })
  it('sin alias: el CVU; sin ninguno, el monto exacto', () => {
    expect(estadoVisualEspera(transf({}), AHORA, { alias: null, cvu: '000123' })).toMatchObject({ destacado: '000123' })
    expect(estadoVisualEspera(transf({}), AHORA)).toMatchObject({ texto: 'Que transfiera el monto exacto.', destacado: '' })
  })
  it('ventana terminada: «No apareció»; justo en el límite también', () => {
    const despues = Date.parse('2026-12-13T15:05:00Z')
    expect(estadoVisualEspera(transf({}), despues)).toMatchObject({ tono: 'aviso', titulo: 'No apareció' })
    expect(estadoVisualEspera(transf({}), despues - 1).tono).toBe('espera')
  })
  it('sin conexión, 429 o pago a revisar: aviso', () => {
    expect(estadoVisualEspera(transf({ sinConexion: true }), AHORA)).toMatchObject({ tono: 'aviso', titulo: 'Mercado Pago no responde' })
    expect(estadoVisualEspera(transf({ limitado: true }), AHORA).tono).toBe('aviso')
    expect(estadoVisualEspera(transf({ revisarPago: true }), AHORA).tono).toBe('aviso')
  })
  it('Rechazado o Vencido en transferencia no es error: sigue esperando', () => {
    for (const estado of ['Rechazado', 'Vencido']) {
      expect(estadoVisualEspera(transf({ estado }), AHORA)).toMatchObject({ tono: 'espera', titulo: 'Todavía no llegó' })
    }
  })
  it('nunca promete la factura ni dice «Sin internet»', () => {
    for (const p of [{}, { sinConexion: true }, { estado: 'Vencido' }, { estado: 'Rechazado' }]) {
      for (const medio of ['QR', 'POINT', 'TRANSFERENCIA'] as const) {
        const v = estadoVisualEspera(cobro({ medio, ...p }), AHORA)
        expect(`${v.titulo} ${v.texto}`).not.toMatch(SIN_FACTURA)
        expect(`${v.titulo} ${v.texto}`).not.toMatch(SIN_INTERNET)
      }
    }
  })
})

describe('franja y botones de la espera', () => {
  it('la franja dice qué se cobra', () => {
    expect(tituloBanda(cobro({}))).toBe('Esperando el pago con QR')
    expect(tituloBanda(cobro({ estado: 'Vencido' }))).toBe('A cobrar con QR')
    expect(tituloBanda(cobro({ medio: 'POINT' }))).toBe('Esperando el pago con tarjeta')
    expect(tituloBanda(cobro({ medio: 'TRANSFERENCIA' }))).toBe('A cobrar por transferencia')
  })
  it('textos del lienzo', () => {
    const c = cobro({})
    expect(textoBotonEspera(c, 'cancelar')).toBe('Cancelar el cobro')
    expect(textoBotonEspera(c, 'manual')).toBe('Ya pagó: cargar a mano')
    expect(textoBotonEspera(c, 'verificar')).toBe('Revisar ahora')
    expect(textoBotonEspera(c, 'otro')).toBe('Cobrar de nuevo con QR')
    expect(textoBotonEspera(c, 'volver')).toBe('Volver al ticket')
    expect(textoBotonEspera(cobro({ medio: 'POINT' }), 'otro')).toBe('Cobrar de nuevo con el Point')
  })
  it('«Revisar ahora» y cargar a mano en el cuerpo; el resto en el pie', () => {
    expect(botonesEspera(['cancelar', 'verificar', 'manual'])).toEqual({ cuerpo: ['verificar', 'manual'], pie: ['cancelar'] })
    expect(botonesEspera(['otro', 'volver'])).toEqual({ cuerpo: [], pie: ['volver', 'otro'] })
  })
})
