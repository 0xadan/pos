// T-AND1-04, RF-99: un doble toque no pide dos veces y una respuesta tardía no pisa nada.
import { describe, expect, it, vi } from 'vitest'
import { crearUnoPorVez } from './unoPorVez'

const pendiente = <T>() => {
  let dar!: (v: T) => void
  const promesa = new Promise<T>((r) => (dar = r))
  return { promesa, dar }
}

describe('uno por vez', () => {
  it('el segundo toque no hace nada mientras el primero no volvió', async () => {
    const turno = crearUnoPorVez()
    const p = pendiente<number>()
    const pedir = vi.fn(() => p.promesa)
    const aplicar = vi.fn()
    const primero = turno.correr(pedir, aplicar, vi.fn())
    await turno.correr(pedir, aplicar, vi.fn())
    p.dar(1)
    await primero
    expect(pedir).toHaveBeenCalledTimes(1)
    expect(aplicar.mock.calls).toEqual([[1]])
    await turno.correr(async () => 2, aplicar, vi.fn())
    expect(aplicar).toHaveBeenLastCalledWith(2)
  })
  it('anulado, la respuesta que llega tarde se descarta', async () => {
    const turno = crearUnoPorVez()
    const p = pendiente<number>()
    const aplicar = vi.fn()
    const viejo = turno.correr(() => p.promesa, aplicar, vi.fn())
    turno.anular()
    p.dar(1)
    await viejo
    expect(aplicar).not.toHaveBeenCalled()
  })
  it('el error se avisa', async () => {
    const fallar = vi.fn()
    await crearUnoPorVez().correr(() => Promise.reject(new Error('x')), vi.fn(), fallar)
    expect(fallar).toHaveBeenCalled()
  })
})
