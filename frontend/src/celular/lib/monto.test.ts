// RF-95, RF-14, RN-18, RN-30 @AND-2 T-NUE-160, tanda 4: el descuento por monto en el celular (tanda 23 de las láminas
// de Android). Con sistema, un renglón último, sin aviso «Le faltan…»; sin sistema va en `no_aplican`.
//
// Contrato que asumen estas pruebas: ticketCelular.renglonesCelular({items, descuentoMonto?}): ItemTicket[] (junta los
// AJUSTE de MONTO en un renglón, el último, con `detalle`); detalleDe de ese renglón devuelve su «sobre …».
import { describe, expect, it } from 'vitest'
import type { Api } from '../../lib/api'
import { ventaMontoWire } from '../../lib/fixtures/ofertaMonto'
import { mapearVenta } from '../../lib/ticket'
import type { ApiCelular } from './apiCelular'
import { noAplicanDe, vigenciaNoAplica, type Copia } from './copia'
import { crearClienteOfertas, nombreOferta } from './ofertasCelular'
import { detalleDe, renglonesCelular } from './ticketCelular'

const AHORA = new Date('2027-01-01T18:00:00Z')
const MONTO = { id: 30, titulo: '5 % llevando $30.000 o más', vigencia_desde: '2026-12-15T03:00:00.000Z', vigencia_hasta: '2027-01-11T02:59:59.999Z', dias_semana: [] }

describe('con sistema', () => {
  const venta = (extra: Record<string, unknown> = {}) =>
    mapearVenta(
      ventaMontoWire({
        descuento_monto: { oferta_id: 30, descuento_pb: 500, monto_minimo_centavos: 3_000_000, base_centavos: 2_274_650, importe_centavos: -113_732 },
        ...extra,
      }),
    )

  it('«Descuento 5 % por llevar $30.000,00 o más», «sobre $22.746,50» y el importe, último', () => {
    const r = renglonesCelular(venta())
    const ultimo = r[r.length - 1]
    expect(ultimo.descripcion).toBe('Descuento 5 % por llevar $30.000,00 o más')
    expect(detalleDe(ultimo)).toBe('sobre $22.746,50')
    expect(ultimo.importeCentavos).toBe(-113_732)
    expect(r.filter((i) => i.tipo === 'AJUSTE')).toHaveLength(1)
    expect(r).toHaveLength(10)
  })

  it('sin descuento por monto, los renglones quedan como llegan', () => {
    const v = venta({ descuento_monto: null, items: ventaMontoWire().items.slice(0, 2) })
    expect(renglonesCelular(v)).toEqual(v.items)
  })
})

describe('sin sistema (RF-95)', () => {
  // Guarda: la lista de la tanda 22 ya la dice con su texto.
  it('«5 % llevando $30.000 o más», «Hasta el 10/01», y el motor no la recibe', () => {
    const copia: Copia = {
      meta: { version: 2, cursor: null, rol: 'CAJERO', cuando: 1, entera: 1 },
      productos: new Map(),
      partes: { rubros: [], categorias: [], proveedores: [], ofertas: [], cuentas: [], clientes: [], vendedores: [], comoVende: null, no_aplican: [MONTO] },
    }
    const [o] = noAplicanDe(copia, AHORA)
    expect(o.titulo).toBe('5 % llevando $30.000 o más')
    expect(vigenciaNoAplica(o)).toBe('Hasta el 10/01')
    expect(copia.partes.ofertas).toEqual([])
  })
})

describe('las ofertas del celular', () => {
  it('un borrador por monto llega sin precio: se muestra su título, nunca a $0', async () => {
    const cruda = {
      id: 30, titulo: MONTO.titulo, tipo: 'MONTO', producto_id: null, producto_nombre: 'Todo el catálogo', pesable: false, precio_centavos: 0,
      cantidad_minima: null, vigencia_desde: MONTO.vigencia_desde, vigencia_hasta: MONTO.vigencia_hasta, dias_semana: [],
      armada_por: null, editable: false, precio_normal_centavos: 0, costo_total_centavos: 0, bajo_minimo: false,
    }
    const api = { pedir: (async () => ({ ofertas: [cruda] })) as Api['pedir'] } as Pick<ApiCelular, 'pedir'>
    const [o] = await crearClienteOfertas(api, () => 'clave').listar()
    expect(nombreOferta(o)).toBe(MONTO.titulo)
  })
})
