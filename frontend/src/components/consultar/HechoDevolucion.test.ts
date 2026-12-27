// RF-33 RN-04 (auditoría 2026-12-26, U-008): al terminar una devolución con factura queda una sola franja.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import HechoDevolucion from './HechoDevolucion.svelte'

const html = (exito: string | null, nc: string | null): string => render(HechoDevolucion, { props: { exito, nc } }).body
const franjas = (h: string): number => (h.match(/role="status"/g) ?? []).length
const texto = (h: string): string => h.replace(/<!--[^>]*-->|<[^>]*>/g, '').replace(/\s+/g, ' ').trim()

describe('franja de lo hecho en Ventas', () => {
  it('la devolución y su nota de crédito van juntas', () => {
    const h = html('Devolución registrada por $6.700.', 'Se pidió la nota de crédito por $6.700')
    expect(franjas(h)).toBe(1)
    expect(texto(h)).toBe('Devolución registrada por $6.700. Se pidió la nota de crédito por $6.700.')
    expect(h).toContain('data-testid="resumen-nc"')
  })

  it('cada una sola también sale, y sin nada no hay franja', () => {
    expect(texto(html('Reimpresión del ticket Nº 4 enviada.', null))).toBe('Reimpresión del ticket Nº 4 enviada.')
    expect(texto(html(null, 'Se pidió la nota de crédito por $100'))).toBe('Se pidió la nota de crédito por $100.')
    expect(franjas(html(null, null))).toBe(0)
  })
})
