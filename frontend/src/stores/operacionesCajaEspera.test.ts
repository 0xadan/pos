// RF-02, RN-15, CP-98 (propuesta 0138): Enter sobre «Este ticket» se comporta como F3 y solo guarda el que se veía marcado.
import { beforeEach, describe, expect, it, vi } from 'vitest'

const pedir = vi.hoisted(() => vi.fn<(metodo: string, ruta: string) => Promise<unknown>>())
vi.mock('./sesion.svelte', () => ({ api: { pedir } }))
vi.mock('../lib/audio', () => ({ crearAudioWeb: () => ({ error: () => {}, ok: () => {} }) }))

import { ErrorApi } from '../lib/api'
import type { VentaTicket } from '../lib/ticket'
import { espera } from './espera.svelte'
import { crearOperacionesCaja, type DepsOperacionesCaja } from './operacionesCaja.svelte'
import { ticket } from './ticket.svelte'

const COBRO_PARCIAL = 'Ya se cobró una parte de esta venta.'
const PAUSAR = '/api/caja/ticket/espera'

const venta = (id: number): VentaTicket => ({
  id, numeroTicket: id, turnoId: 1, estado: 'EnCurso', fechaHora: '2026-12-25T13:00:00.000Z', totalBrutoCentavos: 100, ajustesCentavos: 0,
  totalFinalCentavos: 100, unidades: 1, ultimoItemId: 1,
  items: [{ id: 1, productoId: 1, tipo: 'PRODUCTO', descripcion: 'Yerba', cantidadMilesimas: 1000, unidadesPorPack: 1, precioUnitarioCentavos: 100, importeCentavos: 100 }],
})

function armar(esperarLecturas: () => Promise<void> = async () => {}) {
  const modales = { avisoCaja: null as string | null }
  const deps = {
    audio: { error: () => {} }, modales, entrada: { entradaCodigo: '' }, cobro: {}, esperarLecturas,
    vaciarCampoCodigo: () => {}, enfocarCodigo: () => {}, enfocarCampo: () => {},
  } as unknown as DepsOperacionesCaja
  return { ops: crearOperacionesCaja(deps), modales }
}
const pausas = (): number => pedir.mock.calls.filter(([, ruta]) => ruta === PAUSAR).length

describe('Enter sobre «Este ticket»', () => {
  beforeEach(async () => {
    espera.limpiar()
    pedir.mockReset()
    pedir.mockImplementation(async (_metodo, ruta) => {
      if (ruta === '/api/caja/espera') return { tickets: [], cantidad: 0 }
      throw new ErrorApi('cobro_parcial', COBRO_PARCIAL, 409)
    })
    ticket.establecerVenta(venta(9))
    await espera.abrir()
  })

  it('con un pago hecho avisa lo mismo que F3 y no toca el ticket; la ventana queda abierta', async () => {
    const { ops, modales } = armar()
    await ops.confirmarEspera()
    expect(pausas()).toBe(1)
    expect(modales.avisoCaja).toBe(COBRO_PARCIAL)
    expect(espera.estado.abierto).toBe(true)
    expect(ticket.estado.venta?.id).toBe(9)

    modales.avisoCaja = null
    await ops.pausarTicket() // F3
    expect(pausas()).toBe(2)
    expect(modales.avisoCaja).toBe(COBRO_PARCIAL)
    expect(ticket.estado.venta?.id).toBe(9)
  })

  it('si una lectura en curso cambia el ticket, no guarda ninguno', async () => {
    for (const nuevo of [venta(10), null]) {
      ticket.establecerVenta(venta(9))
      const { ops } = armar(async () => ticket.establecerVenta(nuevo))
      await ops.confirmarEspera()
      expect(pausas()).toBe(0)
      expect(espera.estado.abierto).toBe(true)
      expect(ops.operandoEspera).toBe(false)
    }
  })
})
