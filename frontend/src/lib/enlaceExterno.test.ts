// Enlaces que salen de la ventana de la caja (ADR 0001, I34). RF-44 RF-55 RF-57 RF-90
import { describe, expect, it, vi, type Mock } from 'vitest'
import { EVENTO_ENLACE, abrirEnVentanaPOS, seAbrioEnlace } from './enlaceExterno'

type Destino = EventTarget & { POS_VENTANA?: boolean; open: Mock<(url: string, destino: string) => unknown> }
function ventana(pos: boolean): Destino {
  return Object.assign(new EventTarget(), { open: vi.fn((): unknown => null), ...(pos ? { POS_VENTANA: true } : {}) })
}
const responder = (v: Destino, abierto: boolean) => v.dispatchEvent(new CustomEvent(EVENTO_ENLACE, { detail: { abierto } }))

describe('seAbrioEnlace', () => {
  it('en un navegador lo abre el propio navegador: siempre sí', async () => {
    expect(await seAbrioEnlace(ventana(false))).toBe(true)
  })
  it('en la ventana de la caja espera lo que contesta la ventana', async () => {
    for (const abierto of [true, false]) {
      const v = ventana(true)
      const r = seAbrioEnlace(v)
      responder(v, abierto)
      expect(await r).toBe(abierto)
    }
  })
  it('si la ventana no contesta es que no se abrió, y avisa', async () => {
    vi.useFakeTimers()
    try {
      const v = ventana(true)
      const avisos: unknown[] = []
      v.addEventListener(EVENTO_ENLACE, (e) => avisos.push((e as CustomEvent).detail))
      const r = seAbrioEnlace(v)
      await vi.advanceTimersByTimeAsync(10_000)
      expect(await r).toBe(false)
      expect(avisos).toEqual([{ abierto: false }])
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('abrirEnVentanaPOS', () => {
  it('pide la dirección ya conocida, nunca una ventana en blanco', async () => {
    const v = ventana(true)
    const r = abrirEnVentanaPOS('https://wa.me/549?text=x', v)
    expect(v.open).toHaveBeenCalledExactlyOnceWith('https://wa.me/549?text=x', '_blank')
    responder(v, true)
    expect(await r).toBe(true)
  })
  it('en un navegador no abre otra pestaña', async () => {
    const v = ventana(false)
    expect(await abrirEnVentanaPOS('https://wa.me/549', v)).toBe(false)
    expect(v.open).not.toHaveBeenCalled()
  })
})
