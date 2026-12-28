// RF-80 (HU-12): «Facturar ›» desde Conciliación pide un cobro que puede quedar fuera de los últimos 200: la lista se
// vuelve a pedir una vez con el tope más alto del backend (no hay pedido por id) y recién entonces se avisa.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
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

// RF-08, RF-80, RN-23, ADR 0113: el aviso «Llegaron $X…» no depende de que la caja estuviera conectada al entrar el cobro.
describe('cobrosRecibidos: aviso de un ticket sin cobrar al releer la lista', () => {
  const con = (cambios: Partial<CobroRecibido>, ...estados: string[]): CobroRecibido => ({
    ...COBRO,
    estado: 'ARevisar',
    motivoARevisar: 'ticket_en_espera',
    tickets: estados.map((estado, i) => ({
      ventaId: 40 + i, numeroTicket: 12 + i, hora: '2026-12-18T15:20:00Z', totalCentavos: COBRO.montoCentavos, enEspera: estado === 'Pausada', estado,
    })),
    ...cambios,
  })
  const crear = (...cobros: CobroRecibido[]) =>
    crearEstadoCobrosRecibidos(cliente(vi.fn(async () => ({ cobros, cuentas: [] }))), audio)

  beforeEach(() => {
    const datos = new Map<string, string>()
    vi.stubGlobal('localStorage', { getItem: (k: string) => datos.get(k) ?? null, setItem: (k: string, v: string) => void datos.set(k, v) })
  })
  afterEach(() => vi.unstubAllGlobals())

  it.each(['Pausada', 'EnCurso', 'EsperandoPago'])('avisa una sola vez si el ticket sigue %s', async (estado) => {
    const s = crear(con({}, estado))
    await s.cargar()
    await s.cargar()
    expect(s.estado.avisosTicket).toEqual([7])
  })

  it('no avisa con todos los tickets cerrados, el cobro ya unido, facturándose o con otro motivo', async () => {
    const s = crear(
      con({ id: 1 }, 'Cancelada', 'Confirmada'),
      con({ id: 2, pagoId: 9 }, 'Pausada'),
      con({ id: 3, estado: 'AFacturar' }, 'Pausada'),
      con({ id: 4, motivoARevisar: null }, 'Pausada'),
      con({ id: 5 }, 'Cancelada', 'Pausada'),
    )
    await s.cargar()
    expect(s.estado.avisosTicket).toEqual([5])
  })

  it('el aviso cerrado no vuelve al releer ni al recargar la pantalla', async () => {
    const s = crear(con({}, 'Pausada'))
    await s.cargar()
    s.cerrarAvisoTicket(7)
    await s.cargar()
    expect(s.estado.avisosTicket).toEqual([])
    const recargada = crear(con({}, 'Pausada'), con({ id: 8 }, 'Pausada'))
    await recargada.cargar()
    expect(recargada.estado.avisosTicket).toEqual([8])
  })
})

// I17 (RF-80, RN-23): un cobro confirmado o el Cierre Z cambian la lista en el servidor; la pantalla no puede quedar vieja.
describe('cobrosRecibidos: releer cuando un cobro cambia de estado', () => {
  it('al aprobarse un cobro de la caja relee y el cobro queda unido; en los demás estados no', async () => {
    const listar = vi
      .fn()
      .mockResolvedValueOnce({ cobros: [COBRO], cuentas: [] })
      .mockResolvedValue({ cobros: [{ ...COBRO, pagoId: 3 }], cuentas: [] })
    const s = crearEstadoCobrosRecibidos(cliente(listar), audio)
    await s.cargar()
    s.alMensajeWS({ tipo: 'cobro_qr', datos: { venta_id: 3, estado: 'EsperandoPago' } })
    expect(listar).toHaveBeenCalledTimes(1)
    s.alMensajeWS({ tipo: 'cobro_qr', datos: { venta_id: 3, estado: 'Aprobado' } })
    await vi.waitFor(() => expect(s.estado.cobros[0].pagoId).toBe(3))
    expect(listar).toHaveBeenCalledTimes(2)
  })

  it('tras el Cierre Z relee una vez; con facturas pedidas sigue 30 s, hasta que el worker las toma', async () => {
    vi.useFakeTimers()
    try {
      const listar = vi.fn(async () => ({ cobros: [], cuentas: [] }))
      const s = crearEstadoCobrosRecibidos(cliente(listar), audio)
      s.releerTrasCierre(0)
      await vi.advanceTimersByTimeAsync(60_000)
      expect(listar).toHaveBeenCalledTimes(1)
      s.releerTrasCierre(2)
      await vi.advanceTimersByTimeAsync(60_000)
      expect(listar).toHaveBeenCalledTimes(12)
      s.releerTrasCierre(2)
      s.limpiar()
      await vi.advanceTimersByTimeAsync(60_000)
      expect(listar).toHaveBeenCalledTimes(13)
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('cobrosRecibidos: vistos con muchos pendientes', () => {
  it('RF-80: con más de 1000 pendientes, los últimos en entrar no vuelven a salir como «Nuevo»', () => {
    const e = crearEstadoCobrosRecibidos(cliente(vi.fn()), audio)
    const ids = Array.from({ length: 1500 }, (_, i) => 1500 - i)
    e.marcarVistos(ids)
    expect(ids.filter((id) => !e.estado.vistos.includes(id))).toEqual([])
  })

  it('tras un cobro relee una sola vez aunque avisen dos, y no relee si no hay nada que mirar', async () => {
    vi.useFakeTimers()
    try {
      const cuenta = { cuentaCobroId: 1, verCobros: true } as never
      const listar = vi
        .fn<ClienteCobrosRecibidos['listar']>()
        .mockResolvedValueOnce({ cobros: [], cuentas: [cuenta] })
        .mockResolvedValueOnce({ cobros: [COBRO], cuentas: [] })
        .mockResolvedValue({ cobros: [{ ...COBRO, estado: 'NoEsVenta' }], cuentas: [] })
      const s = crearEstadoCobrosRecibidos(cliente(listar), audio)
      const cobrar = async () => {
        s.releerTrasCobro()
        s.alMensajeWS({ tipo: 'cobro_qr', datos: { venta_id: 3, estado: 'Aprobado' } })
        await vi.advanceTimersByTimeAsync(5_000)
      }
      await cobrar() // todavía no se leyó
      expect(listar).toHaveBeenCalledTimes(1)
      await cobrar() // hay una cuenta con «Ver los cobros»
      expect(listar).toHaveBeenCalledTimes(2)
      await cobrar() // ya no, pero queda uno sin resolver
      expect(listar).toHaveBeenCalledTimes(3)
      await cobrar()
      expect(listar).toHaveBeenCalledTimes(3)
      s.limpiar()
      s.releerTrasCobro()
      s.limpiar()
      await vi.advanceTimersByTimeAsync(5_000)
      expect(listar).toHaveBeenCalledTimes(3)
    } finally {
      vi.useRealTimers()
    }
  })
})
