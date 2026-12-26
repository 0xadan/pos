// I17 (RF-80, RN-23): la caja relee los cobros recibidos cuando un cobro, un pago de cuenta o el Cierre Z los cambia.
import { beforeEach, describe, expect, it, vi } from 'vitest'

const m = vi.hoisted(() => ({ releerTrasCobro: vi.fn(), releerTrasCierre: vi.fn(), cobrar: vi.fn(), avisarBien: vi.fn() }))
vi.mock('./cobrosRecibidos.svelte', () => ({ cobrosRecibidos: { releerTrasCobro: m.releerTrasCobro, releerTrasCierre: m.releerTrasCierre } }))
vi.mock('./sesion.svelte', () => ({ api: {}, sesion: {}, enganches: {} }))
vi.mock('./espera.svelte', () => ({ espera: { cargar: vi.fn(async () => {}) } }))
vi.mock('./turno.svelte', () => ({ turno: { cargar: vi.fn(async () => {}) } }))
vi.mock('./ticket.svelte', () => ({
  ticket: { estado: { venta: null, codigoError: null }, cobrar: m.cobrar, refrescarSiCliente: vi.fn(async () => {}) },
}))

import { crearCobroCaja, type DepsCobroCaja } from './cobroCaja.svelte'
import { crearOperacionesCaja, type DepsOperacionesCaja } from './operacionesCaja.svelte'

const nada = () => {}
const cobro = () =>
  crearCobroCaja({ fijarVentaAviso: nada, limpiarEntradaCodigo: nada, vaciarYEnfocarCodigo: nada } as unknown as DepsCobroCaja)
const ops = () => crearOperacionesCaja({ modales: { avisarBien: m.avisarBien }, entrada: {}, vaciarCampoCodigo: nada } as unknown as DepsOperacionesCaja)

beforeEach(() => vi.clearAllMocks())

describe('releer los cobros recibidos', () => {
  it('al anotar un cobro a mano; si el cobro falla, no', async () => {
    const pedido = { pagos: [{ medio: 'TRANSFERENCIA', montoCentavos: 400_000, cuentaCobroId: 1 }] } as never
    m.cobrar.mockResolvedValueOnce(null)
    expect(await cobro().alConfirmarCobro(pedido)).toBe(false)
    expect(m.releerTrasCobro).not.toHaveBeenCalled()
    m.cobrar.mockResolvedValueOnce({ venta: { id: 3, numeroTicket: 3, totalFinalCentavos: 400_000 }, pagos: [], vueltoCentavos: 0 })
    expect(await cobro().alConfirmarCobro(pedido)).toBe(true)
    expect(m.releerTrasCobro).toHaveBeenCalledTimes(1)
  })

  it('al registrar un cobro de cuenta', async () => {
    await ops().alCobrarCC({ cliente: { id: 7 }, pago: { medio: 'TRANSFERENCIA' } })
    expect(m.releerTrasCobro).toHaveBeenCalledTimes(1)
    expect(m.avisarBien).toHaveBeenCalledWith({ titulo: 'Cobro anotado.', texto: '', hecho: true }) // no es una advertencia
  })

  it('al cerrar el Z, con las facturas que pidió', () => {
    ops().alCerrarZ({ ticketsEnEspera: 0, facturasDeCobros: { pedidas: 2, montoCentavos: 800_000, aRevisar: 1 } } as never)
    expect(m.releerTrasCierre).toHaveBeenCalledWith(2)
  })
})
