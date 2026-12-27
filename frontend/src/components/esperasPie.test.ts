// RF-08 RF-53 (propuesta 0160-7 y 10): la espera dice el importe una sola vez, grande en la franja (el pie sin
// «Esperando $X»), y su ventana tiene el borde de arriba fijo, como la del cobro.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { CobroQR } from '../lib/cobroQR'
import EsperaPoint from './EsperaPoint.svelte'
import EsperaQR from './EsperaQR.svelte'
import EsperaTransferencia from './EsperaTransferencia.svelte'

const cobro = (medio: CobroQR['medio']): CobroQR => ({
  ventaId: 1, numero: 1, estado: 'EsperandoPago', cuentaCobroId: 1, montoCentavos: 530_050, venceEn: '2099-12-25T14:30:00Z',
  sinConexion: false, mensaje: '', imprimir: false, revisarPago: false, limitado: false, reintentoEn: null,
  medio, ventanaHasta: '2099-12-25T14:30:00Z', cuotas: 0, recargoPb: 0, recargoCentavos: 0,
  requiereAccion: false, cancelacionPendiente: false, candidatas: [],
})
const comunes = { enviando: false, onAccion: () => {}, onConfirmar: () => {} }
const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '')

const ESPERAS = [
  ['QR', 'qr-monto', () => render(EsperaQR, { props: { cobro: cobro('QR'), ...comunes } }).body],
  ['Point', 'point-monto', () => render(EsperaPoint, { props: { cobro: cobro('POINT'), ...comunes } }).body],
  ['transferencia', 'transf-monto', () => render(EsperaTransferencia, { props: { cobro: cobro('TRANSFERENCIA'), ...comunes } }).body],
] as const

describe.each(ESPERAS)('espera de %s', (_, id, pantalla) => {
  it('el importe va en la franja y no se repite en el pie', () => {
    const h = texto(pantalla())
    expect(h).toContain(`data-testid="${id}">$5.300,50<`)
    expect(h).not.toContain('Esperando $')
    expect(h).not.toContain('espera-pie')
  })

  it('el borde de arriba queda fijo', () => {
    expect(pantalla()).toContain('data-arriba-fijo')
  })
})
