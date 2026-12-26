// Impuestos de la boleta en la compra a mano (RF-92, CP-75; T-PC6-20, tanda 4b). El cálculo es del backend: acá se
// prueba que la línea guarda aparte el precio del proveedor y el final, que se recalcula siempre desde el precio del
// proveedor (alternar el selector no compone impuestos) y que el pedido lleva el final.
import { describe, expect, it } from 'vitest'
import {
  aplicarFinales,
  aplicarPrecioFinal,
  borradorVacio,
  cambiarIvaLinea,
  ivaDeLinea,
  lineaConPrecioProveedor,
  pedidoCompra,
  pedidoImpuestos,
  precioProveedorDe,
  tienePrecioProveedor,
  totalBorrador,
  type Borrador,
  type LineaBorrador,
} from './compra'
import type { ResultadoCosto } from './costoImpuestos'
import { costoUnitarioDePack } from './dinero'
import {
  coincideConPreferencia,
  impuestosDesdePreferencia,
  impuestosPorDefecto,
  impuestosValidos,
  preferenciaDeImpuestos,
  textoFranja,
  ubicarErrorProveedor,
  type ImpuestosBoleta,
} from './impuestosBoleta'

const res = (neto: number, final: number): ResultadoCosto => ({ netoCentavos: neto, ivaCentavos: 0, otrosImpuestosCentavos: 0, finalCentavos: final })

const unidad = (id: number, costo: number): LineaBorrador => ({
  productoId: id,
  descripcion: `P${id}`,
  modo: 'UNIDAD',
  cantidadMilesimas: 1000,
  costoUnitarioCentavos: costo,
  unidadesPorPack: 1,
  packs: null,
  costoPackCentavos: null,
})

const SUMAR_21_3: ImpuestosBoleta = { modo: 'SUMAR', ivaPb: 2100, otros: '3', recordar: false }

function borrador(lineas: LineaBorrador[], impuestos: ImpuestosBoleta = SUMAR_21_3): Borrador {
  return { ...borradorVacio('k', '2026-12-18'), proveedorId: 1, lineas, impuestos }
}

describe('impuestos de la boleta en la compra (RF-92, CP-75)', () => {
  it('sin elegir nada, «Ya es el precio final» y el pedido no pide cálculo', () => {
    const b = borradorVacio('k', '2026-12-18')
    expect(b.impuestos).toEqual(impuestosPorDefecto())
    expect(pedidoImpuestos({ ...b, lineas: [unidad(1, 120_000)] })).toBeNull()
  })

  it('CP-75: un producto al 21 % y otro al 10,5 %, cada uno con su IVA y su final', () => {
    let b = borrador([lineaConPrecioProveedor(unidad(1, 0), 120_000, 120_000), lineaConPrecioProveedor(unidad(2, 0), 120_000, 120_000)])
    b = cambiarIvaLinea(b, 2, 1050)
    const p = pedidoImpuestos(b)
    expect(p).toEqual({
      productoIds: [1, 2],
      lineas: [
        { netoCentavos: 120_000, ivaPb: 2100, otrosImpuestosPb: 300 },
        { netoCentavos: 120_000, ivaPb: 1050, otrosImpuestosPb: 300 },
      ],
    })
    b = aplicarFinales(b, p!.productoIds, [res(120_000, 148_800), res(120_000, 136_200)])
    expect(b.lineas.map((l) => l.costoUnitarioCentavos)).toEqual([148_800, 136_200])
    expect(b.lineas.map((l) => l.precioProveedorCentavos)).toEqual([120_000, 120_000])
    expect(totalBorrador(b)).toBe(148_800 + 136_200)
    const cuerpo = pedidoCompra(b)
    expect(cuerpo.ok && (cuerpo.pedido.lineas as Array<Record<string, number>>).map((l) => l.costo_unitario_centavos)).toEqual([148_800, 136_200])
    // Lienzo Q-Detalle: además del final va el precio sin impuestos de cada renglón, solo para mostrarlo.
    expect(cuerpo.ok && (cuerpo.pedido.lineas as Array<Record<string, number>>).map((l) => l.neto_centavos)).toEqual([120_000, 120_000])
    const final = pedidoCompra({ ...aplicarPrecioFinal(b), impuestos: impuestosPorDefecto() })
    expect(final.ok && (final.pedido.lineas as Array<Record<string, number>>).map((l) => l.neto_centavos)).toEqual([undefined, undefined])
  })

  it('alternar «precio final» y «falta sumar» dos veces no compone impuestos', () => {
    let b = borrador([lineaConPrecioProveedor(unidad(1, 0), 120_000, 148_800)])
    expect(precioProveedorDe(b.lineas[0])).toBe(120_000)
    b = aplicarPrecioFinal(b)
    expect(b.lineas[0].costoUnitarioCentavos).toBe(120_000)
    const p = pedidoImpuestos(b)!
    expect(p.lineas[0].netoCentavos).toBe(120_000)
    b = aplicarFinales(b, p.productoIds, [res(120_000, 148_800)])
    b = aplicarPrecioFinal(b)
    b = aplicarFinales(b, p.productoIds, [res(120_000, 148_800)])
    expect(b.lineas[0]).toMatchObject({ costoUnitarioCentavos: 148_800, precioProveedorCentavos: 120_000 })
    // El pedido sigue saliendo del precio del proveedor, nunca del final.
    expect(pedidoImpuestos(b)!.lineas[0].netoCentavos).toBe(120_000)
  })

  it('cambiar el IVA de la boleta no pisa el de un producto cambiado a mano', () => {
    let b = borrador([lineaConPrecioProveedor(unidad(1, 0), 100, 100), lineaConPrecioProveedor(unidad(2, 0), 100, 100)])
    b = cambiarIvaLinea(b, 2, 1050)
    b = { ...b, impuestos: { ...b.impuestos, ivaPb: 0 } }
    expect(ivaDeLinea(b, b.lineas[0])).toBe(0)
    expect(ivaDeLinea(b, b.lineas[1])).toBe(1050)
    expect(pedidoImpuestos(b)!.lineas.map((l) => l.ivaPb)).toEqual([0, 1050])
  })

  it('poner en un producto el mismo IVA que la boleta deja de ser un IVA propio', () => {
    let b = borrador([lineaConPrecioProveedor(unidad(1, 0), 100, 100)])
    b = cambiarIvaLinea(b, 1, 1050)
    expect(b.lineas[0].ivaPropioPb).toBe(1050)
    b = cambiarIvaLinea(b, 1, 2100)
    expect(b.lineas[0].ivaPropioPb).toBeNull()
  })

  it('pack: el impuesto va sobre el importe del pack y el unitario sale de la división de siempre', () => {
    const pack: LineaBorrador = {
      productoId: 5,
      descripcion: 'Chicles',
      modo: 'PACK',
      cantidadMilesimas: 4000,
      costoUnitarioCentavos: costoUnitarioDePack(50, 2),
      unidadesPorPack: 2,
      packs: 2,
      costoPackCentavos: 50,
    }
    let b = borrador([{ ...pack, precioProveedorCentavos: 50, ivaPropioPb: null }])
    const p = pedidoImpuestos(b)!
    expect(p.lineas[0].netoCentavos).toBe(50)
    b = aplicarFinales(b, p.productoIds, [res(50, 61)])
    expect(b.lineas[0]).toMatchObject({ costoPackCentavos: 61, costoUnitarioCentavos: costoUnitarioDePack(61, 2), precioProveedorCentavos: 50 })
    const cuerpo = pedidoCompra(b)
    expect(cuerpo.ok && (cuerpo.pedido.lineas as Array<Record<string, number>>)[0].costo_pack_centavos).toBe(61)
  })

  it('una línea quitada mientras se calculaba se ignora', () => {
    const b = borrador([lineaConPrecioProveedor(unidad(2, 0), 100, 100)])
    const r = aplicarFinales(b, [1, 2], [res(100, 999), res(100, 121)])
    expect(r.lineas.map((l) => l.costoUnitarioCentavos)).toEqual([121])
  })
})

describe('línea sin precio del proveedor (RF-92)', () => {
  it('en «Falta sumar» no se recalcula desde el costo final: no hay pedido y la línea se deja como está', () => {
    const sin = unidad(1, 148_800) // sin precioProveedorCentavos: su costo ya es final
    expect(tienePrecioProveedor(sin)).toBe(false)
    const b = borrador([sin])
    expect(pedidoImpuestos(b)).toBeNull()
    expect(aplicarFinales(b, [1], [res(148_800, 999_999)]).lineas[0].costoUnitarioCentavos).toBe(148_800)
    // con una sola línea sin precio, tampoco se calculan las demás (no hay cálculo a medias)
    expect(pedidoImpuestos(borrador([sin, lineaConPrecioProveedor(unidad(2, 0), 100, 100)]))).toBeNull()
  })
})

describe('error del modal del proveedor (RF-92)', () => {
  it('se ubica por origen: uno de CUIT con «IVA» en el texto no queda pegado al selector', () => {
    const cuit = 'El CUIT es inválido: no es un responsable de IVA.'
    expect(ubicarErrorProveedor(cuit, false)).toEqual({ selector: null, pie: cuit })
    expect(ubicarErrorProveedor('Los otros impuestos van de 0 a 100 %.', true)).toEqual({ selector: 'Los otros impuestos van de 0 a 100 %.', pie: null })
    expect(ubicarErrorProveedor(null, true)).toEqual({ selector: null, pie: null })
  })
})

describe('lib/impuestosBoleta (RF-92)', () => {
  it('sin preferencia del proveedor, «Ya es el precio final»', () => {
    expect(impuestosDesdePreferencia(null)).toEqual({ modo: 'FINAL', ivaPb: 2100, otros: '0', recordar: false })
    expect(impuestosDesdePreferencia({ costoSinImpuestos: false, ivaPb: 1050, otrosImpuestosPb: 0 }).modo).toBe('FINAL')
  })

  it('con la preferencia (falta sumar, 10,5 % y 3 %), arranca así', () => {
    expect(impuestosDesdePreferencia({ costoSinImpuestos: true, ivaPb: 1050, otrosImpuestosPb: 300 })).toEqual({ modo: 'SUMAR', ivaPb: 1050, otros: '3', recordar: false })
  })

  it('otros impuestos fuera de 0 a 100 % no se pueden aplicar; en «precio final» no importa', () => {
    expect(impuestosValidos({ ...SUMAR_21_3, otros: '120' })).toBe(false)
    expect(impuestosValidos({ ...SUMAR_21_3, otros: 'abc' })).toBe(false)
    expect(impuestosValidos({ ...SUMAR_21_3, otros: '100' })).toBe(true)
    expect(impuestosValidos({ ...SUMAR_21_3, modo: 'FINAL', otros: 'abc' })).toBe(true)
  })

  it('lo que se recuerda para el proveedor', () => {
    expect(preferenciaDeImpuestos(SUMAR_21_3)).toEqual({ costoSinImpuestos: true, ivaPb: 2100, otrosImpuestosPb: 300 })
    expect(preferenciaDeImpuestos({ ...SUMAR_21_3, modo: 'FINAL' })).toMatchObject({ costoSinImpuestos: false })
    expect(preferenciaDeImpuestos({ ...SUMAR_21_3, otros: 'x' })).toBeNull()
  })

  it('textos de la franja', () => {
    expect(textoFranja(impuestosPorDefecto(), null, 'Sur')).toBe('Ya es el precio final. No se suma nada.')
    expect(textoFranja(SUMAR_21_3, null, 'Distribuidora Sur')).toBe('Falta sumar impuestos: IVA 21 % y otros impuestos 3 %.')
    const pref = { costoSinImpuestos: true, ivaPb: 2100, otrosImpuestosPb: 300 }
    expect(coincideConPreferencia(SUMAR_21_3, pref)).toBe(true)
    expect(textoFranja(SUMAR_21_3, pref, 'Distribuidora Sur')).toBe('Falta sumar impuestos: IVA 21 % y otros impuestos 3 %. Recordado para Distribuidora Sur.')
    expect(textoFranja({ ...SUMAR_21_3, ivaPb: 0, otros: '0' }, null, null)).toBe('Falta sumar impuestos: sin IVA.')
    expect(textoFranja({ ...SUMAR_21_3, ivaPb: 1050 }, pref, 'Sur')).toBe('Falta sumar impuestos: IVA 10,5 % y otros impuestos 3 %.')
  })
})
