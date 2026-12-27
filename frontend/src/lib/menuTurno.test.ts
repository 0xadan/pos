// RF-20 (auditoría 2026-12-26, U-089): sin turno, «Abrir turno» también está en «Caja y turno».
import { describe, expect, it } from 'vitest'
import { itemsAbrirTurno, itemsVentasHechas } from './menuTurno'

describe('itemsAbrirTurno', () => {
  it('sin turno ofrece abrirlo, con su tecla', () => {
    let abrio = 0
    const items = itemsAbrirTurno('sin_turno', 'F', () => abrio++)
    expect(items.map((i) => [i.id, i.texto, i.tecla])).toEqual([['abrir-turno', 'Abrir turno', 'F']])
    items[0].onElegir?.()
    expect(abrio).toBe(1)
  })
  it.each(['abierto', 'cargando', 'error'] as const)('con la caja %s no aparece', (carga) => {
    expect(itemsAbrirTurno(carga, 'F', () => {})).toEqual([])
  })
})

// RF-33, RF-47 (propuesta 0161-6): ver y devolver abren la misma ventana: una sola entrada.
describe('itemsVentasHechas', () => {
  it('«Ventas y devoluciones» y la reimpresión', () => {
    const hechos: string[] = []
    const items = itemsVentasHechas(() => hechos.push('ventas'), () => hechos.push('reimprimir'))
    expect(items.map((i) => [i.id, i.texto])).toEqual([['consultar-ventas', 'Ventas y devoluciones'], ['reimprimir-ultimo', 'Reimprimir el último ticket']])
    items.forEach((i) => i.onElegir?.())
    expect(hechos).toEqual(['ventas', 'reimprimir'])
  })
})
