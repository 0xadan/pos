// T-DIS-06 carril B: presentación de Compras (lienzo Compras y CompraNueva, boceto CompraDetalle). RF-65, RF-66.
import { describe, expect, it } from 'vitest'
import type { EstadoLista } from './lista'
import type { Compra } from './comprasApi'
import { compraIdDeRuta, errorOtroRango, hayTrabajoEnLista, lecturaIdDeRuta, fechaDiaMes, filtrarCompras, rangoPeriodoCompras, resumenCompras, subrutaListas, subtituloDetalle } from './comprasVista'

const compra = (p: Partial<Compra>): Compra => ({ id: 1, proveedorId: 1, fecha: '2026-12-12', numeroComprobante: null, totalCentavos: 0, pedidoId: null, items: [], ...p })

describe('rangoPeriodoCompras (5.5: Este mes / Mes pasado / Todo)', () => {
  it('este mes: del 1 al último día', () => {
    expect(rangoPeriodoCompras('este-mes', '2026-12-14')).toEqual({ desde: '2026-12-01', hasta: '2026-12-31' })
    expect(rangoPeriodoCompras('este-mes', '2028-02-10')).toEqual({ desde: '2028-02-01', hasta: '2028-02-29' })
  })
  it('mes pasado cruza el año', () => {
    expect(rangoPeriodoCompras('mes-pasado', '2027-01-05')).toEqual({ desde: '2026-12-01', hasta: '2026-12-31' })
    expect(rangoPeriodoCompras('mes-pasado', '2026-03-31')).toEqual({ desde: '2026-02-01', hasta: '2026-02-28' })
  })
  it('todo: sin fechas', () => {
    expect(rangoPeriodoCompras('todo', '2026-12-14')).toEqual({ desde: '', hasta: '' })
  })
})

describe('resumenCompras (5.2 y 5.3: comprado y cantidad del mes)', () => {
  it('suma en centavos enteros', () => {
    expect(resumenCompras([compra({ totalCentavos: 4_500_000 }), compra({ id: 2, totalCentavos: 2_829_996 })])).toEqual({
      totalCentavos: 7_329_996,
      cantidad: 2,
    })
  })
})

describe('filtrarCompras (5.4: proveedor o número de factura, en pantalla)', () => {
  const nombres: Record<number, string> = { 1: 'Distribuidora Sur', 2: 'Lácteos del Oeste' }
  const lista = [compra({ id: 1, proveedorId: 1, numeroComprobante: 'A-0003-00012345' }), compra({ id: 2, proveedorId: 2, numeroComprobante: null })]
  it('por proveedor sin acentos', () => {
    expect(filtrarCompras(lista, 'lacteos', (id) => nombres[id] ?? '').map((c) => c.id)).toEqual([2])
  })
  it('por número', () => {
    expect(filtrarCompras(lista, '12345', (id) => nombres[id] ?? '').map((c) => c.id)).toEqual([1])
  })
  it('vacío: todas', () => {
    expect(filtrarCompras(lista, ' ', () => '')).toHaveLength(2)
  })
})

describe('fechas', () => {
  it('«12/12» en el año en curso; con año si es de otro', () => {
    expect(fechaDiaMes('2026-12-05', '2026-12-14')).toBe('05/12')
    expect(fechaDiaMes('2025-11-30', '2026-12-14')).toBe('30/11/2025')
  })
  it('subtítulo del detalle: fecha y número', () => {
    expect(subtituloDetalle(compra({ fecha: '2026-12-12', numeroComprobante: 'A-0003-00012345' }))).toBe('12/12/2026 · A-0003-00012345')
    expect(subtituloDetalle(compra({ fecha: '2026-12-12' }))).toBe('12/12/2026')
  })
})

describe('compraIdDeRuta (#/compras/<id>)', () => {
  it.each([
    [[], null],
    [['nueva'], null],
    [['proveedores'], null],
    [['7'], 7],
  ])('%j → %s', (partes, id) => expect(compraIdDeRuta(partes as string[])).toBe(id))
})

describe('subrutaListas (T-PC6-01, RF-17)', () => {
  it.each([
    [['listas'], 'comparar'],
    [['listas', 'subir'], 'subir'],
    [['listas', 'otra'], 'comparar'],
    [['listas', 'subir', 'x'], 'subir'],
    [['proveedores'], 'comparar'],
    [[], 'comparar'],
  ])('%j → %s', (partes, vista) => expect(subrutaListas(partes as string[])).toBe(vista))

  it('«listas» no es el id de una compra', () => {
    expect(compraIdDeRuta(['listas'])).toBeNull()
    expect(compraIdDeRuta(['listas', 'subir'])).toBeNull()
  })
})

describe('lecturaIdDeRuta (RF-83: #/compras/boleta/lectura/<id>)', () => {
  it('lee el id de la subruta', () => {
    expect(lecturaIdDeRuta(['boleta', 'lectura', '5'])).toBe(5)
  })
  it('todo lo demás es null', () => {
    expect(lecturaIdDeRuta(['boleta'])).toBeNull()
    expect(lecturaIdDeRuta(['boleta', 'lectura'])).toBeNull()
    expect(lecturaIdDeRuta(['boleta', 'lectura', '0'])).toBeNull()
    expect(lecturaIdDeRuta(['boleta', 'lectura', 'x'])).toBeNull()
    expect(lecturaIdDeRuta(['boleta', 'lectura', '5', '6'])).toBeNull()
    expect(lecturaIdDeRuta(['nueva', 'lectura', '5'])).toBeNull()
  })
})

describe('errorOtroRango («Otro rango» de Compras)', () => {
  it('pide las dos fechas', () => {
    expect(errorOtroRango('', '')).toBe('Elegí las dos fechas.')
    expect(errorOtroRango('2026-12-01', '')).toBe('Elegí las dos fechas.')
    expect(errorOtroRango('', '2026-12-01')).toBe('Elegí las dos fechas.')
  })
  it('rechaza desde posterior a hasta', () => {
    expect(errorOtroRango('2026-12-10', '2026-12-01')).toBe('La fecha "Desde" es posterior a "Hasta".')
  })
  it('acepta un rango en orden (también un solo día)', () => {
    expect(errorOtroRango('2026-12-01', '2026-12-10')).toBeNull()
    expect(errorOtroRango('2026-12-01', '2026-12-01')).toBeNull()
  })
})

describe('hayTrabajoEnLista («Subir otra» confirma si hay trabajo a mano)', () => {
  const estado = (l: Partial<EstadoLista['lineas'][number]>): EstadoLista =>
    ({ lineas: [{ corregida: false, productoElegido: false, editadaDeVerdad: false, ...l }] }) as unknown as EstadoLista
  it('sin estado o sin cambios no hay trabajo', () => {
    expect(hayTrabajoEnLista(null)).toBe(false)
    expect(hayTrabajoEnLista(estado({}))).toBe(false)
  })
  it('una línea corregida, con producto elegido o editada sí', () => {
    expect(hayTrabajoEnLista(estado({ corregida: true }))).toBe(true)
    expect(hayTrabajoEnLista(estado({ productoElegido: true }))).toBe(true)
    expect(hayTrabajoEnLista(estado({ editadaDeVerdad: true }))).toBe(true)
  })
})
