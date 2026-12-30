// CP-91, RN-03, RN-21 (T-NUE-124, propuesta 0131): lo que la caja avisa de los cobros de deudas con QR.
import { describe, expect, it, vi } from 'vitest'
import type { CobroIntegradoCC } from '../lib/cobroIntegradoCC'
import { crearCobrosCuenta } from './cobrosCuenta.svelte'

const cobro = (id: number, p: Partial<CobroIntegradoCC>) => ({ id, clienteId: id, estado: 'EsperandoPago', pasadoManual: false, tardio: '', ...p }) as CobroIntegradoCC
const ESPERA = cobro(1, {})
const TARDIO = cobro(2, { estado: 'Aprobado', tardio: 'PENDIENTE', pasadoManual: true })
const SIN_CONFIRMAR = cobro(3, { estado: 'Cancelado' })
const A_MANO = cobro(4, { estado: 'Timeout', pasadoManual: true })

describe('cobrosCuenta', () => {
  it('separa el que espera, y avisa del pago tardío y del que no se pudo confirmar', async () => {
    const s = crearCobrosCuenta({ listar: async () => [A_MANO, ESPERA, TARDIO, SIN_CONFIRMAR] })
    await s.cargar()
    expect(s.esperando).toEqual(ESPERA)
    expect(s.avisos).toEqual([TARDIO, SIN_CONFIRMAR])
  })

  it('relee con su aviso de WebSocket y con ningún otro', async () => {
    const listar = vi.fn(async () => [TARDIO])
    const s = crearCobrosCuenta({ listar })
    s.alMensajeWS({ tipo: 'esperas_cuenta_cambio', datos: {} })
    expect(listar).not.toHaveBeenCalled()
    s.alMensajeWS({ tipo: 'cobro_cc_cambio', datos: {} })
    await vi.waitFor(() => expect(s.avisos).toEqual([TARDIO]))
  })

  it('un aviso nuevo suena una vez; releer no lo saca ni vuelve a sonar', async () => {
    const s = crearCobrosCuenta({ listar: async () => [TARDIO] })
    await s.cargar()
    expect(s.hayNuevos()).toBe(true)
    await s.cargar()
    expect(s.avisos).toHaveLength(1)
    expect(s.hayNuevos()).toBe(false)
  })

  it('un fallo conserva lo último y una respuesta vieja se descarta', async () => {
    let soltar: (l: CobroIntegradoCC[]) => void = () => {}
    const listar = vi
      .fn()
      .mockReturnValueOnce(new Promise<CobroIntegradoCC[]>((r) => (soltar = r)))
      .mockResolvedValueOnce([TARDIO])
      .mockRejectedValueOnce(new Error('sin red'))
    const s = crearCobrosCuenta({ listar })
    const vieja = s.cargar()
    await s.cargar()
    soltar([])
    await vieja
    await s.cargar()
    expect(s.avisos).toEqual([TARDIO])
  })

  it('la primera lectura sirve aunque haya otra en camino: la caja reabre el cobro que esperaba', async () => {
    let soltar: (l: CobroIntegradoCC[]) => void = () => {}
    const listar = vi
      .fn()
      .mockResolvedValueOnce([ESPERA])
      .mockReturnValueOnce(new Promise<CobroIntegradoCC[]>((r) => (soltar = r)))
    const s = crearCobrosCuenta({ listar })
    const primera = s.cargar()
    const segunda = s.cargar()
    await primera
    expect(s.esperando).toEqual(ESPERA)
    soltar([TARDIO])
    await segunda
    expect(s.esperando).toBeNull()
    expect(s.avisos).toEqual([TARDIO])
  })
})
