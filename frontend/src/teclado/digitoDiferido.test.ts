// RN-15: un dígito sobre las cuotas espera a saber que no es del lector.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { crearDigitoDiferido } from './digitoDiferido'

const tecla = (key: string) => ({ key, altKey: false, ctrlKey: false, metaKey: false, preventDefault: vi.fn() }) as unknown as KeyboardEvent

function armar() {
  const hacer = vi.fn()
  const rafaga = new Set<KeyboardEvent>()
  const d = crearDigitoDiferido({ umbralMs: () => 50, esDeRafaga: (ev) => rafaga.has(ev), hacer })
  const delLector = (key: string) => {
    const ev = tecla(key)
    rafaga.add(ev)
    return ev
  }
  return { d, hacer, delLector }
}

beforeEach(() => void vi.useFakeTimers())
afterEach(() => void vi.useRealTimers())

describe('crearDigitoDiferido', () => {
  it('una ráfaga no usa ningún dígito, ni el primero', () => {
    const { d, hacer, delLector } = armar()
    d.alTeclear(tecla('7'))
    for (const c of '791234567890') d.alTeclear(delLector(c))
    vi.runAllTimers()
    expect(hacer).not.toHaveBeenCalled()
  })

  it('a mano usa los dígitos juntos después de la demora', () => {
    const { d, hacer } = armar()
    d.alTeclear(tecla('1'))
    vi.advanceTimersByTime(80)
    d.alTeclear(tecla('2'))
    expect(hacer).not.toHaveBeenCalled()
    vi.runAllTimers()
    expect(hacer.mock.calls).toEqual([['12']])
  })

  it('otra tecla a mano lo usa en el momento', () => {
    const { d, hacer } = armar()
    d.alTeclear(tecla('3'))
    d.alTeclear(tecla('Enter'))
    expect(hacer.mock.calls).toEqual([['3']])
  })

  it('cancelar lo descarta', () => {
    const { d, hacer } = armar()
    d.alTeclear(tecla('3'))
    d.cancelar()
    vi.runAllTimers()
    expect(hacer).not.toHaveBeenCalled()
  })
})
