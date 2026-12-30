// T-AND2-03 tanda 3, RF-18, RF-78, RF-90: la lista sugerida del Dueño en el celular (láminas 04b y 04n).
import { describe, expect, it } from 'vitest'
import type { ItemReposicion, Reposicion } from '../../lib/reposicionApi'
import { agregar, armar, cuantos, detalleDe, enBultos, mover, periodo, suma } from './pedidoSugerido'
import { nuevoRenglon, type Renglon } from './pedidosCelular'

const item = (x: Partial<ItemReposicion>): ItemReposicion => ({
  productoId: 1, nombre: 'Aceite', marca: null, tipo: 'NORMAL', rubroId: 1, rubroNombre: 'Almacén', categoriaId: 1, categoriaNombre: 'Aceites',
  vendidoMilesimas: 21_000, cantidadSugeridaMilesimas: 24_000, tickets: 9, unidadesPorPack: 12, ultimoCostoCentavos: 241_000, costoReal: true,
  stockMilesimas: 0, anotado: { anotadoEn: '2026-12-30T12:00:00Z', usuarioNombre: 'Marta', nivel: 'ACABADO' }, motivo: 'SE_ACABO', ...x,
})
const repo = (items: ItemReposicion[], mas: Partial<Reposicion> = {}): Reposicion => ({
  dias: 9, desdeUltimaCompra: true, desdeFecha: '', hastaFecha: '', sinProveedor: [],
  grupos: [{ proveedorId: 9, proveedorNombre: 'Vital', proveedorActivo: true, telefono: null, telefonoNormalizado: null, telefonoValido: false, items }], ...mas,
})
const queso = item({ productoId: 2, nombre: 'Queso', tipo: 'PESABLE', unidadesPorPack: 1, vendidoMilesimas: 4500, cantidadSugeridaMilesimas: 4500, ultimoCostoCentavos: 333_333, stockMilesimas: 1250, anotado: null, motivo: 'QUEDA_POCO' })

describe('armar la lista', () => {
  it('uno nuevo arranca con lo sugerido, su motivo y su rubro', () => {
    const l = armar(repo([item({}), queso]), 9, null)
    expect(l[0]).toMatchObject({ productoId: 1, cantidad: 24_000, pack: 12, sugerida: 24_000, motivo: 'SE_ACABO', rubro: 'Almacén', costo: 241_000 })
    expect(l[1]).toMatchObject({ pesable: true, cantidad: 4500, motivo: 'QUEDA_POCO' })
  })
  it('uno guardado respeta sus cantidades; lo sugerido que no tiene queda en cero y lo agregado a mano va al final', () => {
    const guardado: Renglon[] = [{ ...nuevoRenglon(2, 'Queso', true), cantidad: 9000, piezas: 2 }, nuevoRenglon(7, 'Lavandina', false)]
    const l = armar(repo([item({}), queso]), 9, guardado)
    expect(l.map((r) => [r.productoId, r.cantidad, r.piezas])).toEqual([[1, 0, null], [2, 9000, 2], [7, 1000, null]])
    expect(l[2]).toMatchObject({ motivo: null, sugerida: null })
    expect(cuantos(l)).toBe(2)
  })
  it('sin grupo de ese proveedor queda vacía; costo cero es sin costo', () => {
    expect(armar(repo([item({})]), 8, null)).toEqual([])
    expect(armar(repo([item({ ultimoCostoCentavos: 0 })]), 9, null)[0].costo).toBeNull()
  })
})

describe('cantidades y suma', () => {
  it('más y menos van de a bultos enteros, o de a un kilo, y no bajan de cero', () => {
    const l = armar(repo([item({}), queso]), 9, null)
    expect(enBultos(l[0])).toBe('2')
    expect(mover(l, 1, 1)[0].cantidad).toBe(36_000)
    const cero = mover(mover(l, 1, -1), 1, -1)
    expect(cero[0].cantidad).toBe(0)
    expect(mover(cero, 1, -1)[0].cantidad).toBe(0)
    expect(mover(l, 2, 1)[1]).toMatchObject({ cantidad: 5500, piezas: null })
    expect(mover(mover(mover(mover(mover(l, 2, -1), 2, -1), 2, -1), 2, -1), 2, -1)[1].cantidad).toBe(0)
  })
  it('una cantidad guardada que no entra en bultos se cuenta de a uno', () => {
    const l = armar(repo([item({})]), 9, [{ ...nuevoRenglon(1, 'Aceite', false), cantidad: 7000, pack: 12 }])
    expect(enBultos(l[0])).toBe('7')
    expect(detalleDe(l[0], 'Adán')).not.toContain('Bulto')
    expect(mover(l, 1, 1)[0]).toMatchObject({ cantidad: 8000, pack: 12 })
  })
  it('suma centavo a centavo lo que va, sin lo que no tiene costo', () => {
    const l = armar(repo([item({}), queso, item({ productoId: 3, ultimoCostoCentavos: null })]), 9, null)
    // 24 × $2.410,00 + 4,5 kg × $3.333,33 = $57.840,00 + $14.999,985 → $15.000,00 (redondeo por renglón)
    expect(suma(l)).toBe(5_784_000 + 1_499_999)
    expect(suma([])).toBe(0)
  })
  it('agregar uno que estaba en cero lo vuelve a poner; uno nuevo entra con su rubro', () => {
    const l = mover(mover(armar(repo([item({})]), 9, null), 1, -1), 1, -1)
    expect(agregar(l, { id: 1, nombre: 'Aceite', pesable: false, rubro: 'Almacén', costo: null })[0].cantidad).toBe(12_000)
    expect(agregar(l, { id: 5, nombre: 'Sal', pesable: false, rubro: 'Almacén', costo: 50_000 })[1]).toMatchObject({ cantidad: 1000, rubro: 'Almacén', costo: 50_000, motivo: null })
  })
})

describe('textos', () => {
  it('cuánto se vendió, cuánto queda, quién lo anotó y el bulto', () => {
    const [a, q] = armar(repo([item({}), queso]), 9, null)
    expect(detalleDe(a, 'Adán')).toBe('Vendiste 21, quedan 0. Lo anotó Marta. Bulto de 12')
    expect(detalleDe(a, 'Marta')).toContain('Lo anotaste vos')
    expect(detalleDe(q, 'Adán')).toBe('Vendiste 4,5 kg, quedan 1,25 kg')
    const [s] = armar(repo([item({ stockMilesimas: null, anotado: null, unidadesPorPack: 1, vendidoMilesimas: 0 })]), 9, null)
    expect(detalleDe(s, 'Adán')).toBe('No se vendió')
    expect(detalleDe(agregar([], { id: 5, nombre: 'Sal', pesable: false, rubro: '', costo: null })[0], 'Adán')).toBe('Agregado a mano')
  })
  it('desde cuándo mira', () => {
    expect(periodo(repo([]))).toBe('Desde la última compra · 9 días')
    expect(periodo(repo([], { dias: 1 }))).toBe('Desde la última compra · 1 día')
    expect(periodo(repo([], { desdeUltimaCompra: false, dias: 7 }))).toBe('Últimos 7 días')
  })
})
