// T-DIS-02 F4 ronda 1: la X por fila espera el envío en vuelo y avisa si la fila sigue. RF-01, ADR 0028.
import { describe, expect, it } from 'vitest'
import { MAX_SUPR_POR_FILA, quitarFilaCompleta, TOPE_ESPERA_ENVIO_MS, type DepsQuitarFila } from './quitarFila'

function armar(unidades: number, extra: Partial<DepsQuitarFila> = {}) {
  const s = { unidades, enviando: false, error: false, llamadas: 0, pausas: 0 }
  const deps: DepsQuitarFila = {
    sigueFila: () => s.unidades > 0,
    seleccionada: () => true,
    modalAbierto: () => false,
    enviando: () => s.enviando,
    hayError: () => s.error,
    suprimir: async () => {
      s.llamadas++
      if (!s.enviando) s.unidades--
    },
    pausa: async () => {
      s.pausas++
    },
    ...extra,
  }
  return { s, deps }
}

describe('quitarFilaCompleta', () => {
  it('repite hasta que la fila desaparece', async () => {
    const { s, deps } = armar(3)
    expect(await quitarFilaCompleta(deps)).toBe(true)
    expect(s.llamadas).toBe(3)
  })

  it('espera a que termine un envío en vuelo antes de suprimir', async () => {
    const { s, deps } = armar(2)
    s.enviando = true
    let n = 0
    deps.pausa = async () => {
      if (++n === 5) s.enviando = false
    }
    expect(await quitarFilaCompleta(deps)).toBe(true)
    expect(n).toBe(5)
    expect(s.llamadas).toBe(2)
  })

  it('con el envío trabado más allá del tope devuelve false sin suprimir', async () => {
    const { s, deps } = armar(2)
    s.enviando = true
    expect(await quitarFilaCompleta(deps)).toBe(false)
    expect(s.llamadas).toBe(0)
    expect(s.pausas).toBe(TOPE_ESPERA_ENVIO_MS / 10)
  })

  it('con error del backend corta y devuelve false', async () => {
    const { s, deps } = armar(5)
    deps.suprimir = async () => {
      s.llamadas++
      s.error = true
    }
    expect(await quitarFilaCompleta(deps)).toBe(false)
    expect(s.llamadas).toBe(1)
  })

  it('al superar el tope de vueltas con la fila viva devuelve false', async () => {
    const { s, deps } = armar(MAX_SUPR_POR_FILA + 50)
    expect(await quitarFilaCompleta(deps)).toBe(false)
    expect(s.llamadas).toBe(MAX_SUPR_POR_FILA)
  })

  it('si la selección se movió durante el bucle corta sin suprimir otra fila', async () => {
    const { s, deps } = armar(5)
    let sel = true
    deps.seleccionada = () => sel
    const base = deps.suprimir
    deps.suprimir = async () => {
      await base()
      sel = false
    }
    expect(await quitarFilaCompleta(deps)).toBe(false)
    expect(s.llamadas).toBe(1)
  })

  it('si se abrió un modal durante el bucle corta', async () => {
    const { s, deps } = armar(5)
    let modal = false
    deps.modalAbierto = () => modal
    const base = deps.suprimir
    deps.suprimir = async () => {
      await base()
      modal = true
    }
    expect(await quitarFilaCompleta(deps)).toBe(false)
    expect(s.llamadas).toBe(1)
  })

  it('si una vuelta no cambió la venta corta en vez de girar hasta el tope', async () => {
    const { s, deps } = armar(5)
    deps.suprimir = async () => {
      s.llamadas++
    }
    deps.cambio = () => 'igual'
    expect(await quitarFilaCompleta(deps)).toBe(false)
    expect(s.llamadas).toBe(1)
    expect(MAX_SUPR_POR_FILA).toBeGreaterThan(1)
  })
})
