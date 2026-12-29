import { describe, expect, it, vi } from 'vitest'
import { costoFinalCentavos, crearPrecioDesdeMargen, margenDesdeTexto, margenPb } from './productoRapidoCuenta'

describe('productoRapidoCuenta', () => {
  it('costo final: incluido no cambia; con IVA suma y redondea al centavo', () => {
    expect(costoFinalCentavos(130_000, 0)).toBe(130_000)
    expect(costoFinalCentavos(130_000, 2100)).toBe(157_300)
    expect(costoFinalCentavos(1_001, 1050)).toBe(1_106)
  })
  it('margen sobre el costo final (lienzo: $1.950 sobre $1.300 = 50 %)', () => {
    expect(margenPb(195_000, 130_000)).toBe(5_000)
    expect(margenPb(195_000, 0)).toBeNull()
  })
  it('RF-40, L6: sin precio no hay margen (mostraba «-100»)', () => {
    expect(margenPb(0, 130_000)).toBeNull()
    expect(margenPb(0, 130_000, 10)).toBeNull()
  })
  it('margen real con un decimal', () => {
    expect(margenPb(112_500, 100_000, 10)).toBe(1_250)
    expect(margenPb(112_500, 100_000)).toBe(1_300) // sin decimales, al % entero
  })
  it('el texto del margen conserva la coma y un decimal; el punto vale como coma', () => {
    expect(margenDesdeTexto('12,')).toBe('12,')
    expect(margenDesdeTexto('12,5')).toBe('12,5')
    expect(margenDesdeTexto('12.5')).toBe('12,5')
    expect(margenDesdeTexto('12,57')).toBe('12,5')
    expect(margenDesdeTexto(',5')).toBe('0,5')
    expect(margenDesdeTexto('35 %')).toBe('35')
    expect(margenDesdeTexto('12345')).toBe('1234')
    expect(margenDesdeTexto('')).toBe('')
  })
})

// RF-40: el precio desde el margen lo calcula el backend (múltiplo de redondeo y piso en el costo), como en la ficha.
describe('crearPrecioDesdeMargen', () => {
  const sugerido = (precioCentavos: number) => ({ precioCentavos, margenPb: 1_250, multiploCentavos: 1_000 })
  function armar(precioSugerido: (c: number, cat: number | null, pb?: number | null) => Promise<ReturnType<typeof sugerido>>) {
    const poner = vi.fn<(c: number) => void>()
    const fallar = vi.fn<(m: string) => void>()
    return { poner, fallar, c: crearPrecioDesdeMargen({ precioSugerido, poner, fallar }) }
  }

  it('costo $900 y 12,5 %: pone lo que dice el backend ($1.010), no el redondeo al peso', async () => {
    const api = vi.fn(async () => sugerido(101_000))
    const { c, poner } = armar(api)
    c.calcular(90_000, 1_250, 4)
    await c.terminar()
    expect(api).toHaveBeenCalledWith(90_000, 4, 1_250)
    expect(poner).toHaveBeenCalledWith(101_000)
  })

  it('una respuesta vieja o anterior a un precio escrito a mano no pisa nada', async () => {
    const resolver: Array<(v: ReturnType<typeof sugerido>) => void> = []
    const { c, poner } = armar(() => new Promise((r) => resolver.push(r)))
    c.calcular(90_000, 100, null)
    c.calcular(90_000, 1_250, null)
    resolver[1](sugerido(101_000))
    resolver[0](sugerido(91_000))
    await c.terminar()
    expect(poner.mock.calls).toEqual([[101_000]])
    c.calcular(90_000, 1_300, null)
    c.descartar()
    resolver[2](sugerido(102_000))
    await c.terminar()
    expect(poner).toHaveBeenCalledTimes(1)
  })

  it('sin margen o sin costo no pide; si falla, avisa', async () => {
    const api = vi.fn(async () => Promise.reject(new Error('no')))
    const { c, poner, fallar } = armar(api)
    c.calcular(0, 1_250, null)
    c.calcular(90_000, null, null)
    expect(api).not.toHaveBeenCalled()
    c.calcular(90_000, 1_250, null)
    await c.terminar()
    expect(poner).not.toHaveBeenCalled()
    expect(fallar).toHaveBeenCalledWith('Algo falló. Probá de nuevo.')
  })
})
