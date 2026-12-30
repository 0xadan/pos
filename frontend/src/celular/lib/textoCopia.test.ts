// T-AND2-01, RF-24: la franja dice siempre si hay conexión y de cuándo son los datos; con más de 24 h, avisa.
import { describe, expect, it } from 'vitest'
import { precioDeCopia, textoFranja } from './textoCopia'

const AHORA = new Date('2026-12-30T13:24:00Z') // 10:24 en Buenos Aires
const hace = (min: number) => new Date(AHORA.getTime() - min * 60_000)

describe('franja', () => {
  it.each([
    ['conectado', null, 'bien', 'Conectado con el local'],
    ['sin_red', null, 'sin_red', 'Sin conexión con el local'],
    ['conectado', hace(0), 'bien', 'Al día · datos de recién'],
    ['conectado', hace(2), 'bien', 'Al día · datos de hace 2 min'],
    ['conectado', hace(134), 'bien', 'Conectado · datos de hoy 08:10'],
    ['sin_red', hace(134), 'sin_red', 'Sin conexión · datos de hoy 08:10'],
    ['sin_red', hace(24 * 60), 'sin_red', 'Sin conexión · datos de ayer 10:24'],
    ['sin_red', hace(24 * 60 + 1), 'aten', 'Sin conexión. Datos de ayer 10:23: los precios pueden haber cambiado.'],
    ['conectado', hace(24 * 60 + 1), 'aten', 'Conectado. Los datos guardados son de ayer 10:23.'],
    ['sin_red', hace(8 * 24 * 60), 'aten', 'Sin conexión. Datos del 22/12 10:24: los precios pueden haber cambiado.'],
  ] as const)('%s con copia de %s', (estado, copia, tono, texto) => {
    expect(textoFranja(estado, copia, AHORA)).toEqual({ tono, texto })
  })
  it('vendiendo sin sistema habla de los precios', () => {
    expect(textoFranja('sin_red', hace(134), AHORA, 'precios').texto).toBe('Sin conexión · precios de hoy 08:10')
    expect(textoFranja('sin_red', hace(24 * 60 + 1), AHORA, 'precios')).toEqual({ tono: 'aten', texto: 'Sin conexión. Precios de ayer 10:23: pueden haber cambiado.' })
  })
  it('el precio dice de qué copia es', () => {
    expect(precioDeCopia(hace(134), AHORA)).toBe('Precio de la copia de hoy 08:10')
  })
})
