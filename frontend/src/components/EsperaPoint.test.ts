// RF-53, CU-05, CP-85 (T-NUE-131, lámina 0127-1): la espera del Point dice en grande en cuántas cuotas tiene que ser.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { CobroQR } from '../lib/cobroQR'
import EsperaPoint from './EsperaPoint.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ')

function pantalla(datos: Partial<CobroQR>): string {
  const cobro: CobroQR = {
    ventaId: 1, numero: 1, estado: 'EsperandoPago', cuentaCobroId: 1, montoCentavos: 3_430_840, venceEn: '2026-12-25T14:30:00Z',
    sinConexion: false, mensaje: '', imprimir: false, revisarPago: false, limitado: false, reintentoEn: null,
    medio: 'POINT', candidatas: [], ventanaHasta: null, cuotas: 3, recargoPb: 1200, recargoCentavos: 367_590,
    requiereAccion: false, cancelacionPendiente: false, ...datos,
  }
  return render(EsperaPoint, { props: { cobro, enviando: false, onAccion: () => {} } }).body
}

describe('EsperaPoint: cuotas', () => {
  it('con 3 cuotas y con 1', () => {
    expect(texto(pantalla({}))).toMatch(/En la terminal\s+Tiene que ser en 3 cuotas/)
    expect(texto(pantalla({ cuotas: 1, recargoCentavos: 0 }))).toContain('Tiene que ser en 1 cuota ')
  })
  it('sigue a la vista si la terminal no responde y se va cuando el cobro terminó sin pago', () => {
    expect(texto(pantalla({ sinConexion: true }))).toContain('Tiene que ser en 3 cuotas')
    expect(texto(pantalla({ estado: 'Rechazado' }))).not.toContain('Tiene que ser')
  })
  // CU-05: Mercado Pago rechazó la orden con esas cuotas; nadie pasó una tarjeta.
  it('orden rechazada con esas cuotas: no habla de la tarjeta; la tarjeta rechazada sigue igual', () => {
    const orden = texto(pantalla({ estado: 'Rechazado', cuotasRechazadas: true }))
    expect(orden).toContain('Mercado Pago rechazó el cobro en 3 cuotas')
    expect(orden).toContain('No se cobró nada. Probá con otra cantidad u otro medio.')
    expect(orden).not.toContain('rechazó la tarjeta')
    expect(texto(pantalla({ estado: 'Rechazado' }))).toContain('El Point rechazó la tarjeta')
  })
})
