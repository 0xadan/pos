// RN-15 (auditoría 2026-12-26, U-003): lo que salió bien en la caja se avisa como buena noticia (verde), no como
// advertencia. Lo que no salió, o ya estaba hecho, sigue como aviso común.
import { beforeEach, describe, expect, it, vi } from 'vitest'

const pedir = vi.hoisted(() => vi.fn<(metodo: string, ruta: string) => Promise<unknown>>())
vi.mock('./sesion.svelte', () => ({ api: { pedir } }))
vi.mock('../lib/audio', () => ({ crearAudioWeb: () => ({ error: () => {}, ok: () => {} }) }))

import type { VentaTicket } from '../lib/ticket'
import type { ResultadoDevolucion } from '../lib/devolucionesApi'
import { crearOperacionesCaja, type DepsOperacionesCaja } from './operacionesCaja.svelte'
import { ticket } from './ticket.svelte'

const venta = (id: number): VentaTicket => ({
  id, numeroTicket: id, turnoId: 1, estado: 'EnCurso', fechaHora: '2026-12-25T13:00:00.000Z', totalBrutoCentavos: 100, ajustesCentavos: 0,
  totalFinalCentavos: 100, unidades: 1, ultimoItemId: 1,
  items: [{ id: 1, productoId: 1, tipo: 'PRODUCTO', descripcion: 'Yerba', cantidadMilesimas: 1000, unidadesPorPack: 1, precioUnitarioCentavos: 100, importeCentavos: 100 }],
})

function armar() {
  const avisarBien = vi.fn()
  const modales = { avisoCaja: null as string | null, avisarBien, cancelarAbierto: true, modalSenaEnvase: {}, operandoDevoluciones: true, abierto: false }
  const deps = {
    audio: { error: () => {} }, modales, entrada: { entradaCodigo: '' }, cobro: {}, esperarLecturas: async () => {},
    vaciarCampoCodigo: () => {}, enfocarCodigo: () => {}, enfocarCampo: () => {},
  } as unknown as DepsOperacionesCaja
  return { ops: crearOperacionesCaja(deps), modales, avisarBien }
}
const BUENO = (titulo: string) => ({ titulo, texto: '', hecho: true })

describe('avisos de lo que salió bien', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    pedir.mockReset()
  })

  it('cancelar el ticket con motivo avisa «Ticket cancelado.» en verde', async () => {
    vi.spyOn(ticket, 'cancelar').mockResolvedValue(venta(9))
    const { ops, modales, avisarBien } = armar()
    await ops.confirmarCancelacion('Se arrepintió')
    expect(avisarBien).toHaveBeenCalledWith(BUENO('Ticket cancelado.'))
    expect(modales.cancelarAbierto).toBe(false)
  })

  it('si no se pudo cancelar no avisa nada bueno', async () => {
    vi.spyOn(ticket, 'cancelar').mockResolvedValue(null)
    const { ops, avisarBien } = armar()
    await ops.confirmarCancelacion('Se arrepintió')
    expect(avisarBien).not.toHaveBeenCalled()
  })

  it('devolver un envase o una seña avisa en verde; si ya estaba devuelto, es un aviso común', () => {
    const { ops, modales, avisarBien } = armar()
    ops.alDevolverSenaEnvase({ repetida: false, devolucion: { tipo: 'ENVASE', montoCentavos: 50000 } } as unknown as ResultadoDevolucion)
    expect(avisarBien).toHaveBeenCalledWith(BUENO('Envase devuelto: $500.'))
    expect(modales.avisoCaja).toBeNull()

    avisarBien.mockClear()
    ops.alDevolverSenaEnvase({ repetida: true, devolucion: { tipo: 'ENVASE', montoCentavos: 50000 } } as unknown as ResultadoDevolucion)
    expect(avisarBien).not.toHaveBeenCalled()
    expect(modales.avisoCaja).not.toBeNull()
  })
})
