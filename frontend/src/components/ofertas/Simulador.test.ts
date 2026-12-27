// U-096: «¿Conviene?» dice lo que de verdad falta, no «Poné el precio» con el precio ya puesto.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import Simulador from './Simulador.svelte'

const dibujar = (extra: Record<string, unknown>) =>
  render(Simulador, { props: { evaluacion: null, tipo: 'PRECIO', ...extra } as never }).body.replace(/<!--[\s\S]*?-->/g, '')

describe('Simulador sin evaluación', () => {
  it('nombra lo que falta', () => {
    const h = dibujar({ falta: ['el título', 'la fecha «Hasta»'] })
    expect(h).toContain('Para ver cuánto ganás, completá el título y la fecha «Hasta».')
    expect(h).not.toContain('Poné el precio')
  })
  it('con todo puesto muestra lo que contestó el servidor o que está calculando', () => {
    expect(dibujar({ falta: [], errorSimular: 'Esa fecha no vale.' })).toContain('Esa fecha no vale.')
    expect(dibujar({ falta: [], calculando: true })).toContain('Calculando…')
    expect(dibujar({ falta: [] })).toContain('No hay datos para calcular.')
  })
})
