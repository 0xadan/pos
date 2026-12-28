// RF-55 (auditoría 2026-12-26, U-052): la factura de una venta sale por el outbox; la caja vuelve a preguntar un rato
// hasta que tenga número. Lo usan el resumen de un cobro digital y el de un cobro en efectivo con factura pedida.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { seguirFactura, type FacturaSeguida } from './seguirFactura'

const pendiente: FacturaSeguida = { tipoCbte: 11, estado: 'PendienteCAE', puntoVenta: 3, numero: null }
const lista = (f: Partial<FacturaSeguida>): FacturaSeguida[] => [{ ...pendiente, ...f }]

describe('seguirFactura', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('pregunta hasta que la factura deja de estar en trámite y avisa cada vez', async () => {
    const listar = vi.fn<(ventaId: number) => Promise<FacturaSeguida[]>>()
    listar.mockResolvedValueOnce([]).mockResolvedValueOnce(lista({})).mockResolvedValueOnce(lista({ estado: 'FacturadaCAE', numero: 45 }))
    const vistos: { estado: string | null; terminado: boolean }[] = []
    seguirFactura(listar, 7, (f, terminado) => vistos.push({ estado: f?.estado ?? null, terminado }))
    await vi.advanceTimersByTimeAsync(0)
    await vi.advanceTimersByTimeAsync(1500)
    await vi.advanceTimersByTimeAsync(1500)
    await vi.advanceTimersByTimeAsync(60_000)
    expect(listar).toHaveBeenCalledTimes(3)
    expect(listar).toHaveBeenCalledWith(7)
    expect(vistos).toEqual([
      { estado: null, terminado: false },
      { estado: 'PendienteCAE', terminado: false },
      { estado: 'FacturadaCAE', terminado: true },
    ])
  })

  it('deja de preguntar a los 8 intentos y lo dice', async () => {
    const listar = vi.fn(async () => lista({}))
    let ultimo = false
    seguirFactura(listar, 7, (_f, terminado) => (ultimo = terminado))
    await vi.advanceTimersByTimeAsync(60_000)
    expect(listar).toHaveBeenCalledTimes(8)
    expect(ultimo).toBe(true)
  })

  it('un error de red no corta: se vuelve a preguntar', async () => {
    const listar = vi.fn<(ventaId: number) => Promise<FacturaSeguida[]>>()
    listar.mockRejectedValueOnce(new Error('sin conexión')).mockResolvedValueOnce(lista({ estado: 'FacturadaCAE', numero: 45 }))
    const vistos: (string | null)[] = []
    seguirFactura(listar, 7, (f) => vistos.push(f?.estado ?? null))
    await vi.advanceTimersByTimeAsync(1500)
    expect(vistos).toEqual([null, 'FacturadaCAE'])
  })

  it('al soltarlo no pregunta más ni avisa', async () => {
    const listar = vi.fn(async () => lista({}))
    const alVer = vi.fn()
    const soltar = seguirFactura(listar, 7, alVer)
    await vi.advanceTimersByTimeAsync(0)
    soltar()
    await vi.advanceTimersByTimeAsync(60_000)
    expect(listar).toHaveBeenCalledTimes(1)
    expect(alVer).toHaveBeenCalledTimes(1)
  })
})
