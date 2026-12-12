// T-PC3-08, 7.4 RN-19 CP-10: sondeo del store de facturación pendiente (cada 60 s, un solo timer, errores y respuestas viejas).
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { ClientePendientes, Pendientes } from '../lib/pendientesApi'
import { crearFacturacionPendiente, INTERVALO_MS } from './facturacionPendiente.svelte'

const datos = (alertas: number): Pendientes => ({ alertas, comprobantes: [], eventos: [], omitidos: [] })

function cliente(listar: ClientePendientes['listar']): ClientePendientes {
  return { listar } as unknown as ClientePendientes
}

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

describe('facturacionPendiente', () => {
  it('observa: carga ya y vuelve a consultar cada 60 s; al dejar de observar para', async () => {
    const listar = vi.fn(async () => datos(1))
    const f = crearFacturacionPendiente(cliente(listar))
    const parar = f.observar()
    await vi.advanceTimersByTimeAsync(0)
    expect(listar).toHaveBeenCalledTimes(1)
    expect(f.estado.datos?.alertas).toBe(1)
    await vi.advanceTimersByTimeAsync(INTERVALO_MS)
    expect(listar).toHaveBeenCalledTimes(2)
    parar()
    await vi.advanceTimersByTimeAsync(INTERVALO_MS * 3)
    expect(listar).toHaveBeenCalledTimes(2)
  })

  it('con dos observadores hay un solo timer y para al salir el último', async () => {
    const listar = vi.fn(async () => datos(0))
    const f = crearFacturacionPendiente(cliente(listar))
    const p1 = f.observar()
    const p2 = f.observar()
    await vi.advanceTimersByTimeAsync(0)
    expect(listar).toHaveBeenCalledTimes(1)
    expect(vi.getTimerCount()).toBe(1)
    await vi.advanceTimersByTimeAsync(INTERVALO_MS)
    expect(listar).toHaveBeenCalledTimes(2)
    p1()
    p1() // idempotente
    expect(vi.getTimerCount()).toBe(1)
    p2()
    expect(vi.getTimerCount()).toBe(0)
  })

  it('un error conserva los datos anteriores y deja el mensaje', async () => {
    const listar = vi
      .fn<ClientePendientes['listar']>()
      .mockResolvedValueOnce(datos(2))
      .mockRejectedValueOnce(new ErrorApi('sin_conexion', 'x', 0))
    const f = crearFacturacionPendiente(cliente(listar))
    await f.cargar()
    expect(f.estado.error).toBeNull()
    await f.cargar()
    expect(f.estado.datos?.alertas).toBe(2)
    expect(f.estado.error).not.toBeNull()
    expect(f.estado.cargando).toBe(false)
  })

  it('una respuesta vieja se descarta', async () => {
    const pend: Array<(d: Pendientes) => void> = []
    const listar = vi.fn(() => new Promise<Pendientes>((r) => pend.push(r)))
    const f = crearFacturacionPendiente(cliente(listar))
    const a = f.cargar()
    const b = f.cargar()
    pend[1](datos(5))
    await b
    pend[0](datos(1))
    await a
    expect(f.estado.datos?.alertas).toBe(5)
    expect(f.estado.cargando).toBe(false)
  })
})
