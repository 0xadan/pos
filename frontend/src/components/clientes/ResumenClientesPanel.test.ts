// Propuesta 0161, punto 25: la tarjeta dice «Vencidos hoy» y no repite el botón del filtro.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import ResumenClientesPanel from './ResumenClientesPanel.svelte'

describe('Clientes: la tarjeta de vencidos', () => {
  it('«Vencidos hoy», sin «Ver deudores»', () => {
    const h = render(ResumenClientesPanel, { props: { activos: [] } }).body
    expect(h).toContain('Vencidos hoy')
    expect(h).not.toContain('Para hacer hoy')
    expect(h).not.toContain('Ver deudores')
  })
})
