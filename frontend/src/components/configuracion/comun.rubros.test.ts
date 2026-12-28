// Auditoría 2026-12-26: si no cargan los rubros, la ficha de la cuenta lo dice.
import { describe, expect, it } from 'vitest'
import { leerRubros } from './comun'

describe('rubros de la cuenta', () => {
  it('devuelve la lista', async () => {
    expect(await leerRubros(async () => [{ id: 1, nombre: 'Almacén' }])).toEqual({ lista: [{ id: 1, nombre: 'Almacén' }], error: '' })
  })
  it('si falla, lista vacía y un mensaje', async () => {
    expect(await leerRubros(() => Promise.reject(new Error('x')))).toEqual({ lista: [], error: 'No se pudieron cargar los rubros.' })
  })
})
