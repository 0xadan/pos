// Auditoría de caja: carreras de apertura (un modal abierto mientras otro cargaba) y limpiarError
// sin tocar el multiplicador. RN-15.
import { describe, expect, it, vi } from 'vitest'
import { crearEntradaCaja } from './entradaCaja.svelte'
import { crearOperacionesCaja } from './operacionesCaja.svelte'
import { ticket } from './ticket.svelte'
import type { ModalesCaja } from './modalesCaja.svelte'
import type { CobroCaja } from './cobroCaja.svelte'
import type { EntradaCaja } from './entradaCaja.svelte'

function modalesFalsos(): ModalesCaja & { abierto: boolean } {
  return { abierto: false, avisoCaja: null, cobroCCAbierto: false } as unknown as ModalesCaja & { abierto: boolean }
}

describe('abrirModalCobroCC: revalida después de cargar las cuentas', () => {
  it('si mientras cargaba se abrió otro modal, no abre el de cobro de cuenta', async () => {
    const modales = modalesFalsos()
    let soltar: () => void = () => {}
    const cobro = { recargarCuentas: vi.fn(() => new Promise<void>((r) => (soltar = r))) } as unknown as CobroCaja
    const ops = crearOperacionesCaja({
      audio: { error() {} }, modales, entrada: {} as EntradaCaja, cobro,
      esperarLecturas: async () => {}, vaciarCampoCodigo() {}, enfocarCodigo() {}, enfocarCampo() {},
    })
    const p = ops.abrirModalCobroCC()
    modales.abierto = true // Alt+W y enseguida R
    soltar()
    await p
    expect(modales.cobroCCAbierto).toBe(false)
  })

  it('sin otro modal, lo abre', async () => {
    const modales = modalesFalsos()
    const cobro = { recargarCuentas: vi.fn(async () => {}) } as unknown as CobroCaja
    const ops = crearOperacionesCaja({
      audio: { error() {} }, modales, entrada: {} as EntradaCaja, cobro,
      esperarLecturas: async () => {}, vaciarCampoCodigo() {}, enfocarCodigo() {}, enfocarCampo() {},
    })
    await ops.abrirModalCobroCC()
    expect(modales.cobroCCAbierto).toBe(true)
  })
})

describe('enviarCodigoActual: revalida después de consultar el código', () => {
  async function armar(abrirDurante: boolean) {
    const modales = modalesFalsos()
    const entrada = crearEntradaCaja({ audio: { error() {} }, modales, enfocarCampo() {} })
    vi.spyOn(ticket, 'consultarCodigo').mockImplementation(async () => {
      if (abrirDurante) modales.abierto = true
      return { tipo: 'generico', producto: { codigoGenerico: '01', nombre: 'Varios' } } as never
    })
    entrada.entradaCodigo = '01'
    await entrada.enviarCodigoActual()
    return entrada
  }

  it('con otro modal abierto no abre el genérico', async () => {
    const e = await armar(true)
    expect(e.genericoPendiente).toBeNull()
  })

  it('sin otro modal abre el genérico', async () => {
    const e = await armar(false)
    expect(e.genericoPendiente).toBe('01')
  })
})

describe('ticket.limpiarError', () => {
  it('borra el error pero conserva el multiplicador', () => {
    ticket.fijarMultiplicador(3)
    ticket.limpiarError()
    expect(ticket.estado.multiplicador).toBe(3)
    expect(ticket.estado.error).toBeNull()
    ticket.limpiarEntrada()
    expect(ticket.estado.multiplicador).toBe(1)
  })
})
