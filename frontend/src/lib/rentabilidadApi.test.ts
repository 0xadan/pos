// T-PC5-06 tanda 1 (RF-22, RN-26): cliente de rentabilidad y mapa. Forma exacta contra los fixtures, copiados de
// rentabilidad.go; los importes siguen siendo enteros del backend, sin recálculos.
import { describe, expect, it, vi } from 'vitest'
import type { Api } from './api'
import mapaJSON from './fixtures/mapaProductos.json'
import rentJSON from './fixtures/rentabilidad.json'
import { crearClienteRentabilidad } from './rentabilidadApi'

function falsa(respuesta: unknown) {
  const pedir = vi.fn().mockResolvedValue(respuesta)
  return { pedir, api: { pedir } as unknown as Api }
}
const clon = <T>(x: T): T => JSON.parse(JSON.stringify(x)) as T

describe('rentabilidadApi', () => {
  it('pide el período y mapea campo por campo, con ids y cuotas en null', async () => {
    const { pedir, api } = falsa(rentJSON)
    const r = await crearClienteRentabilidad(api).rentabilidad({ desde: '2026-12-01', hasta: '2026-12-17' })
    expect(pedir.mock.calls[0].slice(0, 2)).toEqual(['GET', '/api/informes/rentabilidad?desde=2026-12-01&hasta=2026-12-17'])
    expect(r.desde).toBe('2026-12-01')
    expect(r.totales).toEqual({ montoCentavos: 184520000, costoCentavos: 141330000, gananciaCentavos: 43190000, comisionCentavos: 1955000, netaCentavos: 41235000 })
    expect(r.productos[2]).toEqual({
      productoId: 12, nombre: 'Yerba 1 kg', cantidadMilesimas: 42000, unidad: 'u',
      montoCentavos: 1000000, costoCentavos: 700000, gananciaCentavos: 300000, comisionCentavos: 9900, netaCentavos: 290100,
      gananciaTipo: 'real', comisionTipo: 'estimada',
    })
    expect(r.productos[3].productoId).toBeNull()
    expect(r.rubros[1].rubroId).toBeNull()
    expect(r.rubros[0]).toMatchObject({ rubroId: 3, nombre: 'Fiambrería', gananciaTipo: 'real', comisionTipo: 'ninguna' })
    expect(r.comisionesAparte).toEqual({ cuentaCorrienteCentavos: 120000, cobrosRecibidosCentavos: 0, ventasSinProductosCentavos: 18000 })
    expect(r.avisos[0]).toEqual({ cuentaCobroId: 1, cuenta: 'Almacén MP', medio: 'TARJETA', cuotas: 3, mensaje: rentJSON.avisos[0].mensaje })
    expect(r.avisos[1].cuotas).toBeNull()
  })

  it('el mapa pide ?dias= y mapea los productos y los umbrales', async () => {
    const { pedir, api } = falsa(mapaJSON)
    const m = await crearClienteRentabilidad(api).mapa(60)
    expect(pedir.mock.calls[0].slice(0, 2)).toEqual(['GET', '/api/informes/mapa-productos?dias=60'])
    expect(m.dias).toBe(30)
    expect(m.ticketPromedioCentavos).toBe(450000)
    expect(m.umbrales).toEqual({ margenAltoPb: 2500, margenBajoPb: 1500, ganchoTicketFactorPb: 10000, frecuenciaCortePb: 5000, inmovilizadoAltaDias: 30 })
    expect(m.productos[0]).toEqual({
      productoId: 7, nombre: 'Queso cremoso', categoria: 'ESTRELLA', tickets: 212, montoCentavos: 68400000, netaCentavos: 19836000,
      margenNetoPb: 2900, ticketPromedioCentavos: 322641, gananciaTipo: 'real', comisionTipo: 'real',
    })
    expect(m.productos).toHaveLength(mapaJSON.productos.length)
    expect(m.avisos).toEqual([])
  })

  it('un importe no entero hace tirar el pedido', async () => {
    const mala = clon(rentJSON)
    mala.productos[0].neta_centavos = 2901.5
    await expect(crearClienteRentabilidad(falsa(mala).api).rentabilidad({ desde: 'a', hasta: 'b' })).rejects.toThrow()
    const malaMapa = clon(mapaJSON)
    malaMapa.productos[0].margen_neto_pb = 29.5
    await expect(crearClienteRentabilidad(falsa(malaMapa).api).mapa(30)).rejects.toThrow()
  })

  it('un tipo desconocido tira el pedido', async () => {
    const mala = clon(rentJSON)
    mala.productos[0].comision_tipo = 'rara'
    await expect(crearClienteRentabilidad(falsa(mala).api).rentabilidad({ desde: 'a', hasta: 'b' })).rejects.toThrow()
  })
})
