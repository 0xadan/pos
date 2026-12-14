// RF-33 RF-38 RN-08 HU-17 T-DIS-04 (carril D, lienzo Devolución): − / + por línea con tope «disponible»,
// pesables todo o nada (decisión 9) y vista previa con la misma cuenta que pos/dominio/devolucion.go.
import { describe, expect, it } from 'vitest'
import {
  esDevolucionTotal,
  itemsPedido,
  montoDevolucion,
  montoItem,
  nada,
  restarUno,
  sumarUno,
  textoCompro,
  todoAlMaximo,
  type ItemDevolucion,
} from './devolucionCantidades'

const YERBA: ItemDevolucion = { itemId: 1, tipo: 'NORMAL', descripcion: 'Yerba', cantidadMilesimas: 2000, devueltoMilesimas: 0, disponibleMilesimas: 2000, valorTotalCentavos: 900_000 }
const COCA: ItemDevolucion = { itemId: 2, tipo: 'NORMAL', descripcion: 'Coca', cantidadMilesimas: 3000, devueltoMilesimas: 1000, disponibleMilesimas: 2000, valorTotalCentavos: 100_000 }
const JAMON: ItemDevolucion = { itemId: 3, tipo: 'PESABLE', descripcion: 'Jamón', cantidadMilesimas: 250, devueltoMilesimas: 0, disponibleMilesimas: 250, valorTotalCentavos: 300_000 }

describe('sumarUno / restarUno', () => {
  it('unidades: de a una, sin pasar lo disponible ni bajar de 0', () => {
    expect(sumarUno(YERBA, 0)).toBe(1000)
    expect(sumarUno(YERBA, 1000)).toBe(2000)
    expect(sumarUno(YERBA, 2000)).toBe(2000)
    expect(restarUno(YERBA, 1000)).toBe(0)
    expect(restarUno(YERBA, 0)).toBe(0)
  })
  it('el tope es lo disponible, no lo comprado', () => {
    expect(sumarUno(COCA, 2000)).toBe(2000)
  })
  it('pesable: todo o nada', () => {
    expect(sumarUno(JAMON, 0)).toBe(250)
    expect(restarUno(JAMON, 250)).toBe(0)
  })
  it('sin disponible, + no hace nada', () => {
    expect(sumarUno({ ...YERBA, disponibleMilesimas: 0 }, 0)).toBe(0)
  })
})

describe('montoItem: misma cuenta que el dominio (mitad lejos de cero)', () => {
  it('una de dos unidades de $9.000', () => {
    expect(montoItem(YERBA, 1000)).toBe(450_000)
    expect(montoItem(YERBA, 2000)).toBe(900_000)
    expect(montoItem(YERBA, 0)).toBe(0)
  })
  it('con devoluciones previas: acumulado nuevo − acumulado previo', () => {
    // $1.000 en 3 unidades: 333,33 → MD(100000,2000,3000)=66667, MD(100000,1000,3000)=33333 → 33334
    expect(montoItem(COCA, 1000)).toBe(33_334)
    expect(montoItem(COCA, 2000)).toBe(66_667)
  })
  it('pesable entero', () => {
    expect(montoItem(JAMON, 250)).toBe(300_000)
  })
  it('suma de líneas', () => {
    expect(montoDevolucion([YERBA, COCA, JAMON], { 1: 1000, 2: 0, 3: 250 })).toBe(750_000)
  })
})

describe('total, pedido y textos', () => {
  it('todo al máximo es devolución total; con una menos, no', () => {
    const todo = todoAlMaximo([YERBA, COCA, JAMON])
    expect(todo).toEqual({ 1: 2000, 2: 2000, 3: 250 })
    expect(esDevolucionTotal([YERBA, COCA, JAMON], todo)).toBe(true)
    expect(esDevolucionTotal([YERBA, COCA, JAMON], { ...todo, 1: 1000 })).toBe(false)
    expect(esDevolucionTotal([YERBA], nada([YERBA]))).toBe(false)
  })
  it('los ítems sin disponible no cuentan para el total', () => {
    const agotado = { ...COCA, devueltoMilesimas: 3000, disponibleMilesimas: 0 }
    expect(esDevolucionTotal([YERBA, agotado], { 1: 2000 })).toBe(true)
  })
  it('pedido parcial: solo los que vuelven', () => {
    expect(itemsPedido([YERBA, COCA], { 1: 1000, 2: 0 })).toEqual([{ itemId: 1, cantidadMilesimas: 1000 }])
  })
  it('renglón chico: «Compró», «quedan» y kilos', () => {
    expect(textoCompro(YERBA)).toBe('Compró 2 · $9.000')
    expect(textoCompro(COCA)).toBe('Compró 3 · quedan 2 · $1.000')
    expect(textoCompro(JAMON)).toBe('Compró 0,250 kg · $3.000')
  })
})
