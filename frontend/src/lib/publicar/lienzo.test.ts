// T-AND3-03 (RF-57, CP-27): el navegador arma el PNG en sus ratos libres y a veces no llega. «Compartir» no puede quedar apagado.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { aPng } from './lienzo'

const lienzo = (toBlob: (listo: (b: Blob | null) => void) => void, toDataURL = vi.fn(() => `data:image/png;base64,${btoa('\x89PNG\xff')}`)) => ({ canvas: { toBlob, toDataURL } as unknown as HTMLCanvasElement, toDataURL })

describe('aPng', () => {
  beforeEach(() => void vi.useFakeTimers())
  afterEach(() => void vi.useRealTimers())

  it('si el navegador contesta, usa lo suyo', async () => {
    const b = new Blob(['x'], { type: 'image/png' })
    const { canvas, toDataURL } = lienzo((listo) => listo(b))
    expect(await aPng(canvas)).toBe(b)
    await vi.runAllTimersAsync()
    expect(toDataURL).not.toHaveBeenCalled()
  })
  it('si no contesta, la saca en el momento, con los mismos bytes', async () => {
    const { canvas } = lienzo(() => {})
    const p = aPng(canvas)
    await vi.advanceTimersByTimeAsync(1_500)
    const b = (await p)!
    expect(b.type).toBe('image/png')
    expect([...new Uint8Array(await b.arrayBuffer())]).toEqual([0x89, 0x50, 0x4e, 0x47, 0xff])
  })
  it('si tampoco se puede en el momento, avisa con null', async () => {
    const { canvas } = lienzo(() => {}, vi.fn(() => { throw new Error('no se puede') }))
    const p = aPng(canvas)
    await vi.advanceTimersByTimeAsync(1_500)
    expect(await p).toBeNull()
  })
})
