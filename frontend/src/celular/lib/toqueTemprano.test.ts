// T-AND1-02 (C1): tocar dos veces «Cobrar» o «Cobrar de nuevo» no cobra en efectivo sin elegir medio.
import { readFileSync } from 'node:fs'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { sinToqueTemprano } from './toqueTemprano'

beforeEach(() => void vi.useFakeTimers())
afterEach(() => void vi.useRealTimers())

describe('doble toque', () => {
  it('el segundo toque no llega; pasados 400 ms el botón responde', () => {
    const boton = { style: { pointerEvents: '' } }
    let cobros = 0
    const tocar = () => {
      if (boton.style.pointerEvents !== 'none') cobros++
    }
    sinToqueTemprano(boton) // el primer toque trajo esta pantalla
    tocar()
    vi.advanceTimersByTime(399)
    tocar()
    expect(cobros).toBe(0)
    vi.advanceTimersByTime(1)
    tocar()
    expect(cobros).toBe(1)
  })

  it.each(['Cobrar', 'CobrarDeuda'])('%s.svelte lo usa en su botón de cobrar', (vista) => {
    const fuente = readFileSync(new URL(`../vistas/${vista}.svelte`, import.meta.url), 'utf8')
    expect(fuente).toContain('use:sinToqueTemprano')
  })
})
