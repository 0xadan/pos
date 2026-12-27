// RF-33 RF-38 RN-08 HU-17 T-DIS-04 (carril D, lienzo Devolución): − / + por línea con tope «disponible»,
// pesables parciales con un campo de kilos (decisión 10) y vista previa con la misma cuenta que pos/dominio/devolucion.go.
import { describe, expect, it } from 'vitest'
import {
  esDevolucionTotal,
  itemsPedido,
  kilosAEntrada,
  leerKilos,
  montoDevolucion,
  montoItem,
  nada,
  pasoPorTecla,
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
  it('sin disponible, + no hace nada', () => {
    expect(sumarUno({ ...YERBA, disponibleMilesimas: 0 }, 0)).toBe(0)
  })
})

// RF-33 (decisión 10): la devolución de un pesable puede ser parcial; se escribe en kilos y viaja en gramos.
describe('leerKilos / kilosAEntrada (pesables)', () => {
  const QUESO: ItemDevolucion = { itemId: 4, tipo: 'PESABLE', descripcion: 'Queso', cantidadMilesimas: 500, devueltoMilesimas: 0, disponibleMilesimas: 500, valorTotalCentavos: 499_950 }
  it('parcial: «0,250» son 250 g; punto o coma', () => {
    expect(leerKilos('0,250', QUESO.disponibleMilesimas)).toEqual({ milesimas: 250 })
    expect(leerKilos('0.25', QUESO.disponibleMilesimas)).toEqual({ milesimas: 250 })
    expect(leerKilos(' 0,5 ', QUESO.disponibleMilesimas)).toEqual({ milesimas: 500 })
  })
  it('«1,5» son 1500 g', () => {
    expect(leerKilos('1,5', 2000)).toEqual({ milesimas: 1500 })
  })
  it('vacío o cero: no vuelve nada', () => {
    expect(leerKilos('', 500)).toEqual({ milesimas: 0 })
    expect(leerKilos('0', 500)).toEqual({ milesimas: 0 })
    expect(leerKilos('0,000', 500)).toEqual({ milesimas: 0 })
  })
  it('tope: lo disponible (comprado − ya devuelto)', () => {
    expect(leerKilos('0,500', 500)).toEqual({ milesimas: 500 })
    expect(leerKilos('0,501', 500)).toEqual({ mensaje: 'Podés devolver hasta 0,500 kg.' })
    expect(leerKilos('0,300', 250)).toEqual({ mensaje: 'Podés devolver hasta 0,250 kg.' })
  })
  it('texto que no son kilos: error, sin float', () => {
    for (const t of ['abc', '1,2345', '-1', '1,2,3', '0,25kg']) expect(leerKilos(t, 500)).toEqual({ mensaje: 'Escribí los kilos así: 0,250.' })
  })
  it('importe exacto con la cuenta del dominio', () => {
    // $4.999,50 por 0,500 kg: 0,250 kg → MD(499950, 250, 500) = 249975 exacto.
    expect(montoItem(QUESO, 250)).toBe(249_975)
    // 0,333 kg por $1.000 con 0,111 ya devuelto: MD(100000,222,333)=66667 − MD(100000,111,333)=33333 → 33334.
    const PREVIO: ItemDevolucion = { ...QUESO, cantidadMilesimas: 333, devueltoMilesimas: 111, disponibleMilesimas: 222, valorTotalCentavos: 100_000 }
    expect(montoItem(PREVIO, 111)).toBe(33_334)
    // 1 g de 0,500 kg por $4.999,50: 999,9 centavos → 1000 (redondeo al centavo).
    expect(montoItem(QUESO, 1)).toBe(1000)
  })
  it('kilosAEntrada: para «Anular venta» con todo al máximo', () => {
    expect(kilosAEntrada(0)).toBe('')
    expect(kilosAEntrada(250)).toBe('0,250')
    expect(kilosAEntrada(1500)).toBe('1,500')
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

// Propuesta 0161-35: en la devolución, ↑/↓ eligen el renglón y + / - hacen lo de los botones «Más» y «Menos».
describe('pasoPorTecla', () => {
  const items = [YERBA, JAMON, COCA]
  it('sin elegir, + va al primer renglón con botones', () => {
    expect(pasoPorTecla(items, nada(items), null, 'sumar')).toEqual({ elegido: 1, cantidad: 1000 })
  })
  it('suma y resta sobre el elegido, con sus topes', () => {
    expect(pasoPorTecla(items, { 2: 1000 }, 2, 'sumar')).toEqual({ elegido: 2, cantidad: 2000 })
    expect(pasoPorTecla(items, { 2: 2000 }, 2, 'sumar')).toEqual({ elegido: 2, cantidad: 2000 })
    expect(pasoPorTecla(items, {}, 2, 'restar')).toEqual({ elegido: 2, cantidad: 0 })
  })
  it('↑/↓ saltean los pesables y no dan la vuelta', () => {
    expect(pasoPorTecla(items, {}, 1, 'bajar')).toEqual({ elegido: 2 })
    expect(pasoPorTecla(items, {}, 2, 'bajar')).toEqual({ elegido: 2 })
    expect(pasoPorTecla(items, {}, 2, 'subir')).toEqual({ elegido: 1 })
    expect(pasoPorTecla(items, {}, null, 'bajar')).toEqual({ elegido: 1 })
  })
  it('sin renglones con botones no hace nada', () => {
    expect(pasoPorTecla([JAMON], {}, null, 'sumar')).toBeNull()
  })
})
