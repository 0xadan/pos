// RF-80 (HU-12): «Facturar ›» desde Conciliación pide un cobro que puede quedar fuera de los últimos 200: la lista se
// vuelve a pedir una vez con el tope más alto del backend (no hay pedido por id) y recién entonces se avisa.
import { describe, expect, it, vi } from 'vitest'
import type { ReproductorAudio } from '../lib/audio'
import type { ClienteCobrosRecibidos, CobroRecibido } from '../lib/cobrosRecibidos'
import { crearEstadoCobrosRecibidos } from './cobrosRecibidos.svelte'

const audio = { ok: vi.fn(), error: vi.fn() } as unknown as ReproductorAudio

const COBRO: CobroRecibido = {
  id: 7,
  cuentaCobroId: 1,
  cuentaNombre: 'Cuenta Mostrador',
  operacionId: '123456',
  montoCentavos: 125_050,
  fechaPago: '2026-12-18T15:30:00Z',
  tipo: 'TRANSFERENCIA_CVU',
  estado: 'Recibido',
  pagoId: null,
  ventaNumeroTicket: null,
  e2eFin: null,
}

function cliente(listar: ClienteCobrosRecibidos['listar']): ClienteCobrosRecibidos {
  return { listar } as unknown as ClienteCobrosRecibidos
}

describe('cobrosRecibidos: lista ampliada', () => {
  it('pide 200 y, al ampliar, 500; «cargado» marca la primera lectura buena', async () => {
    const listar = vi.fn(async () => ({ cobros: [], cuentas: [] }))
    const s = crearEstadoCobrosRecibidos(cliente(listar), audio)
    expect(s.estado.cargado).toBe(false)
    await s.cargar()
    expect(listar).toHaveBeenLastCalledWith({ limite: 200 })
    expect(s.estado.cargado).toBe(true)
    expect(s.estado.ampliado).toBe(false)
    await s.ampliar()
    expect(listar).toHaveBeenLastCalledWith({ limite: 500 })
    expect(s.estado.ampliado).toBe(true)
  })

  it('ampliar es de una sola vez, y las recargas siguientes conservan el tope alto', async () => {
    const listar = vi.fn(async () => ({ cobros: [], cuentas: [] }))
    const s = crearEstadoCobrosRecibidos(cliente(listar), audio)
    await s.ampliar()
    await s.ampliar()
    expect(listar).toHaveBeenCalledTimes(1)
    await s.cargar()
    expect(listar).toHaveBeenLastCalledWith({ limite: 500 })
  })

  it('un fallo no marca «cargado»; limpiar vuelve a 200', async () => {
    const listar = vi.fn().mockRejectedValueOnce(new Error('x')).mockResolvedValue({ cobros: [], cuentas: [] })
    const s = crearEstadoCobrosRecibidos(cliente(listar), audio)
    await s.cargar()
    expect(s.estado.cargado).toBe(false)
    await s.ampliar()
    expect(s.estado.cargado).toBe(true)
    s.limpiar()
    expect(s.estado.cargado).toBe(false)
    expect(s.estado.ampliado).toBe(false)
    await s.cargar()
    expect(listar).toHaveBeenLastCalledWith({ limite: 200 })
  })
})

// RF-81: «Facturar» solo deja el pedido; el worker cambia el cobro después. Mientras tanto la fila va sin botones.
describe('cobrosRecibidos: seguirFactura', () => {
  const con = (estado: CobroRecibido['estado']) => ({ cobros: [{ ...COBRO, estado }], cuentas: [] })

  it('marca el cobro y relee hasta que el worker lo toma', async () => {
    vi.useFakeTimers()
    try {
      const listar = vi.fn().mockResolvedValueOnce(con('Recibido')).mockResolvedValueOnce(con('Recibido')).mockResolvedValue(con('AFacturar'))
      const s = crearEstadoCobrosRecibidos(cliente(listar), audio)
      await s.cargar()
      s.seguirFactura(COBRO.id)
      expect(s.estado.pedidas).toEqual([COBRO.id])
      await vi.advanceTimersByTimeAsync(1_500)
      expect(s.estado.pedidas).toEqual([COBRO.id])
      await vi.advanceTimersByTimeAsync(1_500)
      expect(s.estado.pedidas).toEqual([])
      await vi.advanceTimersByTimeAsync(10_000)
      expect(listar).toHaveBeenCalledTimes(3)
    } finally {
      vi.useRealTimers()
    }
  })

  it('si nadie lo toma, a los 30 s vuelve el botón y deja de consultar', async () => {
    vi.useFakeTimers()
    try {
      const listar = vi.fn().mockResolvedValue(con('Recibido'))
      const s = crearEstadoCobrosRecibidos(cliente(listar), audio)
      await s.cargar()
      s.seguirFactura(COBRO.id)
      await vi.advanceTimersByTimeAsync(31_000)
      expect(s.estado.pedidas).toEqual([])
      const n = listar.mock.calls.length
      await vi.advanceTimersByTimeAsync(10_000)
      expect(listar).toHaveBeenCalledTimes(n)
    } finally {
      vi.useRealTimers()
    }
  })
})
