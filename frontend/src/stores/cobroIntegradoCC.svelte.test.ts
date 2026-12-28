// CP-90, CP-91, HU-07, RF-21, RN-03, RN-15 (T-NUE-124, propuesta 0131, ADR 0128): la espera del QR de una deuda.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { ResultadoCobroCC } from '../lib/clientesApi'
import type { CobroIntegradoCC, PedidoIntegradoCC } from '../lib/cobroIntegradoCC'
import { INTERVALO_COBRO_CC_MS, crearCobroIntegradoCC, type ApiCobroIntegradoCC } from './cobroIntegradoCC.svelte'

const COBRO: CobroIntegradoCC = {
  id: 7, clienteId: 3, clienteNombre: 'Marta Giménez', saldoCentavos: 1_840_000, medio: 'QR', estado: 'EsperandoPago', cuentaCobroId: 2,
  montoCentavos: 1_000_000, imprimir: true, venceEn: '2026-12-25T15:10:00Z', mensaje: '', sinConexion: false, limitado: false,
  reintentoEn: null, revisarPago: false, pasadoManual: false, tardio: '', montoPagadoCentavos: 1_000_000, anotadosA: [], resultado: null,
}
const RES = { yaRegistrado: false, cliente: { id: 3 }, pago: { id: 55 } } as unknown as ResultadoCobroCC
const APROBADO: CobroIntegradoCC = { ...COBRO, estado: 'Aprobado', resultado: RES }
const VENCIDO: CobroIntegradoCC = { ...COBRO, estado: 'Vencido', mensaje: 'El QR venció. No se cobró nada.' }
const PEDIDO: Omit<PedidoIntegradoCC, 'claveSolicitud'> = { medio: 'QR', montoCentavos: 1_000_000, cuentaCobroId: 2 }

function armar(p: Partial<ApiCobroIntegradoCC> = {}) {
  const api = {
    ver: vi.fn(async () => COBRO as CobroIntegradoCC | null),
    iniciar: vi.fn(async () => COBRO),
    verificar: vi.fn(async () => COBRO),
    cancelar: vi.fn(async () => ({ ...COBRO, estado: 'Cancelado' as const, mensaje: 'El cobro se canceló. No se cobró nada.' })),
    pasarAMano: vi.fn(async () => ({ ...COBRO, estado: 'Timeout' as const, pasadoManual: true, mensaje: 'Anotalo a mano.' })),
    ...p,
  }
  const alAprobar = vi.fn()
  return { api, alAprobar, s: crearCobroIntegradoCC(api, alAprobar) }
}
const clave = (f: unknown, n: number): string => (f as { mock: { calls: Array<[number, PedidoIntegradoCC]> } }).mock.calls[n][1].claveSolicitud

beforeEach(() => void vi.useFakeTimers())
afterEach(() => void vi.useRealTimers())

describe('cobroIntegradoCC', () => {
  it('abre, consulta cada 2 s y al aprobarse avisa una sola vez y deja de consultar', async () => {
    const ver = vi.fn().mockResolvedValueOnce(COBRO).mockResolvedValue(APROBADO)
    const { s, alAprobar } = armar({ ver })
    await s.iniciar(3, PEDIDO)
    expect(s.esperando).toBe(true)
    await vi.advanceTimersByTimeAsync(INTERVALO_COBRO_CC_MS)
    expect(s.esperando).toBe(true)
    await vi.advanceTimersByTimeAsync(INTERVALO_COBRO_CC_MS * 5)
    expect(alAprobar).toHaveBeenCalledExactlyOnceWith(APROBADO, RES)
    expect(s.cobro).toBeNull()
    expect(ver).toHaveBeenCalledTimes(2)
  })

  it('cancelar cuando ya había pagado registra el cobro (HU-07)', async () => {
    const { s, alAprobar } = armar({ cancelar: async () => APROBADO })
    await s.iniciar(3, PEDIDO)
    await s.cancelar()
    expect(alAprobar).toHaveBeenCalledOnce()
    expect(s.cobro).toBeNull()
  })

  it('una consulta que vuelve tarde no reabre un cobro cancelado', async () => {
    let soltar: (c: CobroIntegradoCC) => void = () => {}
    const { s } = armar({ ver: () => new Promise((r) => (soltar = r)) })
    await s.iniciar(3, PEDIDO)
    await vi.advanceTimersByTimeAsync(INTERVALO_COBRO_CC_MS)
    await s.cancelar()
    soltar(COBRO)
    await vi.advanceTimersByTimeAsync(0)
    expect(s.cobro).toBeNull()
    expect(s.aviso).toBe('El cobro se canceló. No se cobró nada.')
  })

  it('si no se pudo cancelar sigue esperando con el error, y sigue consultando', async () => {
    const { s, api } = armar({ cancelar: async () => { throw new ErrorApi('no_disponible', 'Mercado Pago no responde. Probá de nuevo.', 409) } })
    await s.iniciar(3, PEDIDO)
    await s.cancelar()
    expect(s.esperando).toBe(true)
    expect(s.error).toBe('No se pudo cancelar: Mercado Pago no responde. Miralo en el celular del cliente.')
    expect(s.sinAuto).toBe(false)
    await vi.advanceTimersByTimeAsync(INTERVALO_COBRO_CC_MS)
    expect(api.ver).toHaveBeenCalled()
  })

  it('vencido queda a la vista; cobrar de nuevo lleva otra clave', async () => {
    const { s, api } = armar({ verificar: async () => VENCIDO })
    await s.iniciar(3, PEDIDO)
    await s.revisar()
    expect(s.esperando).toBe(false)
    expect(s.cobro).toEqual(VENCIDO)
    await s.iniciar(3, PEDIDO)
    expect(s.esperando).toBe(true)
    expect(clave(api.iniciar, 1)).not.toBe(clave(api.iniciar, 0))
  })

  it('sin respuesta al abrir busca el cobro; si no está, repite con la misma clave', async () => {
    const iniciar = vi.fn().mockRejectedValue(new ErrorApi('sin_conexion', 'x', 0))
    const uno = armar({ iniciar })
    await uno.s.iniciar(3, PEDIDO)
    expect(uno.s.esperando).toBe(true)
    expect(uno.s.error).toBeNull()

    const dos = armar({ iniciar, ver: async () => null })
    iniciar.mockClear()
    await dos.s.iniciar(3, PEDIDO)
    expect(dos.s.cobro).toBeNull()
    expect(dos.s.error).not.toBeNull()
    await dos.s.iniciar(3, PEDIDO)
    expect(clave(iniciar, 1)).toBe(clave(iniciar, 0))
  })

  it('con la cuenta ocupada por otro lo dice y no abre nada', async () => {
    const mensaje = 'Esa cuenta está esperando otro cobro. Terminá ese primero.'
    const { s } = armar({ iniciar: async () => { throw new ErrorApi('cobro_en_curso', mensaje, 409) }, ver: async () => VENCIDO })
    await s.iniciar(3, PEDIDO)
    expect(s.cobro).toBeNull()
    expect(s.error).toBe(mensaje)
  })

  it('con el QR apagado queda cargar a mano', async () => {
    const { s } = armar({ iniciar: async () => { throw new ErrorApi('no_disponible', 'El cobro con QR integrado está apagado.', 409) } })
    await s.iniciar(3, PEDIDO)
    expect(s.sinAuto).toBe(true)
  })

  it('pasar a mano cierra la espera y deja el aviso; si ya había pagado, se registra', async () => {
    const uno = armar()
    await uno.s.iniciar(3, PEDIDO)
    await uno.s.pasarAMano()
    expect(uno.s.cobro).toBeNull()
    expect(uno.s.manual?.mensaje).toBe('Anotalo a mano.')

    const dos = armar({ pasarAMano: async () => APROBADO })
    await dos.s.iniciar(3, PEDIDO)
    await dos.s.pasarAMano()
    expect(dos.alAprobar).toHaveBeenCalledOnce()
    expect(dos.s.manual).toBeNull()
  })

  it('al elegir el cliente retoma solo un cobro que sigue abierto', async () => {
    const abierto = armar()
    expect(await abierto.s.reanudar(3)).toEqual(COBRO)
    expect(abierto.s.esperando).toBe(true)
    for (const viejo of [VENCIDO, APROBADO, null]) {
      const { s, alAprobar } = armar({ ver: async () => viejo })
      expect(await s.reanudar(3)).toBeNull()
      expect(s.cobro).toBeNull()
      expect(alAprobar).not.toHaveBeenCalled()
    }
    const pasado = armar({ ver: async () => ({ ...COBRO, estado: 'Timeout' as const, pasadoManual: true }) })
    await pasado.s.reanudar(3)
    expect(pasado.s.cobro).toBeNull()
    expect(pasado.s.manual).not.toBeNull()
  })

  it('aprobado sin registrar (la caja estaba cerrada) queda a la vista, sin decir que se cobró', async () => {
    const { s, alAprobar } = armar({ verificar: async () => ({ ...COBRO, estado: 'Aprobado', tardio: 'PENDIENTE', mensaje: 'Entró un pago QR de $10.000 de Marta Giménez sin anotar.' }) })
    await s.iniciar(3, PEDIDO)
    await s.revisar()
    expect(alAprobar).not.toHaveBeenCalled()
    expect(s.cobro?.tardio).toBe('PENDIENTE')
    expect(s.esperando).toBe(false)
  })
})
