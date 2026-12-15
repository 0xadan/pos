// Llamadas del informe y de consultar ventas (T-PC1-22).
// API fijada:
//   lib/informesApi.ts: crearClienteInformes(api) →
//     ventas({desde, hasta}): Promise<InformeVentas>   (campos en camelCase)
//     urlCsv(vista: 'dia'|'medio'|'producto'|'rubro', {desde, hasta}): string
//   lib/devolucionesApi.ts: listarVentas({desde?, hasta?, numeroTicket?, limite?})
//     y reimprimirVenta(id): Promise<unknown>
import { describe, expect, it, vi } from 'vitest'
import type { Api } from './api'
import { crearClienteDevoluciones } from './devolucionesApi'
import { crearClienteInformes } from './informesApi'

const PERIODO = { desde: '2026-12-01', hasta: '2026-12-07' }

function falsa(respuesta: unknown) {
  const pedir = vi.fn().mockResolvedValue(respuesta)
  return { pedir, api: { pedir } as unknown as Api }
}

describe('informesApi (RF-64, CP-42, HU-19)', () => {
  it('pide el período y pasa la respuesta a camelCase, sin recalcular importes', async () => {
    const { pedir, api } = falsa({
      tickets: 2,
      ventas_centavos: 1_000_000,
      devoluciones_centavos: 300_000,
      neto_centavos: 700_000,
      ticket_promedio_centavos: 500_000,
      ticket_promedio_pesos: 5000,
      dias: [{ fecha: '2026-12-07', tickets: 2, ventas_centavos: 1_000_000, devoluciones_centavos: 300_000, neto_centavos: 700_000 }],
      medios: [{ medio: 'SENAS_ENVASES', monto_centavos: -150_000 }],
      productos: [{ producto_id: null, nombre: 'Jamón', cantidad_milesimas: 250, unidad: 'kg', monto_centavos: 700_000 }],
      rubros: [{ rubro_id: 3, nombre: 'Fiambrería', monto_centavos: 700_000 }],
    })
    const inf = await crearClienteInformes(api).ventas(PERIODO)
    expect(pedir.mock.calls[0].slice(0, 2)).toEqual(['GET', '/api/informes/ventas?desde=2026-12-01&hasta=2026-12-07'])
    expect(inf).toEqual({
      tickets: 2,
      ventasCentavos: 1_000_000,
      devolucionesCentavos: 300_000,
      netoCentavos: 700_000,
      ticketPromedioCentavos: 500_000,
      ticketPromedioPesos: 5000,
      dias: [{ fecha: '2026-12-07', tickets: 2, ventasCentavos: 1_000_000, devolucionesCentavos: 300_000, netoCentavos: 700_000 }],
      medios: [{ medio: 'SENAS_ENVASES', montoCentavos: -150_000 }],
      productos: [{ productoId: null, nombre: 'Jamón', cantidadMilesimas: 250, unidad: 'kg', montoCentavos: 700_000 }],
      rubros: [{ rubroId: 3, nombre: 'Fiambrería', montoCentavos: 700_000 }],
    })
  })

  it.each(['dia', 'medio', 'producto', 'rubro'] as const)('URL del CSV de la vista %s (mismo origen)', (vista) => {
    const url = crearClienteInformes(falsa({}).api).urlCsv(vista, PERIODO)
    expect(url).toBe(`/api/informes/ventas.csv?vista=${vista}&desde=2026-12-01&hasta=2026-12-07`)
  })
})

describe('devolucionesApi: consultar y reimprimir (RF-47)', () => {
  it('lista con período y número de ticket', async () => {
    const { pedir, api } = falsa({ ventas: [] })
    await crearClienteDevoluciones(api).listarVentas({ ...PERIODO, numeroTicket: 15, limite: 25 })
    const [metodo, ruta] = pedir.mock.calls[0] as [string, string]
    expect(metodo).toBe('GET')
    const u = new URL(ruta, 'http://x')
    expect(u.pathname).toBe('/api/ventas')
    expect(Object.fromEntries(u.searchParams)).toEqual({ ...PERIODO, numero_ticket: '15', limite: '25' })
  })

  it('reimprime la venta elegida con un POST', async () => {
    const { pedir, api } = falsa({ numero_ticket: 15 })
    await crearClienteDevoluciones(api).reimprimirVenta(42)
    expect(pedir.mock.calls[0].slice(0, 2)).toEqual(['POST', '/api/ventas/42/reimprimir'])
  })
})
