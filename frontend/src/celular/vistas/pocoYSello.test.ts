// T-AND2-03 tanda 3, RF-18: «Queda poco» en Faltantes (lámina 04m §5).
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Faltantes from './Faltantes.svelte'

describe('Faltantes', () => {
  const f = [
    { productoId: 1, nombre: 'Aceite', detalle: 'Marta · hoy 09:40', nivel: 'ACABADO' as const },
    { productoId: 2, nombre: 'Yerba', detalle: 'Marta · hoy 09:12', nivel: 'POCO' as const },
    { productoId: 3, nombre: 'Queso', detalle: 'Lucas · ayer 19:55', nivel: 'ACABADO' as const },
  ]
  it('cada uno con su sello y cuántos hay de cada nivel', () => {
    const h = render(Faltantes, { props: { faltantes: f, franja: 'conectado' } }).body
    for (const t of ['Todos · 3', 'Se acabó · 2', 'Queda poco · 1']) expect(h).toContain(t)
    expect(h.match(/class="sello error/g)).toHaveLength(2)
    expect(h.match(/class="sello aten/g)).toHaveLength(1)
  })
  it('sin ninguno no hay filtro', () => {
    expect(render(Faltantes, { props: { faltantes: [], franja: 'conectado' } }).body).not.toContain('Queda poco')
  })
})
