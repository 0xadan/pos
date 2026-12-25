// «Precios para revisar» (HU-20, RF-72): qué filas arrancan tildadas (I7 de la auditoría).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { RevisionCosto } from '../../lib/comprasApi'
import AlertasCosto from './AlertasCosto.svelte'

const fila = (hoy: number | null): RevisionCosto => ({
  productoId: 1, costoAnteriorCentavos: 150000, costoNuevoCentavos: 180000, subaPb: 2000, variacionPb: 2000, variacionGrande: true,
  factorSospechoso: false, alertaCosto: true, margenActualPb: 3888, margenObjetivoPb: 3000, margenBajo: false,
  precioVigenteCentavos: hoy, precioSugeridoCentavos: 235000,
})

function dibujar(hoy: number | null): { html: string; tildada: boolean } {
  const html = render(AlertasCosto, {
    props: { compraId: 1, comprasApi: { aplicarPrecios: () => Promise.resolve({ cambiados: 1 }) }, alertas: [fila(hoy)], nombreDe: () => 'Coca', pesables: [] },
  }).body
  // Sin los valores de los atributos: las clases de la casilla también dicen «checked:…».
  const casilla = (/<input[^>]*type="checkbox"[^>]*>/.exec(html)?.[0] ?? '').replace(/"[^"]*"/g, '')
  return { html, tildada: /\schecked/.test(casilla) }
}

describe('casilla de entrada', () => {
  it('una suba arranca tildada', () => {
    expect(dibujar(220000).tildada).toBe(true)
  })
  it('sin precio de hoy arranca tildada', () => {
    expect(dibujar(null).tildada).toBe(true)
  })
  it.each([250000, 235000])('si el sugerido no supera el precio de hoy (%i), la fila se ve sin tildar', (hoy) => {
    const { html, tildada } = dibujar(hoy)
    expect(tildada).toBe(false)
    expect(html).toContain('data-testid="alerta-costo"')
    expect(html).not.toContain('Aplicar 1 precio')
    // Sin nada tildado el botón no cuenta: queda apagado y dice qué hace.
    expect(html).not.toContain('Aplicar 0')
    expect(html).toMatch(/<button[^>]*\sdisabled[^>]*>(?:(?!<\/button>)[\s\S])*Aplicar precios/)
  })
})
