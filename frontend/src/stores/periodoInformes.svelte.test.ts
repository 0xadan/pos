// Informes: el período elegido pasa de una pestaña a otra; sin elección, cada informe usa el suyo por defecto.
import { describe, expect, it } from 'vitest'
import { crearPeriodoInformes } from './periodoInformes.svelte'

describe('período compartido de Informes', () => {
  it('arranca sin período (cada informe usa el suyo) y recuerda el último completo', () => {
    const p = crearPeriodoInformes()
    expect(p.periodo).toBeNull()
    p.guardar('2026-12-01', '2026-12-15')
    expect(p.periodo).toEqual({ desde: '2026-12-01', hasta: '2026-12-15' })
  })
  it('una fecha a medio escribir no pisa el período guardado', () => {
    const p = crearPeriodoInformes()
    p.guardar('2026-12-01', '2026-12-15')
    p.guardar('', '2026-12-20')
    expect(p.periodo).toEqual({ desde: '2026-12-01', hasta: '2026-12-15' })
  })
  it('un período invertido no se recuerda', () => {
    const p = crearPeriodoInformes()
    p.guardar('2026-12-20', '2026-12-01')
    expect(p.periodo).toBeNull()
  })
  it('limpiar vuelve a los períodos por defecto', () => {
    const p = crearPeriodoInformes()
    p.guardar('2026-12-01', '2026-12-15')
    p.limpiar()
    expect(p.periodo).toBeNull()
  })
})
