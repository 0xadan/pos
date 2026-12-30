// RN-03 RN-21 (T-NUE-154): con otro cobro por transferencia igual la caja pregunta y no cobra hasta que se elige.
// Stores reales, API falsa.
import { beforeEach, describe, expect, it, vi } from 'vitest'

const pedir = vi.hoisted(() => vi.fn<(metodo: string, ruta: string, cuerpo?: unknown) => Promise<unknown>>())
vi.mock('./sesion.svelte', () => ({ api: { pedir }, enganches: {} }))
vi.mock('../lib/audio', () => ({ crearAudioWeb: () => ({ error: () => {}, ok: () => {} }) }))

import { ErrorApi } from '../lib/api'
import { crearCobroCaja, type CobroCaja } from './cobroCaja.svelte'
import { cobroQR } from './cobroQR.svelte'
import { ticket } from './ticket.svelte'
import { transferenciaRepetida } from './transferenciaRepetida.svelte'
import { ventanaPin } from './ventanaPin.svelte'

const TOTAL = 500_000
const COBRAR = '/api/caja/ticket/cobrar'
const CONFIRMAR = '/api/caja/ticket/cobro-transferencia/confirmar'
const PEDIDO = { pagos: [{ medio: 'TRANSFERENCIA' as const, montoCentavos: TOTAL, cuentaCobroId: 3 }] }
const ventaJSON = (estado = 'EnCurso') => ({
  id: 9, numero_ticket: 9, turno_id: 1, estado, fecha_hora: '2026-12-30T13:00:00Z', total_bruto_centavos: TOTAL, ajustes_centavos: 0,
  total_final_centavos: TOTAL, unidades: 1, ultimo_item_id: 1,
  items: [{ id: 1, producto_id: 1, tipo: 'PRODUCTO', descripcion: 'Yerba', cantidad_milesimas: 1000, unidades_por_pack: 1, precio_unitario_centavos: TOTAL, importe_centavos: TOTAL }],
})
const repetida = (...claves: string[]) =>
  new ErrorApi('transferencia_repetida', 'Ya hay un cobro igual.', 409, {
    parecidas: claves.map((clave) => ({ clave, numero_ticket: 7, creado: '2026-12-30T12:59:00.000Z', a_mano: true })),
  })
const COBRADA = { venta: ventaJSON('Confirmada'), pagos: [{ medio: 'TRANSFERENCIA', monto_centavos: TOTAL }], vuelto_centavos: 0 }
const ESPERA = {
  venta_id: 9, numero: 1, estado: 'EsperandoPago', medio: 'TRANSFERENCIA', cuenta_cobro_id: 3, monto_centavos: TOTAL, vence_en: '2026-12-30T14:00:00Z',
  candidatas: [{ id: 1001, monto_centavos: TOTAL, creado: '2026-12-30T13:00:00Z' }],
}

let cola: Array<() => unknown>
let cobro: CobroCaja
const mandados = (ruta: string) => pedir.mock.calls.filter((c) => c[1] === ruta).map((c) => c[2] as Record<string, unknown>)
const falla = (e: Error) => () => Promise.reject(e)

beforeEach(async () => {
  transferenciaRepetida.esLaMisma()
  cobroQR.cerrar()
  pedir.mockReset()
  cola = []
  pedir.mockImplementation(async (m, r) => {
    if (r === COBRAR || r === CONFIRMAR) {
      const f = cola.shift()
      if (f === undefined) throw new Error('cobro de más')
      return f()
    }
    if (`${m} ${r}` === 'GET /api/caja/ticket') return { venta: ventaJSON() }
    if (`${m} ${r}` === 'GET /api/caja/ticket/cobro-qr') return { cobro: ESPERA }
    return { cuentas: [] }
  })
  cobro = crearCobroCaja({
    audio: { ok: () => {}, error: () => {} }, modalAbierto: () => cobro.abierto, operandoEspera: () => false, esperarLecturas: async () => {},
    fijarAviso: () => {}, fijarVentaAviso: () => {}, limpiarEntradaCodigo: () => {}, vaciarYEnfocarCodigo: () => {}, abrirVentas: () => {},
  })
  await ticket.cargar()
})

const pregunta = () => vi.waitFor(() => expect(transferenciaRepetida.pregunta).not.toBeNull())

describe('a mano', () => {
  beforeEach(() => void (cobro.abierto = true))

  it('«Es la misma»: no cobra, sin error y con el cobro abierto', async () => {
    cola = [falla(repetida('pago-1'))]
    const r = cobro.alConfirmarCobro(PEDIDO)
    await pregunta()
    expect(transferenciaRepetida.pregunta).toMatchObject({ montoCentavos: TOTAL, parecidas: [{ clave: 'pago-1', numeroTicket: 7 }] })
    expect(ticket.estado.error).toBeNull()
    transferenciaRepetida.esLaMisma()
    expect(await r).toBe(false)
    expect(mandados(COBRAR)).toHaveLength(1)
    expect(mandados(COBRAR)[0]).not.toHaveProperty('transferencias_vistas')
    expect(cobro.abierto).toBe(true)
  })

  it('«Es otra»: repite el mismo pedido con lo que se vio', async () => {
    cola = [falla(repetida('pago-1')), () => COBRADA]
    const r = cobro.alConfirmarCobro(PEDIDO)
    await pregunta()
    transferenciaRepetida.esOtra()
    expect(await r).toBe(true)
    const [a, b] = mandados(COBRAR)
    expect(b).toEqual({ ...a, transferencias_vistas: ['pago-1'] })
  })

  it('si aparece otro cobro igual, vuelve a preguntar', async () => {
    cola = [falla(repetida('pago-1')), falla(repetida('pago-2', 'pago-1')), () => COBRADA]
    const r = cobro.alConfirmarCobro(PEDIDO)
    await pregunta()
    transferenciaRepetida.esOtra()
    await vi.waitFor(() => expect(transferenciaRepetida.pregunta?.parecidas).toHaveLength(2))
    transferenciaRepetida.esOtra()
    expect(await r).toBe(true)
    expect(mandados(COBRAR)[2].transferencias_vistas).toEqual(['pago-2', 'pago-1'])
  })

  it('el Cajero contesta primero y pone el PIN después', async () => {
    cola = [falla(repetida('pago-1')), falla(new ErrorApi('pin_requerido', 'PIN', 409)), () => COBRADA]
    const r = cobro.alConfirmarCobro(PEDIDO)
    await pregunta()
    expect(ventanaPin.abierta).toBe(false)
    transferenciaRepetida.esOtra()
    await vi.waitFor(() => expect(ventanaPin.pedido).not.toBeNull())
    await ventanaPin.pedido!.enviar('9876')
    ventanaPin.terminar()
    expect(await r).toBe(true)
    expect(mandados(COBRAR)[2]).toMatchObject({ transferencias_vistas: ['pago-1'], pin: '9876' })
  })

  it('cancelar el PIN después de «es otra» no cobra ni vuelve a preguntar', async () => {
    cola = [falla(repetida('pago-1')), falla(new ErrorApi('pin_requerido', 'PIN', 409))]
    const r = cobro.alConfirmarCobro(PEDIDO)
    await pregunta()
    transferenciaRepetida.esOtra()
    await vi.waitFor(() => expect(ventanaPin.pedido).not.toBeNull())
    ventanaPin.cancelar()
    expect(await r).toBe(false)
    expect(transferenciaRepetida.abierta).toBe(false)
    expect(mandados(COBRAR)).toHaveLength(2)
  })
})

describe('en la espera', () => {
  const abrirEspera = async () => {
    const { crearClienteCobroQR } = await import('../lib/cobroQR')
    cobroQR.respuesta((await crearClienteCobroQR({ pedir } as never).ver()).cobro!)
  }

  it('«Es la misma»: la espera sigue, sin error', async () => {
    await abrirEspera()
    cola = [falla(repetida('pago-1'))]
    await cobro.confirmarTransferencia(1001)
    await pregunta()
    expect(cobro.operandoQR).toBe(false) // Esc tiene que poder cerrar la pregunta
    transferenciaRepetida.esLaMisma()
    await Promise.resolve()
    expect(mandados(CONFIRMAR)).toEqual([{ pago_id: 1001 }])
    expect(cobro.errorQR).toBeNull()
    expect(cobroQR.estado.cobro?.ventaId).toBe(9)
  })

  it('«Es otra»: confirma la misma transferencia con lo que se vio', async () => {
    await abrirEspera()
    cola = [falla(repetida('pago-1')), () => ({ cobro: { ...ESPERA, estado: 'Aprobado', candidatas: [] } })]
    await cobro.confirmarTransferencia(1001)
    await pregunta()
    transferenciaRepetida.esOtra()
    await vi.waitFor(() => expect(mandados(CONFIRMAR)).toHaveLength(2))
    expect(mandados(CONFIRMAR)[1]).toEqual({ pago_id: 1001, transferencias_vistas: ['pago-1'] })
  })

  it('si puede ser de otro pago, después de «es otra» pide el PIN y confirma lo mismo', async () => {
    await abrirEspera()
    const sinPin = () => falla(new ErrorApi('pin_requerido', 'PIN', 409))
    cola = [falla(repetida('pago-1')), sinPin(), falla(new ErrorApi('pin_incorrecto', 'No es ese PIN.', 403)), () => ({ cobro: { ...ESPERA, estado: 'Aprobado', candidatas: [] } })]
    await cobro.confirmarTransferencia(1001)
    await pregunta()
    transferenciaRepetida.esOtra()
    await vi.waitFor(() => expect(ventanaPin.pedido).not.toBeNull())
    expect(cobro.errorQR).toBeNull()
    expect(await ventanaPin.pedido!.enviar('0000')).toMatchObject({ errorPin: 'No es ese PIN.' })
    expect(await ventanaPin.pedido!.enviar('9876')).toEqual({ listo: true })
    ventanaPin.terminar()
    expect(mandados(CONFIRMAR).at(-1)).toEqual({ pago_id: 1001, transferencias_vistas: ['pago-1'], pin: '9876' })
    expect(mandados(CONFIRMAR)).toHaveLength(4)
  })

  it('cancelar ese PIN deja la espera sin cobrar', async () => {
    await abrirEspera()
    cola = [falla(new ErrorApi('pin_requerido', 'PIN', 409))]
    await cobro.confirmarTransferencia(1001)
    await vi.waitFor(() => expect(ventanaPin.pedido).not.toBeNull())
    ventanaPin.cancelar()
    expect(mandados(CONFIRMAR)).toHaveLength(1)
    expect(cobroQR.estado.cobro?.ventaId).toBe(9)
    expect(cobro.operandoQR).toBe(false)
  })

  it('si la espera terminó mientras preguntaba, no confirma nada', async () => {
    await abrirEspera()
    cola = [falla(repetida('pago-1'))]
    await cobro.confirmarTransferencia(1001)
    await pregunta()
    cobroQR.cerrar()
    transferenciaRepetida.esOtra()
    await new Promise((r) => setTimeout(r, 0))
    expect(mandados(CONFIRMAR)).toHaveLength(1)
  })
})
