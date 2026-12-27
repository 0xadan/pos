// N-32 (RF-04, ADR 0132): si la configuración de la caja no se llegó a leer, se vuelve a pedir al abrir el cobro.
import { describe, expect, it, vi } from 'vitest'
import { crearLecturaPendiente } from './lecturaPendiente'

const tic = () => new Promise((r) => setTimeout(r, 0))

describe('crearLecturaPendiente', () => {
  it('si falló, reintenta; una vez leída, no', async () => {
    const leer = vi.fn<() => Promise<void>>().mockRejectedValueOnce(new Error('sin red')).mockResolvedValue()
    const l = crearLecturaPendiente(leer)
    l.leer()
    await tic()
    l.reintentarSiFalto()
    await tic()
    l.reintentarSiFalto()
    expect(leer).toHaveBeenCalledTimes(2)
  })
  it('con una lectura en vuelo no pide otra', () => {
    const leer = vi.fn(() => new Promise<void>(() => {}))
    const l = crearLecturaPendiente(leer)
    l.leer()
    l.reintentarSiFalto()
    expect(leer).toHaveBeenCalledTimes(1)
  })
})
