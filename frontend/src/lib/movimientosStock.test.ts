// RF-19, CP-94 (T-NUE-137, propuesta 0133): textos, signo y carga de los movimientos de stock de un producto.
import { describe, expect, it } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import { rotuloAccion } from './auditoriaVista'
import type { ClienteStock, FiltroMovimientos, MovimientoStock, PaginaMovimientos } from './stockApi'
import { cambioMovimiento, crearCargaMovimientos, quedoMovimiento, quePaso } from './movimientosStock.svelte'

const base: MovimientoStock = {
  id: 1, fechaHora: '2026-12-24T23:15:00Z', tipo: 'AJUSTE', deltaMilesimas: -2_000, stockNuevoMilesimas: 28_000,
  usuario: 'Dueño', numeroTicket: null, compraNumero: null, proveedor: null, motivo: null,
}
const mov = (o: Partial<MovimientoStock>): MovimientoStock => ({ ...base, ...o })

describe('quePaso (RF-19)', () => {
  it.each<[Partial<MovimientoStock>, string]>([
    [{ tipo: 'VENTA', numeroTicket: 1532 }, 'Venta, ticket 1532'],
    [{ tipo: 'VENTA' }, 'Venta'],
    [{ tipo: 'DEVOLUCION', numeroTicket: 1532 }, 'Devolución, ticket 1532'],
    [{ tipo: 'COMPRA', compraNumero: '0001-48', proveedor: 'Distribuidora Sur' }, 'Compra 0001-48, Distribuidora Sur'],
    [{ tipo: 'COMPRA', proveedor: 'Distribuidora Sur' }, 'Compra sin factura, Distribuidora Sur'],
    [{ tipo: 'COMPRA_ANULADA', compraNumero: '0001-48', proveedor: 'Distribuidora Sur' }, 'Compra anulada 0001-48, Distribuidora Sur'],
    [{ tipo: 'COMPRA_ANULADA' }, 'Compra anulada sin factura'],
    [{ tipo: 'MERMA', motivo: 'Vencido' }, 'Baja: «Vencido»'],
    [{ tipo: 'CONSUMO_INTERNO', motivo: 'Uso del local' }, 'Consumo interno: «Uso del local»'],
    [{ tipo: 'AJUSTE', motivo: 'Conté el estante' }, 'Ajuste: «Conté el estante»'],
    [{ tipo: 'STOCK_INICIAL' }, 'Stock inicial'],
    [{ tipo: 'OTRA_COSA' }, 'Otro movimiento'],
  ])('%o → %s', (o, texto) => expect(quePaso(mov(o))).toBe(texto))
})

describe('cantidades con signo (RF-19)', () => {
  it('por unidad: «−2 u.», «+1.200 u.» y lo que quedó', () => {
    expect(cambioMovimiento(mov({}), false)).toBe('−2 u.')
    expect(cambioMovimiento(mov({ deltaMilesimas: 1_200_000 }), false)).toBe('+1.200 u.')
    expect(cambioMovimiento(mov({ deltaMilesimas: 1_000 }), false)).toBe('+1 u.')
    expect(quedoMovimiento(mov({}), false)).toBe('28 u.')
    expect(quedoMovimiento(mov({ stockNuevoMilesimas: -1_000 }), false)).toBe('−1 u.')
  })
  it('pesable: kilos con tres decimales', () => {
    expect(cambioMovimiento(mov({ deltaMilesimas: -350 }), true)).toBe('−0,350 kg')
    expect(cambioMovimiento(mov({ deltaMilesimas: 5_000 }), true)).toBe('+5,000 kg')
    expect(quedoMovimiento(mov({ stockNuevoMilesimas: 4_650 }), true)).toBe('4,650 kg')
  })
})

it('RN-21: el ajuste a mano se llama «Stock ajustado» en Auditoría', () => {
  expect(rotuloAccion('AJUSTE_STOCK')).toBe('Stock ajustado')
})

const pagina = (ids: number[], siguiente: number | null, o: Partial<PaginaMovimientos> = {}): PaginaMovimientos => ({
  nombre: 'Yerba 1kg', pesable: false, stockMilesimas: 28_000, movimientos: ids.map((id) => mov({ id })), siguienteAntesDeId: siguiente, ...o,
})

/** Cada pedido queda pendiente hasta que la prueba lo resuelve. */
function manual() {
  const pedidos: Array<[number, FiltroMovimientos]> = []
  const pend: Array<{ ok: (p: PaginaMovimientos) => void; mal: (e: unknown) => void }> = []
  const cliente: Pick<ClienteStock, 'movimientos'> = {
    movimientos(id, f) {
      pedidos.push([id, f])
      return new Promise((ok, mal) => pend.push({ ok, mal }))
    },
  }
  return { cliente, pedidos, pend }
}

describe('crearCargaMovimientos (RF-19)', () => {
  it('«Ver más» pide desde el último y suma sin repetir; un doble toque manda un solo pedido', async () => {
    const m = manual()
    const c = crearCargaMovimientos(7, m.cliente)
    const p = c.recargar()
    m.pend[0].ok(pagina([9, 8], 8))
    await p
    expect(c.vista).toMatchObject({ estado: 'listo', nombre: 'Yerba 1kg', stockMilesimas: 28_000, siguiente: 8 })
    const q = c.verMas()
    void c.verMas()
    expect(m.pedidos).toEqual([[7, { sinVentas: false }], [7, { sinVentas: false, antesDeId: 8 }]])
    m.pend[1].ok(pagina([8, 7], null))
    await q
    expect(c.vista.movimientos.map((x) => x.id)).toEqual([9, 8, 7])
    expect(c.vista.siguiente).toBeNull()
  })

  it('«Sin las ventas» vuelve a pedir y una respuesta vieja no pisa la nueva', async () => {
    const m = manual()
    const c = crearCargaMovimientos(7, m.cliente)
    const a = c.recargar()
    const b = c.filtrar('sin-ventas')
    expect(m.pedidos[1]).toEqual([7, { sinVentas: true }])
    m.pend[1].ok(pagina([5], null))
    m.pend[0].ok(pagina([9, 8], 8))
    await Promise.all([a, b])
    expect(c.vista.movimientos.map((x) => x.id)).toEqual([5])
    expect(c.vista.siguiente).toBeNull()
  })

  it('sin conexión al abrir: error; al pedir más, conserva lo que ya se ve', async () => {
    const m = manual()
    const c = crearCargaMovimientos(7, m.cliente)
    const p = c.recargar()
    m.pend[0].mal(new ErrorApi('sin_conexion', 'x', 0))
    await p
    expect(c.vista).toMatchObject({ estado: 'error', mensaje: MENSAJE_SIN_CONEXION })
    const r = c.recargar()
    m.pend[1].ok(pagina([9], 9))
    await r
    const q = c.verMas()
    m.pend[2].mal(new Error('raro'))
    await q
    expect(c.vista).toMatchObject({ estado: 'listo', errorMas: MENSAJE_GENERICO, masCargando: false, siguiente: 9 })
    expect(c.vista.movimientos).toHaveLength(1)
  })
})
