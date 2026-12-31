// T-AND1-04 tanda 4b, RF-99 (lámina 04f §6 a §8): las listas, el detalle y los carteles.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { OfertaCelular } from '../lib/ofertasCelular'
import ListaOfertas from './ListaOfertas.svelte'
import ListaPedidos from './ListaPedidos.svelte'

const oferta: OfertaCelular = {
  id: 7, titulo: 'Yerba', tipo: 'PRECIO', productoId: 3, producto: 'Yerba', pesable: false, precio: 450_000, cantidadMinima: null,
  desde: '2026-12-30T03:00:00.000Z', hasta: '2027-01-06T02:59:59.999Z', dias: [], armadaPor: 'Marta', editable: true,
  precioNormal: 485_000, costoTotal: 362_000, bajoMinimo: false,
}

describe('Ofertas', () => {
  const lista = (ofertas: OfertaCelular[] | null, yo = 'Marta', comun = false) =>
    render(ListaOfertas, { props: { ofertas, yo, comun, franja: 'conectado', error: null, reintentar: () => {} } }).body
  it('en la vista simple: dos botones grandes y las propias en espera', () => {
    const h = lista([oferta])
    for (const t of ['Hacer una oferta', 'Imprimir carteles', 'Mis ofertas · 1', 'Yerba a $4.500,00', 'Del 30/12 al 05/01', 'Espera al Dueño']) expect(h).toContain(t)
    expect(h).not.toContain('armada por')
  })
  it('la de otro dice quién la armó', () => {
    expect(lista([oferta], 'Adan')).toContain('armada por Marta')
  })
  it('sin ninguna', () => {
    expect(lista([])).toContain('No armaste ninguna oferta')
  })
  it('en la vista común: las pestañas de Compras', () => {
    const h = lista([oferta], 'Marta', true)
    for (const t of ['Compras', 'Faltantes', 'Pedidos', 'Ofertas · 1', 'Hacer una oferta']) expect(h).toContain(t)
  })
})

describe('Pedidos', () => {
  const p = { id: 1, proveedorId: 9, proveedor: 'Maxiconsumo', armadoPor: 'Marta', cantidad: 4, total: 8_156_000 }
  const lista = (pedidos: (typeof p)[], yo = 'Marta') =>
    render(ListaPedidos, { props: { pedidos, yo, comun: false, franja: 'conectado', error: null, reintentar: () => {} } }).body
  it('proveedor, productos y costo estimado', () => {
    const h = lista([p])
    for (const t of ['Armar un pedido', 'Mis pedidos · 1', 'Maxiconsumo', '4 productos · $81.560,00', 'Espera al Dueño']) expect(h).toContain(t)
  })
  it('sin ninguno y de otro', () => {
    expect(lista([])).toContain('No armaste ningún pedido')
    expect(lista([p], 'Adan')).toContain('armado por Marta')
  })
  // RF-98 (T-AND3-06, lámina 04t §1).
  it('los enviados van primero, con lo que falta de cada uno', () => {
    const enviados = [
      { id: 4, proveedor: 'Distribuidora Sur', cantidad: 14, enviadoEn: new Date('2026-12-24T01:00:00.000Z'), recibido: false },
      { id: 5, proveedor: 'Lácteos del Oeste', cantidad: 1, enviadoEn: null, recibido: true },
    ]
    const h = render(ListaPedidos, { props: { pedidos: [p], enviados, yo: 'Marta', comun: true, franja: 'conectado', error: null, reintentar: () => {} } }).body
    for (const t of ['Para recibir · 2', '14 productos · enviado el 23/12', '#/pedidos/4/recibir', 'Recibido · falta cargar la compra', 'Mis pedidos · 1']) expect(h).toContain(t)
    expect(h.split('falta cargar la compra')).toHaveLength(2)
    expect(h.indexOf('Para recibir')).toBeLessThan(h.indexOf('Mis pedidos'))
    expect(lista([p])).not.toContain('Para recibir')
  })
})
