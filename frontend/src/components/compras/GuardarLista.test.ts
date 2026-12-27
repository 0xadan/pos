// U-092: «Guardar 0 cotizaciones» apagado dice qué falta. La revisión vive en el estado de la pantalla (sin DOM): se
// prueba la regla y que la pantalla la muestre.
import { describe, expect, it } from 'vitest'
import { motivoSinCotizaciones } from '../../lib/listaVista'
import subirLista from './SubirLista.svelte?raw'

describe('motivo de «Guardar 0 cotizaciones»', () => {
  it('sin filas tildadas dice qué hacer; con alguna, nada', () => {
    expect(motivoSinCotizaciones(0)).toBe('Tildá las que querés guardar.')
    expect(motivoSinCotizaciones(2)).toBeNull()
  })
  it('la pantalla lo muestra al lado del botón', () => {
    expect(subirLista).toContain('data-testid="guardar-lista-motivo"')
  })
})
