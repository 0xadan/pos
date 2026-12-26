// RF-36, propuesta 0143: las fechas que se ponen al cargar una compra van a la ficha de cada producto.
import { describe, expect, it, vi } from 'vitest'
import { guardarVencimientos, vencePrimero } from './vencimientosCompra'

const L = (productoId: number, nombre: string) => ({ productoId, nombre, venceEl: '2027-01-20' })

describe('guardarVencimientos', () => {
  it('manda una por producto y no avisa nada si salieron todas', async () => {
    const guardar = vi.fn(async () => {})
    expect(await guardarVencimientos([L(1, 'Leche'), L(2, 'Yogur')], guardar)).toBeNull()
    expect(guardar.mock.calls).toEqual([[1, '2027-01-20'], [2, '2027-01-20']])
  })
  it('si falla una sigue con las otras y dice cuál faltó', async () => {
    const guardar = vi.fn(async (id: number) => {
      if (id === 1) throw new Error('x')
    })
    expect(await guardarVencimientos([L(1, 'Leche'), L(2, 'Yogur')], guardar)).toBe('No se guardó el vencimiento de Leche. Ponelo en Productos.')
    expect(guardar).toHaveBeenCalledTimes(2)
  })
})

describe('vencePrimero', () => {
  const HOY = '2026-12-26'
  it('la anterior que todavía rige se ofrece', () => expect(vencePrimero('2026-12-30', '2027-01-20', HOY)).toBe('2026-12-30'))
  it('vencida, posterior, igual o sin fecha: nada que preguntar', () => {
    expect(vencePrimero('2026-12-25', '2027-01-20', HOY)).toBeNull()
    expect(vencePrimero('2027-02-01', '2027-01-20', HOY)).toBeNull()
    expect(vencePrimero('2027-01-20', '2027-01-20', HOY)).toBeNull()
    expect(vencePrimero(null, '2027-01-20', HOY)).toBeNull()
    expect(vencePrimero('2026-12-30', '', HOY)).toBeNull()
  })
})
