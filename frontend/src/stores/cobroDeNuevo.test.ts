// N-36 (F-005): «Cobrar de nuevo» repite los rubros confirmados también tras recargar la página, sin guardar el documento.
// N-39: los cobros integrados dicen de qué venta son y, si ya no es la de la caja, se relee el ticket. Stores reales, API falsa.
import { beforeEach, describe, expect, it, vi } from 'vitest'

const pedir = vi.hoisted(() => vi.fn<(metodo: string, ruta: string, cuerpo?: unknown) => Promise<unknown>>())
const guardado = vi.hoisted(() => {
  const m = new Map<string, string>()
  vi.stubGlobal('sessionStorage', { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v), removeItem: (k: string) => void m.delete(k) })
  return m
})
vi.mock('./sesion.svelte', () => ({ api: { pedir }, enganches: {} }))
vi.mock('../lib/audio', () => ({ crearAudioWeb: () => ({ error: () => {}, ok: () => {} }) }))

import { ErrorApi } from '../lib/api'
import { crearCobroCaja, type CobroCaja } from './cobroCaja.svelte'
import { cobroQR } from './cobroQR.svelte'
import { ticket } from './ticket.svelte'

const QR = 'POST /api/caja/ticket/cobro-qr'
const TICKET = 'GET /api/caja/ticket'
const ventaJSON = {
  id: 9, numero_ticket: 9, turno_id: 1, estado: 'EnCurso', fecha_hora: '2026-12-27T13:00:00Z', total_bruto_centavos: 500_000, ajustes_centavos: 0,
  total_final_centavos: 500_000, unidades: 1, ultimo_item_id: 1,
  items: [{ id: 1, producto_id: 1, tipo: 'PRODUCTO', descripcion: 'Yerba', cantidad_milesimas: 1000, unidades_por_pack: 1, precio_unitario_centavos: 500_000, importe_centavos: 500_000 }],
}
const cobroJSON = (estado: string) => ({
  venta_id: 9, numero: 1, estado, cuenta_cobro_id: 3, monto_centavos: 500_000, vence_en: '2026-12-27T13:05:00Z', sin_conexion: false,
  mensaje: '', imprimir: false, medio: 'QR',
})
const PEDIDO = { cuentaCobroId: 3, montoCentavos: 500_000, imprimir: null, rubrosConfirmados: [4], receptor: { docTipo: 96 as const, docNro: '30111222', condicionIva: 5 } }

let respuestas: Record<string, () => unknown>
let avisos: (string | null)[]
const armar = (): CobroCaja =>
  crearCobroCaja({
    audio: { ok: () => {}, error: () => {} }, modalAbierto: () => false, operandoEspera: () => false, esperarLecturas: async () => {},
    fijarAviso: (t) => void avisos.push(t), fijarVentaAviso: () => {}, limpiarEntradaCodigo: () => {}, vaciarYEnfocarCodigo: () => {}, abrirVentas: () => {},
  })
const cuerpos = (): Record<string, unknown>[] => pedir.mock.calls.filter(([m, r]) => `${m} ${r}` === QR).map((c) => c[2] as Record<string, unknown>)

beforeEach(async () => {
  guardado.clear()
  avisos = []
  cobroQR.cerrar()
  ticket.establecerVenta(null)
  pedir.mockReset()
  respuestas = {
    'GET /api/caja/features': () => ({ mp_integracion_enabled: false }),
    'GET /api/cuentas-cobro': () => ({ cuentas: [] }),
    [TICKET]: () => ({ venta: ventaJSON }),
    'GET /api/caja/ticket/cobro-qr': () => ({ cobro: null }),
    [QR]: () => ({ cobro: cobroJSON('Vencido') }),
  }
  pedir.mockImplementation(async (m, r) => {
    const f = respuestas[`${m} ${r}`]
    if (f === undefined) throw new Error(`pedido inesperado: ${m} ${r}`)
    return f()
  })
  await ticket.cargar()
})

describe('cobro integrado', () => {
  it('manda la venta y, tras recargar, «Cobrar de nuevo» repite los rubros sin haber guardado el documento', async () => {
    await armar().pedirQR(PEDIDO)
    expect(cuerpos()[0].venta_id).toBe(9)
    expect([...guardado.values()].join()).not.toContain('30111222')

    const recargada = armar()
    await recargada.accionQR('otro')
    expect(cuerpos()[1]).toMatchObject({ venta_id: 9, rubros_confirmados: [4] })
  })

  it('M6: si el total cambió, «Cobrar de nuevo» no repite el monto viejo: vuelve a la caja con el aviso', async () => {
    const cobro = armar()
    await cobro.pedirQR(PEDIDO)
    expect(cobroQR.estado.cobro).not.toBeNull()
    respuestas[QR] = () => {
      throw new ErrorApi('ticket_modificado', 'El ticket cambió.', 409)
    }
    respuestas[TICKET] = () => ({ venta: { ...ventaJSON, total_final_centavos: 700_000 } })
    await cobro.accionQR('otro')
    expect(cobroQR.estado.cobro).toBeNull()
    expect(avisos.at(-1)).toBe('El ticket cambió.')
    expect(ticket.estado.venta?.totalFinalCentavos).toBe(700_000)
  })

  it('ticket_modificado: relee el ticket y devuelve el mensaje', async () => {
    const cobro = armar()
    respuestas[QR] = () => {
      throw new ErrorApi('ticket_modificado', 'El ticket cambió.', 409)
    }
    pedir.mockClear()
    expect(await cobro.pedirQR(PEDIDO)).toBe('El ticket cambió.')
    expect(pedir.mock.calls.map(([m, r]) => `${m} ${r}`)).toContain(TICKET)
  })
})
