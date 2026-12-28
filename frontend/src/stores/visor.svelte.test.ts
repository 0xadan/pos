// RF-52, HU-13, CP-16 (T-PC5-05): store del visor con reloj falso.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { RespuestaVisor } from '../lib/visorApi'
import { TICKET_VACIO } from '../lib/visor'
import { crearVisor, GRACIAS_MS, SIN_CONEXION_MS } from './visor.svelte'

const JSON_EN_CURSO = {
  estado: 'en_curso',
  items: [{ descripcion: 'Leche', cantidad_milesimas: 1000, precio_unitario_centavos: 110_000, importe_centavos: 110_000 }],
  total_centavos: 110_000, descuento_centavos: 0, recargo_centavos: 0, cobro_qr: null,
}
const JSON_VACIO = { estado: 'vacio', items: [], total_centavos: 0, descuento_centavos: 0, recargo_centavos: 0, cobro_qr: null }
const qr = (estado: string, monto = 110_000) => ({ venta_id: 1, monto_centavos: monto, estado, vence_en: '2026-12-17T10:00:00Z' })

function armar(respuesta: () => Promise<RespuestaVisor> = () => Promise.resolve({ apagado: false, ticket: TICKET_VACIO })) {
  const leer = vi.fn(respuesta)
  const v = crearVisor(leer)
  v.iniciar('conectado')
  return { v, leer }
}

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

describe('store del visor (RF-52)', () => {
  it('ticket_visor reemplaza el ticket', () => {
    const { v } = armar()
    v.alMensajeWS({ tipo: 'ticket_visor', datos: JSON_EN_CURSO })
    expect(v.estado.ticket.items).toHaveLength(1)
    expect(v.estado.ticket.totalCentavos).toBe(110_000)
  })

  it('cobro_visor en espera pone el aviso; Vencido, Cancelado y Rechazado lo quitan', () => {
    const { v } = armar()
    v.alMensajeWS({ tipo: 'ticket_visor', datos: { ...JSON_EN_CURSO, estado: 'esperando_pago' } })
    v.alMensajeWS({ tipo: 'cobro_visor', datos: qr('EsperandoPago') })
    expect(v.estado.ticket.cobroQR?.estado).toBe('EsperandoPago')
    for (const e of ['Vencido', 'Cancelado', 'Rechazado']) {
      v.alMensajeWS({ tipo: 'cobro_visor', datos: qr('Timeout') })
      expect(v.estado.ticket.cobroQR).not.toBeNull()
      v.alMensajeWS({ tipo: 'cobro_visor', datos: qr(e) })
      expect(v.estado.ticket.cobroQR).toBeNull()
    }
  })

  it('Aprobado: «gracias» 5 s y después vuelve al estado que corresponde', () => {
    const { v } = armar()
    v.alMensajeWS({ tipo: 'ticket_visor', datos: JSON_EN_CURSO })
    v.alMensajeWS({ tipo: 'cobro_visor', datos: qr('Aprobado', 123_000) })
    expect(v.estado.pagadoCentavos).toBe(123_000)
    vi.advanceTimersByTime(GRACIAS_MS - 1)
    expect(v.estado.pagadoCentavos).toBe(123_000)
    vi.advanceTimersByTime(1)
    expect(v.estado.pagadoCentavos).toBeNull()
  })

  it('Aprobado por una parte (pago mixto): sin «gracias», se quita el aviso y queda el total', () => {
    const { v } = armar()
    v.alMensajeWS({ tipo: 'ticket_visor', datos: { ...JSON_EN_CURSO, estado: 'esperando_pago', cobro_qr: qr('EsperandoPago', 50_000) } })
    v.alMensajeWS({ tipo: 'cobro_visor', datos: qr('Aprobado', 50_000) })
    expect(v.estado.pagadoCentavos).toBeNull()
    expect(v.estado.ticket.cobroQR).toBeNull()
    expect(v.estado.ticket.totalCentavos).toBe(110_000)
  })

  it('venta_visor (efectivo): «gracias» con el vuelto; se va a los 5 s o con otra venta', () => {
    const { v } = armar()
    const venta = { tipo: 'venta_visor', datos: { pagado_centavos: 150_000, vuelto_centavos: 50_000 } }
    v.alMensajeWS(venta)
    v.alMensajeWS({ tipo: 'ticket_visor', datos: JSON_VACIO })
    expect([v.estado.pagadoCentavos, v.estado.vueltoCentavos]).toEqual([150_000, 50_000])
    vi.advanceTimersByTime(GRACIAS_MS)
    expect([v.estado.pagadoCentavos, v.estado.vueltoCentavos]).toEqual([null, 0])
    v.alMensajeWS(venta)
    v.alMensajeWS({ tipo: 'ticket_visor', datos: JSON_EN_CURSO })
    expect([v.estado.pagadoCentavos, v.estado.vueltoCentavos]).toEqual([null, 0])
    v.alMensajeWS({ tipo: 'venta_visor', datos: { pagado_centavos: 'x' } })
    expect(v.estado.pagadoCentavos).toBeNull()
  })

  it('«gracias» sobrevive al ticket_visor vacío y se va con uno con ítems', () => {
    const { v } = armar()
    v.alMensajeWS({ tipo: 'cobro_visor', datos: qr('Aprobado') })
    v.alMensajeWS({ tipo: 'ticket_visor', datos: JSON_VACIO })
    expect(v.estado.pagadoCentavos).toBe(110_000)
    v.alMensajeWS({ tipo: 'ticket_visor', datos: JSON_EN_CURSO })
    expect(v.estado.pagadoCentavos).toBeNull()
  })

  it('sin WebSocket 5 s seguidos aparece «sin conexión»; al volver se pide el estado', async () => {
    const { v, leer } = armar(() => Promise.resolve({ apagado: false, ticket: { ...TICKET_VACIO, totalCentavos: 5 } }))
    await vi.advanceTimersByTimeAsync(0)
    leer.mockClear()
    v.alCambiarConexion('sin_conexion')
    vi.advanceTimersByTime(SIN_CONEXION_MS - 1)
    expect(v.estado.sinConexion).toBe(false)
    vi.advanceTimersByTime(1)
    expect(v.estado.sinConexion).toBe(true)
    v.alCambiarConexion('conectado')
    expect(v.estado.sinConexion).toBe(false)
    expect(leer).toHaveBeenCalledTimes(1)
  })

  it('un corte corto no muestra «sin conexión»', () => {
    const { v } = armar()
    v.alCambiarConexion('sin_conexion')
    vi.advanceTimersByTime(3000)
    v.alCambiarConexion('conectado')
    vi.advanceTimersByTime(10_000)
    expect(v.estado.sinConexion).toBe(false)
  })

  it('al montar pide el estado; 404 visor_apagado → apagado', async () => {
    const { v, leer } = armar(() => Promise.resolve({ apagado: true }))
    await vi.advanceTimersByTimeAsync(0)
    expect(leer).toHaveBeenCalledTimes(1)
    expect(v.estado.apagado).toBe(true)
  })

  it('configuracion_cambiada repide el estado y sale de «apagado»', async () => {
    let apagado = true
    const { v, leer } = armar(() => Promise.resolve(apagado ? { apagado: true } : { apagado: false, ticket: ticketEnCurso() }))
    await vi.advanceTimersByTimeAsync(0)
    expect(v.estado.apagado).toBe(true)
    apagado = false
    v.alMensajeWS({ tipo: 'configuracion_cambiada' })
    await vi.advanceTimersByTimeAsync(0)
    expect(leer).toHaveBeenCalledTimes(2)
    expect(v.estado.apagado).toBe(false)
    expect(v.estado.ticket.totalCentavos).toBe(110_000)
  })

  it('un mensaje en vivo posterior manda sobre una lectura que llegó tarde', async () => {
    let soltar: (r: RespuestaVisor) => void = () => {}
    const { v } = armar(() => new Promise((res) => { soltar = res }))
    v.alMensajeWS({ tipo: 'ticket_visor', datos: JSON_EN_CURSO })
    soltar({ apagado: false, ticket: TICKET_VACIO })
    await vi.advanceTimersByTimeAsync(0)
    expect(v.estado.ticket.totalCentavos).toBe(110_000)
  })

  it('sin iniciar ignora todo (la caja no gasta nada)', () => {
    const v = crearVisor(() => Promise.resolve({ apagado: true }))
    v.alMensajeWS({ tipo: 'ticket_visor', datos: JSON_EN_CURSO })
    expect(v.estado.ticket.items).toHaveLength(0)
  })
})

function ticketEnCurso() {
  return { ...TICKET_VACIO, estado: 'en_curso' as const, totalCentavos: 110_000 }
}
