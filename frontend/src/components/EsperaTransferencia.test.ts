// RF-08, RN-03, CP-06, ADR 0002: dos transferencias iguales se distinguen por el final del código del comprobante.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { CandidataTransferencia, CobroQR } from '../lib/cobroQR'
import EsperaTransferencia from './EsperaTransferencia.svelte'

const visible = (h: string) =>
  h
    .replace(/<!--[^>]*-->/g, '')
    .replace(/<span class="sr-only">.*?<\/span>/g, '')
    .replace(/<[^>]+>/g, '')
    .replace(/\s+/g, ' ')

const candidata = (id: number, e2eFin: string): CandidataTransferencia => ({ id, montoCentavos: 530_000, creado: '2026-12-25T14:20:00Z', e2eFin })

function pantalla(datos: Pick<CobroQR, 'candidatas' | 'usadas'>): string {
  const cobro: CobroQR = {
    ventaId: 1, numero: 1, estado: 'EsperandoPago', cuentaCobroId: 1, montoCentavos: 530_000, venceEn: '2026-12-25T14:30:00Z',
    sinConexion: false, mensaje: '', imprimir: false, revisarPago: false, limitado: false, reintentoEn: null,
    medio: 'TRANSFERENCIA', ventanaHasta: '2026-12-25T14:30:00Z', cuotas: 0, recargoPb: 0, recargoCentavos: 0,
    requiereAccion: false, cancelacionPendiente: false, ...datos,
  }
  return render(EsperaTransferencia, { props: { cobro, enviando: false, onAccion: () => {}, onConfirmar: () => {} } }).body
}

describe('EsperaTransferencia', () => {
  it('cada renglón muestra «termina en» con el final del código, también para el lector de pantalla', () => {
    const h = pantalla({ candidatas: [candidata(1001, '4F7K2Q'), candidata(1002, '9B3X1Z')] })
    expect(visible(h)).toContain('operación 1001 · termina en 4F7K2Q')
    expect(visible(h)).toContain('operación 1002 · termina en 9B3X1Z')
    expect(h).toMatch(/aria-label="[^"]*operación 1001, termina en 4F7K2Q"/)
  })

  it('la ya usada en otra venta también lo muestra', () => {
    const h = pantalla({ candidatas: [candidata(1001, '4F7K2Q')], usadas: [{ ...candidata(1003, '7C5D8E'), ventaNumeroTicket: 12 }] })
    expect(visible(h)).toContain('operación 1003 · termina en 7C5D8E')
  })

  it('sin el código no dice «termina en»', () => {
    expect(pantalla({ candidatas: [candidata(1001, '')] })).not.toContain('termina en')
  })
})
