// Revisión visual completa del 2026-12-28 (FIX-20261228-visual-completa): lo que cambia en el cobro. Puntos 47, 49 y 66.
import { createRawSnippet } from 'svelte'
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import PanelQR from './PanelQR.svelte'
import CuotasElegir from './CuotasElegir.svelte'
import EstadoEspera from './EstadoEspera.svelte'
import { errorAlCancelar } from '../../lib/estadoVisualEspera'

const cuenta = createRawSnippet(() => ({ render: () => '<span>Cuenta</span>' }))

describe('QR sin internet (RF-08)', () => {
  it('no invita a cobrar con QR', () => {
    const con = render(PanelQR, { props: { integrada: true, manual: null, cuenta } }).body
    const sin = render(PanelQR, { props: { integrada: true, manual: null, cuenta, sinInternet: true } }).body
    expect(con).toContain('QR impreso')
    expect(sin).not.toContain('QR impreso')
  })
})

describe('cuotas de la tarjeta', () => {
  const html = (valor: string): string => render(CuotasElegir, { props: { id: 'c', valor, enviando: false, onCambiar: () => {} } }).body
  it('1, 3 y 6 se eligen con un clic; el campo aparece solo con «Otra»', () => {
    expect(html('3')).toContain('Otra')
    expect(html('3')).not.toMatch(/<input[^>]*id="c"/)
    expect(html('12')).toMatch(/<input[^>]*id="c"/)
  })
})

describe('no se pudo cancelar el cobro', () => {
  const error = errorAlCancelar('Mercado Pago no responde. Probá de nuevo.', 'POINT')
  it('dice dónde mirar si se pagó; otro error queda igual', () => {
    expect(error).toBe('No se pudo cancelar: Mercado Pago no responde. Fijate en la terminal.')
    expect(errorAlCancelar('Falta el PIN.', 'QR')).toBe('Falta el PIN.')
  })
  it('es un solo aviso', () => {
    const h = render(EstadoEspera, {
      props: {
        visual: { tono: 'aviso', titulo: 'Mercado Pago no responde', texto: 'No sabemos si pagó.', destacado: '' } as never,
        iconoMedio: 'qr', mensaje: '', idMensaje: 'm', error, botones: [], enviando: false, onBoton: () => {},
      },
    }).body
    expect(h.match(/No se pudo cancelar/g)).toHaveLength(1)
    expect(h.match(/role="alert"/g)).toHaveLength(1)
    expect(h).toContain('Fijate en la terminal.')
  })
})
