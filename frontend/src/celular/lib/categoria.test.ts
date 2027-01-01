// RF-95, RF-14, RN-30 @AND-2 T-NUE-159: la oferta por categoría en el celular. Sin sistema no se aplica (llega en
// `no_aplican`, sin lámina nueva: lista de la tanda 22) y con sistema nunca se muestra a «$0».
import { describe, expect, it } from 'vitest'
import type { Api } from '../../lib/api'
import type { ApiCelular } from './apiCelular'
import { noAplicanDe, vigenciaNoAplica, type Copia } from './copia'
import { crearClienteOfertas, nombreOferta } from './ofertasCelular'

// Jueves 31/12/2026 a las 15 de Buenos Aires.
const AHORA = new Date('2026-12-31T18:00:00Z')
const LACTEOS = { id: 12, titulo: 'Lácteos 10 % menos', vigencia_desde: '2026-12-01T03:00:00.000Z', vigencia_hasta: '2027-02-01T02:59:59.999Z', dias_semana: [2, 4] }

describe('sin sistema', () => {
  // Guarda: la lista de la tanda 22 ya la dice con su texto.
  it('«Lácteos 10 % menos», «Martes y jueves · hasta el 31/01», y el motor no la recibe', () => {
    const copia: Copia = {
      meta: { version: 2, cursor: null, rol: 'CAJERO', cuando: 1, entera: 1 },
      productos: new Map(),
      partes: { rubros: [], categorias: [], proveedores: [], ofertas: [], cuentas: [], clientes: [], vendedores: [], comoVende: null, no_aplican: [LACTEOS] },
    }
    const [o] = noAplicanDe(copia, AHORA)
    expect(o.titulo).toBe('Lácteos 10 % menos')
    expect(vigenciaNoAplica(o)).toBe('Martes y jueves · hasta el 31/01')
    expect(copia.partes.ofertas).toEqual([])
  })
})

describe('las ofertas del celular', () => {
  it('un borrador por categoría llega sin precio: se muestra su título, nunca a $0', async () => {
    const cruda = {
      id: 12, titulo: 'Lácteos', tipo: 'CATEGORIA', producto_id: null, producto_nombre: 'Lácteos', pesable: false, precio_centavos: 0,
      cantidad_minima: null, vigencia_desde: LACTEOS.vigencia_desde, vigencia_hasta: LACTEOS.vigencia_hasta, dias_semana: [],
      armada_por: null, editable: false, precio_normal_centavos: 0, costo_total_centavos: 0, bajo_minimo: false,
    }
    const api = { pedir: (async () => ({ ofertas: [cruda] })) as Api['pedir'] } as Pick<ApiCelular, 'pedir'>
    const [o] = await crearClienteOfertas(api, () => 'clave').listar()
    expect(nombreOferta(o)).toBe('Lácteos')
  })
})
