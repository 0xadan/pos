// Impuestos de la boleta leída (RF-92, CP-75; T-PC6-20, tanda 4b). El precio leído se toma como precio del proveedor;
// la propuesta (lo que se confirma) lleva siempre el costo FINAL que calculó el backend, y reabrir la revisión o
// alternar el selector no compone impuestos. Sin aritmética de impuestos en el cliente.
import { describe, expect, it } from 'vitest'
import {
  abrirEdicion,
  aplicarFinalesBoleta,
  aplicarPrecioFinalBoleta,
  cambiarImpuestosBoleta,
  elegirProducto,
  estadoInicial,
  ivaDeLineaBoleta,
  listoLinea,
  pedidoConfirmarBoleta,
  contarTildadas,
  agregarLineaBoleta,
  sumaLeida,
  pedidoImpuestosBoleta,
  tildar,
  type EstadoBoleta,
} from './boleta'
import type { Lectura, LineaLeida } from './boletaApi'
import type { ResultadoCosto } from './costoImpuestos'
import { costoUnitarioDePack } from './dinero'
import type { ImpuestosBoleta } from './impuestosBoleta'

const SUMAR: ImpuestosBoleta = { modo: 'SUMAR', ivaPb: 2100, otros: '3', recordar: false }
const res = (final: number): ResultadoCosto => ({ netoCentavos: 0, ivaCentavos: 0, otrosImpuestosCentavos: 0, finalCentavos: final })

const unidad = (id: number, costo: number): LineaLeida =>
  ({
    indice: id,
    descripcion: `L${id}`,
    codigo: null,
    precioTexto: '1.200',
    cantidadTexto: '1',
    packTexto: null,
    unidadPack: null,
    precioCostoCentavos: costo,
    cantidadMilesimas: 1000,
    confianza: 95,
    dudosa: false,
    tildable: true,
    motivos: [],
    producto: { id, nombre: `Prod ${id}`, tipo: 'NORMAL', categoriaId: 1 },
    candidatos: [],
    propuesta: { modo: 'UNIDAD', cantidadMilesimas: 1000, costoUnitarioCentavos: costo, packs: 0, unidadesPorPack: 1, costoPackCentavos: 0 },
    revision: null,
  }) as unknown as LineaLeida

const pack = (id: number, costoPack: number): LineaLeida =>
  ({
    ...unidad(id, costoUnitarioDePack(costoPack, 2)),
    propuesta: { modo: 'PACK', cantidadMilesimas: 4000, costoUnitarioCentavos: costoUnitarioDePack(costoPack, 2), packs: 2, unidadesPorPack: 2, costoPackCentavos: costoPack },
  }) as unknown as LineaLeida

function estadoCon(...ls: LineaLeida[]): EstadoBoleta {
  const lectura = { boletaToken: 'tok', proveedorId: 7, lineas: ls, descartadas: 0, yaCargada: null, lecturasRestantesHoy: 20 } as unknown as Lectura
  const e = estadoInicial(lectura, '2026-12-18', 'k')
  cambiarImpuestosBoleta(e, SUMAR)
  return e
}

const campos = (costo: string) => ({ modo: 'UNIDAD' as const, cantidad: '1', costo, unidadesPorPack: '' })

describe('boleta con impuestos (RF-92, CP-75)', () => {
  it('arranca en «Ya es el precio final» y el precio leído queda como precio del proveedor', () => {
    const e = estadoInicial({ boletaToken: 't', proveedorId: 7, lineas: [unidad(1, 120_000)], descartadas: 0, yaCargada: null, lecturasRestantesHoy: 1 } as unknown as Lectura, 'h', 'k')
    expect(e.impuestos.modo).toBe('FINAL')
    expect(e.lineas[0].precioProveedorCentavos).toBe(120_000)
    expect(pedidoImpuestosBoleta(e)).toBeNull()
  })

  it('«Falta sumar»: el pedido lleva el precio leído de cada línea y su IVA; el final entra en la propuesta y se confirma', () => {
    const e = estadoCon(unidad(1, 120_000), unidad(2, 120_000))
    // el segundo producto va al 10,5 % (se edita sin cambiar el precio)
    const r = listoLinea(e, 1, campos('1200'), 1050)
    expect(r.ok).toBe(true)
    const p = pedidoImpuestosBoleta(e)!
    expect(p.indices).toEqual([0, 1])
    expect(p.lineas).toEqual([
      { netoCentavos: 120_000, ivaPb: 2100, otrosImpuestosPb: 300 },
      { netoCentavos: 120_000, ivaPb: 1050, otrosImpuestosPb: 300 },
    ])
    expect(aplicarFinalesBoleta(e, p.indices, [res(148_800), res(136_200)])).toEqual([0, 1])
    expect(e.lineas.map((l) => l.propuesta?.costoUnitarioCentavos)).toEqual([148_800, 136_200])
    e.lineas.forEach((_, i) => {
      e.lineas[i].estadoRev = 'al_dia'
      tildar(e, i)
    })
    const c = pedidoConfirmarBoleta(e)
    expect(c.ok && (c.pedido.lineas as Array<Record<string, number>>).map((l) => l.costo_unitario_centavos)).toEqual([148_800, 136_200])
  })

  it('un producto sumado a mano entra en la compra, no en la suma de lo leído; si ya está, no se repite', () => {
    const e = estadoCon(unidad(1, 120_000))
    const leida = sumaLeida(e)
    const i = agregarLineaBoleta(e, { id: 9, nombre: 'Galletitas', tipo: 'NORMAL' })
    expect(agregarLineaBoleta(e, { id: 9, nombre: 'Galletitas', tipo: 'NORMAL' })).toBe(i)
    expect(e.lineas).toHaveLength(2)
    expect(listoLinea(e, i, campos('500')).ok).toBe(true)
    e.lineas[i].estadoRev = 'al_dia'
    tildar(e, i)
    expect(contarTildadas(e)).toBeGreaterThan(0)
    expect(sumaLeida(e)).toBe(leida)
  })

  it('reabrir «Editar línea» muestra el precio del proveedor, no el final: no se componen impuestos', () => {
    const e = estadoCon(unidad(1, 120_000))
    aplicarFinalesBoleta(e, [0], [res(148_800)])
    expect(abrirEdicion(e, 0).costo).toBe('1200')
    // «Listo» sin tocar nada y recalcular desde el mismo precio devuelve el mismo final
    expect(listoLinea(e, 0, abrirEdicion(e, 0)).ok).toBe(true)
    expect(pedidoImpuestosBoleta(e)!.lineas[0].netoCentavos).toBe(120_000)
  })

  it('alternar «precio final» y «falta sumar» dos veces da lo mismo', () => {
    const e = estadoCon(unidad(1, 120_000))
    aplicarFinalesBoleta(e, [0], [res(148_800)])
    aplicarPrecioFinalBoleta(e)
    expect(e.lineas[0].propuesta?.costoUnitarioCentavos).toBe(120_000)
    cambiarImpuestosBoleta(e, SUMAR)
    aplicarFinalesBoleta(e, [0], [res(148_800)])
    aplicarPrecioFinalBoleta(e)
    cambiarImpuestosBoleta(e, SUMAR)
    aplicarFinalesBoleta(e, [0], [res(148_800)])
    expect(e.lineas[0].propuesta?.costoUnitarioCentavos).toBe(148_800)
    expect(e.lineas[0].precioProveedorCentavos).toBe(120_000)
  })

  it('pack: el impuesto va sobre el importe del pack', () => {
    const e = estadoCon(pack(1, 50))
    const p = pedidoImpuestosBoleta(e)!
    expect(p.lineas[0].netoCentavos).toBe(50)
    aplicarFinalesBoleta(e, p.indices, [res(61)])
    expect(e.lineas[0].propuesta).toMatchObject({ costoPackCentavos: 61, costoUnitarioCentavos: costoUnitarioDePack(61, 2) })
    expect(abrirEdicion(e, 0)).toMatchObject({ modo: 'PACK', costo: '0,50' })
  })

  it('cambiar el IVA de la boleta no pisa el IVA propio de un producto', () => {
    const e = estadoCon(unidad(1, 100), unidad(2, 100))
    listoLinea(e, 1, campos('1'), 1050)
    cambiarImpuestosBoleta(e, { ...SUMAR, ivaPb: 0 })
    expect(ivaDeLineaBoleta(e, 0)).toBe(0)
    expect(ivaDeLineaBoleta(e, 1)).toBe(1050)
  })

  it('elegir otro producto no toca el precio del proveedor (y sin propuesta, no hay precio)', () => {
    const e = estadoCon(unidad(1, 120_000))
    elegirProducto(e, 0, { id: 9, nombre: 'Otro', tipo: 'NORMAL' })
    expect(e.lineas[0].precioProveedorCentavos).toBe(120_000)
    elegirProducto(e, 0, { id: 9, nombre: 'Otro', tipo: 'PRECIO_LIBRE' })
    expect(e.lineas[0].precioProveedorCentavos).toBeNull()
    expect(pedidoImpuestosBoleta(e)).toBeNull()
  })
})
