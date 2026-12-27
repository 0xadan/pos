// Propuesta 0160, punto 3: sin el cartel ámbar; la frase es el renglón chico de la tarjeta «Para revisar».
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'

const cobros = vi.hoisted(() => ({ lista: [] as unknown[] }))
vi.mock('../stores/cobrosRecibidos.svelte', () => ({
  cobrosRecibidos: {
    get estado() {
      return {
        cobros: cobros.lista,
        cuentas: [{ cuentaCobroId: 1, cuentaNombre: 'Almacén MP', verCobros: true, rubroId: null, estadoConsulta: 'OK', ultimaConsultaEn: null }],
        cargado: true,
        cargando: false,
        actualizando: false,
        error: null,
        pedidas: [],
        resaltados: [],
        ampliado: false,
      }
    },
    cargar: vi.fn(),
  },
}))

const cobro = (id: number) => ({
  id,
  cuentaCobroId: 1,
  cuentaNombre: 'Almacén MP',
  estado: 'Recibido',
  pagoId: null,
  montoCentavos: 350_000,
  montoDevueltoCentavos: 0,
  fechaPago: new Date().toISOString(),
  tipo: 'TRANSFERENCIA_CVU',
  operacionId: '1',
  comprobante: null,
  motivoARevisar: null,
  fiados: [],
  tickets: [],
})

describe('Cobros recibidos: «para revisar»', () => {
  it.each([
    [1, 'Entró a Mercado Pago y no coincide con ninguna venta.'],
    [2, 'Entraron a Mercado Pago y no coinciden con ninguna venta.'],
  ])('con %i, la frase va en la tarjeta y no hay cartel', async (n, frase) => {
    cobros.lista = Array.from({ length: n }, (_, i) => cobro(i + 1))
    const { default: Vista } = await import('./CobrosRecibidos.svelte')
    const h = render(Vista).body
    expect(h).toContain(frase)
    expect(h).not.toMatch(/\d cobros? para revisar\./)
  })
})
