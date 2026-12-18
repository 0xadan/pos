// T-PC5-06 tanda 1 (plan v2, 18): «Este mes» opcional y error del rango bajo los campos (dibujo RentabilidadFecha).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import PildorasPeriodo from './PildorasPeriodo.svelte'

const hoy = '2026-12-17'

describe('PildorasPeriodo', () => {
  it('por defecto: 3 píldoras y sin «Este mes»', () => {
    const h = render(PildorasPeriodo, { props: { id: 'x', desde: hoy, hasta: hoy, hoy } }).body
    expect(h.match(/role="radio"/g)).toHaveLength(3)
    expect(h).not.toContain('Este mes')
  })
  it('con conMes: 4 píldoras y «Este mes» elegida si el rango es el mes', () => {
    const h = render(PildorasPeriodo, { props: { id: 'x', desde: '2026-12-01', hasta: hoy, hoy, conMes: true } }).body
    expect(h.match(/role="radio"/g)).toHaveLength(4)
    expect(h).toContain('Este mes')
    expect(h).toMatch(/aria-checked="true"[^>]*data-testid="x-periodo-pildora-mes"|data-testid="x-periodo-pildora-mes"[^>]*aria-checked="true"/)
  })
  it('con error y el rango abierto: texto «✕ …» y aria-invalid en las dos fechas', () => {
    const h = render(PildorasPeriodo, {
      props: { id: 'x', desde: '2025-10-01', hasta: '2026-12-12', hoy, conMes: true, error: 'Elegí un período de hasta un año.' },
    }).body
    expect(h).toContain('✕ Elegí un período de hasta un año.')
    expect(h.match(/aria-invalid="true"/g)).toHaveLength(2)
    expect(h).toContain('aria-describedby="x-error"')
  })
  it('sin error no hay aria-invalid', () => {
    const h = render(PildorasPeriodo, { props: { id: 'x', desde: '2025-10-01', hasta: '2026-12-12', hoy } }).body
    expect(h).not.toContain('aria-invalid="true"')
  })
})
