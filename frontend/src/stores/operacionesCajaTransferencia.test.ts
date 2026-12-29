// RF-08, RF-80 (propuesta 0128): «Atender a otro mientras llega» y «Retomar y cobrar», con los stores reales y la API falsa.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const pedir = vi.hoisted(() => vi.fn<(metodo: string, ruta: string, cuerpo?: unknown) => Promise<unknown>>())
vi.mock('./sesion.svelte', () => ({ api: { pedir }, enganches: {} }))
vi.mock('../lib/audio', () => ({ crearAudioWeb: () => ({ error: () => {}, ok: () => {} }) }))

import { ErrorApi } from '../lib/api'
import { AVISO_SEGUNDO_ESC, PLAZO_SEGUNDO_ESC_MS } from '../lib/cobroCajaPuro'
import { crearCobroCaja, type CobroCaja } from './cobroCaja.svelte'
import { cobroQR } from './cobroQR.svelte'
import { cobrosRecibidos } from './cobrosRecibidos.svelte'
import { espera } from './espera.svelte'
import { crearModalesCaja } from './modalesCaja.svelte'
import { crearOperacionesCaja, type OperacionesCaja } from './operacionesCaja.svelte'
import { ticket } from './ticket.svelte'

const TOTAL = 850_000
const RECIBIDO = { id: 5, cuentaCobroId: 3, montoCentavos: TOTAL }
const CANCELAR = 'POST /api/caja/ticket/cobro-qr/cancelar'
const PAUSAR = 'POST /api/caja/ticket/espera'
const BUSCAR = 'POST /api/caja/ticket/cobro-transferencia'

const ventaJSON = (id: number, total: number) => ({
  id, numero_ticket: id, turno_id: 1, estado: 'EnCurso', fecha_hora: '2026-12-25T13:00:00Z', total_bruto_centavos: total, ajustes_centavos: 0,
  total_final_centavos: total, unidades: 1, ultimo_item_id: 1,
  items: [{ id: 1, producto_id: 1, tipo: 'PRODUCTO', descripcion: 'Yerba', cantidad_milesimas: 1000, unidades_por_pack: 1, precio_unitario_centavos: total, importe_centavos: total }],
})
const cobroJSON = (estado: string, venta = 9) => ({
  venta_id: venta, numero: 1, estado, cuenta_cobro_id: 3, monto_centavos: TOTAL, vence_en: '', medio: 'TRANSFERENCIA', mensaje: '', candidatas: [],
})
const CUENTA = {
  id: 3, cuit: '20123456786', tipo: 'MP', nombre: 'Local', alias: 'local.mp', cvu: null, activo: true, tiene_token: true,
  admite_transferencia: true, admite_qr: false, admite_tarjeta: false,
}

let respuestas: Record<string, () => unknown>
let modales: ReturnType<typeof crearModalesCaja>
let cobro: CobroCaja
let ops: OperacionesCaja

const llamadas = (): string[] => pedir.mock.calls.map(([m, r]) => `${m} ${r}`)
const veces = (cual: string): number => llamadas().filter((x) => x === cual).length

beforeEach(async () => {
  espera.limpiar()
  cobroQR.cerrar()
  ticket.establecerVenta(null)
  pedir.mockReset()
  respuestas = {
    'GET /api/caja/features': () => ({ mp_integracion_enabled: true }),
    'GET /api/cuentas-cobro': () => ({ cuentas: [CUENTA] }),
    'GET /api/caja/ticket': () => ({ venta: ventaJSON(9, TOTAL) }),
    'GET /api/caja/ticket/cobro-qr': () => ({ cobro: null }),
    [CANCELAR]: () => ({ cobro: cobroJSON('Cancelado') }),
    [PAUSAR]: () => ({ venta: null, pausada: ventaJSON(9, TOTAL), en_espera: 1 }),
    'POST /api/caja/espera/7/retomar': () => ({ venta: ventaJSON(7, TOTAL), auto_pausada: null, en_espera: 1 }),
    [BUSCAR]: () => ({ cobro: cobroJSON('EsperandoPago', 7) }),
  }
  pedir.mockImplementation(async (m, r) => {
    const f = respuestas[`${m} ${r}`]
    if (f === undefined) throw new Error(`pedido inesperado: ${m} ${r}`)
    return f()
  })
  cobro = crearCobroCaja({
    audio: { ok: () => {}, error: () => {} }, modalAbierto: () => modales.abierto, operandoEspera: () => ops.operandoEspera,
    esperarLecturas: async () => {}, fijarAviso: (t) => (modales.avisoCaja = t), fijarVentaAviso: () => {}, limpiarEntradaCodigo: () => {}, vaciarYEnfocarCodigo: () => {}, abrirVentas: () => {},
  })
  modales = crearModalesCaja({
    audio: { error: () => {} }, enfocarCampo: () => {}, abrirCajon: async () => {},
    externas: () => ({ generico: false, pesable: false, rapido: false, espera: false, cobro: cobro.abierto, reabriendo: false, esperaQR: cobro.espera !== null }),
  })
  ops = crearOperacionesCaja({
    audio: { error: () => {} }, modales, cobro, entrada: { entradaCodigo: '' } as never, esperarLecturas: async () => {},
    vaciarCampoCodigo: () => {}, enfocarCodigo: () => {}, enfocarCampo: () => {}, teclaVerEspera: () => 'Q',
  })
  cobro.cargarIntegrados()
  await cobro.recargarCuentas(true)
  cobrosRecibidos.estado.cuentas = [{ cuentaCobroId: 3, verCobros: true }] as never
  cobrosRecibidos.estado.avisosTicket = [5]
  pedir.mockClear()
})

describe('Atender a otro mientras llega', () => {
  beforeEach(async () => {
    await ticket.cargar()
    respuestas[BUSCAR] = () => ({ cobro: cobroJSON('EsperandoPago') })
    await cobro.pedirTransferencia({ cuentaCobroId: 3, montoCentavos: TOTAL, imprimir: null })
    pedir.mockClear()
  })

  it('cancela, deja en espera y vacía la caja; lo confirma en azul', async () => {
    await ops.atenderAOtro()
    expect(llamadas().filter((x) => x.startsWith('POST'))).toEqual([CANCELAR, PAUSAR])
    expect(cobro.espera).toBeNull()
    expect(ticket.estado.venta).toBeNull()
    expect(espera.estado.cantidad).toBe(1)
    expect(modales.avisoBueno).toEqual({ titulo: 'Ticket en espera.', texto: 'Te avisamos cuando llegue la transferencia.' })
    modales.avisoCaja = null // Esc, la X o la próxima acción
    expect(modales.avisoBueno).toBeNull()
  })

  it('saca el «Terminá el cobro antes de escanear»: la caja ya está lista para el siguiente', async () => {
    modales.avisoLector = { texto: 'Terminá el cobro antes de escanear', marca: 1 }
    await ops.atenderAOtro()
    expect(modales.avisoLector).toBeNull()
  })

  it('si ya había un aviso de ese ticket, lo relee: pasó de abierto a en espera', async () => {
    const releer = vi.spyOn(cobrosRecibidos, 'releerTrasCobro').mockImplementation(() => {})
    await ops.atenderAOtro()
    expect(releer).toHaveBeenCalledTimes(1)
    releer.mockRestore()
  })

  it('sin «Ver cobros» dice cómo retomarlo', async () => {
    cobrosRecibidos.estado.cuentas = [{ cuentaCobroId: 3, verCobros: false }] as never
    await ops.atenderAOtro()
    expect(modales.avisoBueno?.texto).toBe('Cuando te muestre la transferencia, retomalo con Q.')
  })

  it('dos toques seguidos hacen una sola cosa', async () => {
    await Promise.all([ops.atenderAOtro(), ops.atenderAOtro()])
    expect([veces(CANCELAR), veces(PAUSAR)]).toEqual([1, 1])
  })

  it('si no se puede dejar en espera, el ticket queda abierto con el motivo', async () => {
    respuestas[PAUSAR] = () => { throw new ErrorApi('error_interno', 'No se pudo guardar.', 500) }
    await ops.atenderAOtro()
    expect(ticket.estado.venta?.id).toBe(9)
    expect(cobro.espera).toBeNull()
    expect(modales.avisoCaja).toBe('No se pudo guardar.')
    expect(modales.avisoBueno).toBeNull()
    expect(ops.operandoEspera).toBe(false)
  })

  it('si no se pudo cancelar, la espera sigue y no se toca el ticket', async () => {
    respuestas[CANCELAR] = () => { throw new ErrorApi('error_interno', 'Falló.', 500) }
    respuestas['GET /api/caja/ticket/cobro-qr'] = () => ({ cobro: cobroJSON('EsperandoPago') })
    await ops.atenderAOtro()
    expect(veces(PAUSAR)).toBe(0)
    expect(cobro.espera).not.toBeNull()
    expect(cobro.errorQR).toBe('Falló.')
  })
})

describe('Retomar y cobrar', () => {
  it('deja en espera el ticket abierto y busca en la cuenta donde entró la plata', async () => {
    await ticket.cargar()
    expect(await ops.retomarYCobrar(RECIBIDO, 7, true)).toBeNull()
    expect(llamadas().filter((x) => x.startsWith('POST'))).toEqual([PAUSAR, 'POST /api/caja/espera/7/retomar', BUSCAR])
    expect(pedir.mock.calls.find(([, r]) => r.endsWith('cobro-transferencia'))?.[2]).toEqual({ venta_id: 7, total_centavos: TOTAL, cuenta_cobro_id: 3, monto_centavos: TOTAL })
    expect(cobro.espera?.ventaId).toBe(7)
    expect(cobro.abierto).toBe(false)
    expect(cobrosRecibidos.estado.avisosTicket).toEqual([])
  })

  it('dos toques seguidos hacen una sola cosa', async () => {
    await Promise.all([ops.retomarYCobrar(RECIBIDO, 7, false), ops.retomarYCobrar(RECIBIDO, 7, false)])
    expect([veces('POST /api/caja/espera/7/retomar'), veces(BUSCAR)]).toEqual([1, 1])
  })

  it('si falta un dato abre el cobro en Transferencia, en esa cuenta, y dice cuál', async () => {
    respuestas[BUSCAR] = () => { throw new ErrorApi('falta_receptor', 'Falta el DNI.', 409) }
    expect(await ops.retomarYCobrar(RECIBIDO, 7, false)).not.toBeNull()
    expect(ticket.estado.venta?.id).toBe(7)
    expect([cobro.abierto, cobro.medioInicial, cobro.cuentaInicial, cobro.codigoError]).toEqual([true, 'TRANSFERENCIA', 3, 'falta_receptor'])
  })

  it('si el total cambió abre el cobro sin buscar', async () => {
    respuestas['POST /api/caja/espera/7/retomar'] = () => ({ venta: ventaJSON(7, TOTAL + 100), auto_pausada: null, en_espera: 0 })
    expect(await ops.retomarYCobrar(RECIBIDO, 7, false)).toBeNull()
    expect(veces(BUSCAR)).toBe(0)
    expect([cobro.abierto, cobro.medioInicial]).toEqual([true, 'TRANSFERENCIA'])
  })

  it('si no se pudo retomar, dice el motivo y el aviso sigue', async () => {
    respuestas['POST /api/caja/espera/7/retomar'] = () => { throw new ErrorApi('no_encontrada', 'Ese ticket ya no está en espera.', 404) }
    expect(await ops.retomarYCobrar(RECIBIDO, 7, false)).toBeNull()
    expect(modales.avisoCaja).toBe('Ese ticket ya no está en espera.')
    expect(cobrosRecibidos.estado.avisosTicket).toEqual([5])
    expect(cobro.abierto).toBe(false)
  })
})

// RF-08, RN-03 (auditoría 2026-12-26, U-063 y N-13; decisión D10 a): Esc en la espera de una transferencia.
describe('Esc en la espera de una transferencia (U-063)', () => {
  beforeEach(async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
    await ticket.cargar()
    respuestas[BUSCAR] = () => ({ cobro: cobroJSON('EsperandoPago') })
    await cobro.pedirTransferencia({ cuentaCobroId: 3, montoCentavos: TOTAL, imprimir: null })
    pedir.mockClear()
  })
  afterEach(() => vi.useRealTimers())

  it('el primero avisa sin cancelar; el segundo cancela', async () => {
    cobro.escEnLaEspera()
    expect(cobro.errorQR).toBe(AVISO_SEGUNDO_ESC)
    expect(veces(CANCELAR)).toBe(0)
    expect(cobro.espera).not.toBeNull()

    vi.advanceTimersByTime(800)
    cobro.escEnLaEspera()
    await vi.waitFor(() => expect(veces(CANCELAR)).toBe(1))
  })

  it('pasado el plazo el aviso se va solo, y el Esc siguiente vuelve a avisar', () => {
    cobro.escEnLaEspera()
    vi.advanceTimersByTime(PLAZO_SEGUNDO_ESC_MS + 1)
    expect(cobro.errorQR).toBeNull()
    cobro.escEnLaEspera()
    expect(cobro.errorQR).toBe(AVISO_SEGUNDO_ESC)
    expect(veces(CANCELAR)).toBe(0)
  })

  it('otra acción en el medio desarma el segundo Esc: no cancela sin el aviso a la vista', async () => {
    respuestas['POST /api/caja/ticket/cobro-qr/verificar'] = () => ({ cobro: cobroJSON('EsperandoPago') })
    cobro.escEnLaEspera()
    await cobro.accionQR('verificar')
    expect(cobro.errorQR).toBeNull()
    cobro.escEnLaEspera()
    expect(cobro.errorQR).toBe(AVISO_SEGUNDO_ESC)
    expect(veces(CANCELAR)).toBe(0)
  })
})
