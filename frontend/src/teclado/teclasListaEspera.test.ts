// RN-15, RF-02, CP-98 (propuesta 0138): en «Tickets en espera» un número suelto retoma; una lectura del lector, nunca.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DEMORA_NUMERO_MS, crearTeclasListaEspera } from './teclasListaEspera'

const t = (key: string, timeStamp: number, extra = {}) => ({ key, timeStamp, altKey: false, ctrlKey: false, metaKey: false, repeat: false, ...extra })

describe('teclas de la lista de espera', () => {
  beforeEach(() => void vi.useFakeTimers())
  afterEach(() => void vi.useRealTimers())

  function armar(umbralMs = 50) {
    const teclas = crearTeclasListaEspera(() => umbralMs)
    const retomar = vi.fn()
    /** Como la caja: mira la tecla y, si es un número, lo anota. Devuelve true si la tecla se traga. */
    const tecla = (key: string, ms: number): boolean => {
      if (teclas.tragar(t(key, ms))) return true
      if (/^[1-9]$/.test(key)) teclas.numero(() => retomar(key))
      return false
    }
    return { tecla, retomar }
  }

  it('un número solo retoma después de la demora', () => {
    const { tecla, retomar } = armar()
    tecla('2', 1000)
    expect(retomar).not.toHaveBeenCalled()
    vi.advanceTimersByTime(DEMORA_NUMERO_MS)
    expect(retomar).toHaveBeenCalledExactlyOnceWith('2')
  })

  it('una lectura, larga o corta, no retoma y su Enter se traga', () => {
    for (const codigo of ['7790895000997', '101', '12', '5']) {
      const { tecla, retomar } = armar()
      let ms = 1000
      // La caja no anota como número las teclas de una ráfaga (accionCaja); acá, el peor caso: las anota todas.
      for (const c of codigo) tecla(c, (ms += 5))
      expect(tecla('Enter', ms + 5), codigo).toBe(true)
      vi.advanceTimersByTime(1000)
      expect(retomar, codigo).not.toHaveBeenCalled()
    }
  })

  it('con un umbral configurado más largo, el número espera más que la próxima tecla del lector', () => {
    for (const [umbral, paso] of [[200, 190], [500, 490]]) {
      const { tecla, retomar } = armar(umbral)
      let ms = 1000
      for (const c of '101') {
        tecla(c, (ms += paso))
        vi.advanceTimersByTime(paso)
      }
      expect(tecla('Enter', ms + paso), String(umbral)).toBe(true)
      vi.advanceTimersByTime(2000)
      expect(retomar, String(umbral)).not.toHaveBeenCalled()
      // A mano, el número suelto sigue retomando.
      tecla('2', 9000)
      vi.advanceTimersByTime(1000)
      expect(retomar).toHaveBeenCalledExactlyOnceWith('2')
    }
  })

  it('Enter a mano sin nada antes, o un rato después de otra tecla, actúa', () => {
    const { tecla } = armar()
    expect(tecla('Enter', 1000)).toBe(false)
    tecla('x', 2000)
    expect(tecla('Enter', 2090)).toBe(false)
  })

  it('número y Enter a mano: vale el número y el Enter no guarda ni retoma otro', () => {
    const { tecla, retomar } = armar()
    tecla('1', 1000)
    expect(tecla('Enter', 1100)).toBe(true)
    vi.advanceTimersByTime(DEMORA_NUMERO_MS)
    expect(retomar).toHaveBeenCalledExactlyOnceWith('1')
  })

  it('otra tecla (Esc, flecha) cancela el número pendiente', () => {
    const { tecla, retomar } = armar()
    tecla('1', 1000)
    expect(tecla('Escape', 1060)).toBe(false)
    vi.advanceTimersByTime(1000)
    expect(retomar).not.toHaveBeenCalled()
  })
})
