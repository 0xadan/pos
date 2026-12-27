// RF-06 (auditoría 2026-12-26, U-100): ante un error del servidor, «No se cobró nada» solo si el backend lo confirma
// (el mismo ticket sigue abierto y sin nada cobrado). Ante la duda se manda a mirar Ventas. Stores reales, API falsa.
import { beforeEach, describe, expect, it, vi } from 'vitest'

const pedir = vi.hoisted(() => vi.fn<(metodo: string, ruta: string, cuerpo?: unknown) => Promise<unknown>>())
vi.mock('./sesion.svelte', () => ({ api: { pedir }, enganches: {} }))
vi.mock('../lib/audio', () => ({ crearAudioWeb: () => ({ error: () => {}, ok: () => {} }) }))

import { ErrorApi } from '../lib/api'
import { crearCobroCaja, type CobroCaja } from './cobroCaja.svelte'
import { cobroQR } from './cobroQR.svelte'
import { ticket } from './ticket.svelte'

const TOTAL = 500_000
const COBRAR = 'POST /api/caja/ticket/cobrar'
const TICKET = 'GET /api/caja/ticket'
const PEDIDO = { pagos: [{ medio: 'EFECTIVO' as const, montoCentavos: TOTAL, efectivoRecibidoCentavos: TOTAL }] }
const SIN_COBRAR = 'Algo salió mal. No se cobró nada. Probá de nuevo.'
const DUDA = 'Algo salió mal. Antes de cobrar de nuevo, fijate en Ventas si esta venta ya quedó cobrada.'

const ventaJSON = (extra: Record<string, unknown> = {}) => ({
  id: 9, numero_ticket: 9, turno_id: 1, estado: 'EnCurso', fecha_hora: '2026-12-27T13:00:00Z', total_bruto_centavos: TOTAL, ajustes_centavos: 0,
  total_final_centavos: TOTAL, unidades: 1, ultimo_item_id: 1,
  items: [{ id: 1, producto_id: 1, tipo: 'PRODUCTO', descripcion: 'Yerba', cantidad_milesimas: 1000, unidades_por_pack: 1, precio_unitario_centavos: TOTAL, importe_centavos: TOTAL }],
  ...extra,
})

let respuestas: Record<string, () => unknown>
let cobro: CobroCaja

beforeEach(async () => {
  cobroQR.cerrar()
  ticket.establecerVenta(null)
  pedir.mockReset()
  respuestas = {
    'GET /api/caja/features': () => ({ mp_integracion_enabled: false }),
    'GET /api/cuentas-cobro': () => ({ cuentas: [] }),
    [TICKET]: () => ({ venta: ventaJSON() }),
    'GET /api/caja/ticket/cobro-qr': () => ({ cobro: null }),
    [COBRAR]: () => Promise.reject(new ErrorApi('error_interno', 'Algo falló. Probá de nuevo.', 500)),
  }
  pedir.mockImplementation(async (m, r) => {
    const f = respuestas[`${m} ${r}`]
    if (f === undefined) throw new Error(`pedido inesperado: ${m} ${r}`)
    return f()
  })
  cobro = crearCobroCaja({
    audio: { ok: () => {}, error: () => {} }, modalAbierto: () => cobro.abierto, operandoEspera: () => false, esperarLecturas: async () => {},
    fijarAviso: () => {}, fijarVentaAviso: () => {}, limpiarEntradaCodigo: () => {}, vaciarYEnfocarCodigo: () => {}, abrirVentas: () => {},
  })
  await ticket.cargar()
  cobro.abierto = true
})

const fallar = async (): Promise<string | null> => {
  expect(await cobro.alConfirmarCobro(PEDIDO)).toBe(false)
  return ticket.estado.error
}

describe('error del servidor al cobrar (U-100)', () => {
  it('el mismo ticket sigue abierto: dice que no se cobró nada', async () => {
    expect(await fallar()).toBe(SIN_COBRAR)
    expect(cobro.abierto).toBe(true)
    expect(ticket.estado.venta?.id).toBe(9)
  })

  it.each([
    ['ya no hay ticket abierto', () => ({ venta: null })],
    ['en la caja hay otro ticket', () => ({ venta: ventaJSON({ id: 12 }) })],
    ['el ticket ya no está en curso', () => ({ venta: ventaJSON({ estado: 'Confirmada' }) })],
    ['hay una parte ya cobrada', () => ({ venta: ventaJSON(), pagos_parciales: [{ medio: 'QR', cuenta_cobro_id: 1, monto_centavos: 100_000 }], restante_centavos: 400_000 })],
    ['no se pudo releer', () => Promise.reject(new ErrorApi('sin_conexion', 'Sin conexión', 0))],
  ])('%s: manda a mirar Ventas', async (_, leer) => {
    respuestas[TICKET] = leer
    expect(await fallar()).toBe(DUDA)
  })

  it('un rechazo con su motivo se muestra como viene', async () => {
    respuestas[COBRAR] = () => Promise.reject(new ErrorApi('sin_stock', 'No hay stock.', 409))
    expect(await fallar()).toBe('No hay stock.')
  })

  // Revisor de dinero: con tarjeta o transferencia a mano el cliente ya pagó cuando se confirma. «No se cobró nada»
  // invitaría a pasarle la tarjeta otra vez (RF-77; nunca reintentar un cobro a ciegas).
  it.each([
    ['tarjeta a mano', [{ medio: 'TARJETA' as const, montoCentavos: TOTAL, cuentaCobroId: 3, marcaTarjeta: 'Visa', cuotas: 1 }]],
    ['transferencia a mano', [{ medio: 'TRANSFERENCIA' as const, montoCentavos: TOTAL, cuentaCobroId: 3 }]],
    ['mixto con efectivo y tarjeta', [{ medio: 'EFECTIVO' as const, montoCentavos: 100_000, efectivoRecibidoCentavos: 100_000 }, { medio: 'TARJETA' as const, montoCentavos: 400_000, cuentaCobroId: 3, marcaTarjeta: 'Visa', cuotas: 1 }]],
  ])('%s: no dice «No se cobró nada»; dice que la venta no quedó anotada y que no le cobren de nuevo', async (_, pagos) => {
    expect(await cobro.alConfirmarCobro({ pagos } as never)).toBe(false)
    expect(ticket.estado.error).toBe('Algo salió mal: la venta no quedó anotada. Si el cliente ya pagó, no le cobres otra vez; probá de nuevo.')
  })

  it('fiado solo: no se cobró nada', async () => {
    expect(await cobro.alConfirmarCobro({ pagos: [{ medio: 'FIADO' as const, montoCentavos: TOTAL }] } as never)).toBe(false)
    expect(ticket.estado.error).toBe(SIN_COBRAR)
  })
})
