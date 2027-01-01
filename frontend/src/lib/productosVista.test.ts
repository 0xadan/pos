// T-DIS-06 carril A: textos de la lista de Productos como el lienzo (relevamiento b.1: 1.1, 1.3, 1.5, 1.6, 1.7,
// 1.9, 1.11) y de la ficha (2.5, 2.7). Funciones puras; importes en centavos enteros. RF-12, RF-13, RF-15.
import { describe, expect, it } from 'vitest'
import {
  CHIPS_LISTA,
  conElRecienCreado,
  filtroDeChip,
  filtroDeTexto,
  fechaHistorial,
  precioDeFila,
  rubroDeCategoria,
  textoPestana,
  textoPrecioCambiado,
  textoCambioDePrecio,
  conMarca,
} from './productosVista'
import type { Producto } from './productosApi'

function prod(p: Partial<Producto>): Producto {
  return {
    id: 1, referencia: null, nombre: 'X', marca: null, categoriaId: 1, proveedorId: null, tipo: 'NORMAL',
    codigoGenerico: null, plu: null, costoCentavos: 0, costoReal: true, precioVentaCentavos: 450_000,
    precioKgCentavos: null, margenEstimadoPb: null, precioActualizadoEn: '2026-12-14T15:00:00Z', activo: true,
    createdAt: '', updatedAt: '', deletedAt: null, fotoUrl: null, contenidoMilesimas: null, unidadContenido: null, venceEl: null, codigoPrincipal: '7790387000123', controlaStock: false, controlaStockEfectivo: false, stockMilesimas: null, ...p,
  }
}

describe('chips: Todos / Pesables / Dados de baja (1.5, 1.6)', () => {
  it('no hay «Sin rubro»: el rubro es de la categoría', () => {
    expect(CHIPS_LISTA.map((c) => c.texto)).toEqual(['Todos', 'Pesables', 'Genéricos', 'De baja'])
  })
  it('cada chip arma el filtro de la API', () => {
    expect(filtroDeChip('todos')).toEqual({ tipo: undefined, incluirBajas: false, soloBajas: false })
    expect(filtroDeChip('pesables')).toEqual({ tipo: 'PESABLE', incluirBajas: false, soloBajas: false })
    expect(filtroDeChip('bajas')).toEqual({ tipo: undefined, incluirBajas: true, soloBajas: true })
  })
  // RF-87, T-DIS-20: lo tecleado busca como la caja; lo leído por el lector, por código exacto.
  it('el texto tecleado va como buscar y el código leído como texto', () => {
    expect(filtroDeTexto('yrba', false)).toEqual({ buscar: 'yrba' })
    expect(filtroDeTexto('7790387000123', true)).toEqual({ texto: '7790387000123' })
  })
})

describe('columnas Código y Precio (1.7, 1.9, 1.11)', () => {
  it('precio: «$12.000 el kilo», «Importe libre» y sin precio «—»', () => {
    expect(precioDeFila(prod({}))).toBe('$4.500')
    expect(precioDeFila(prod({ tipo: 'PESABLE', precioKgCentavos: 1_200_000 }))).toBe('$12.000 el kilo')
    expect(precioDeFila(prod({ tipo: 'PRECIO_LIBRE' }))).toBe('Importe libre')
    expect(precioDeFila(prod({ precioVentaCentavos: null }))).toBe('—')
  })
})

describe('precio cambiado (1.7): días de calendario en Buenos Aires', () => {
  const ahora = new Date('2026-12-14T15:00:00Z') // 12:00 en Buenos Aires
  it.each([
    ['2026-12-14T03:30:00Z', 'hoy'], // 00:30 del 14 en BA
    ['2026-12-14T02:30:00Z', 'ayer'], // 23:30 del 13 en BA
    ['2026-12-11T15:00:00Z', 'hace 3 días'],
    ['2026-12-07T15:00:00Z', 'hace 1 semana'],
    ['2026-11-30T15:00:00Z', 'hace 2 semanas'],
    ['2026-11-01T15:00:00Z', 'hace 1 mes'],
    ['2026-08-14T15:00:00Z', 'hace 4 meses'],
    ['2025-10-14T15:00:00Z', 'hace más de un año'],
  ])('%s → %s', (iso, texto) => {
    expect(textoPrecioCambiado(iso, ahora)).toBe(texto)
  })
  it('fecha inválida: vacío', () => {
    expect(textoPrecioCambiado('nada', ahora)).toBe('')
  })
  it('sin cambios desde el alta no dice «Cambió»', () => {
    const alta = '2026-12-14T12:00:00Z'
    expect(textoCambioDePrecio({ createdAt: alta, precioActualizadoEn: alta }, ahora)).toBe('')
    expect(textoCambioDePrecio({ createdAt: '2026-12-01T12:00:00Z', precioActualizadoEn: alta }, ahora)).toBe('Cambió hoy')
  })
  it('lo que cambió por la importación no dice «Cambió»; lo demás, sí (U-014)', () => {
    const p = { createdAt: '2026-12-01T12:00:00Z', precioActualizadoEn: '2026-12-14T12:00:00Z' }
    expect(textoCambioDePrecio({ ...p, precioOrigen: 'IMPORTACION' }, ahora)).toBe('')
    expect(textoCambioDePrecio({ ...p, precioOrigen: 'MANUAL' }, ahora)).toBe('Cambió hoy')
    expect(textoCambioDePrecio({ ...p, precioOrigen: null }, ahora)).toBe('Cambió hoy')
  })
})

describe('«Marcar varios»: tocar el renglón (RF-62)', () => {
  it('marca, desmarca y deja afuera lo que no se puede', () => {
    const uno = conMarca({}, prod({ id: 1 }))
    expect(Object.keys(uno)).toEqual(['1'])
    expect(conMarca(uno, prod({ id: 1 }))).toEqual({})
    expect(conMarca(uno, prod({ id: 2, activo: false }))).toBe(uno)
    expect(conMarca(uno, prod({ id: 3, tipo: 'PRECIO_LIBRE' }))).toBe(uno)
  })
})

describe('ficha (2.5, 2.7)', () => {
  it('rubro fijo de la categoría elegida', () => {
    const rubros = [{ id: 1, nombre: 'Almacén', activo: true }]
    const cats = [{ id: 7, rubroId: 1, nombre: 'Infusiones', margenObjetivoPb: 3500, activo: true, controlaStock: false }]
    expect(rubroDeCategoria(7, cats, rubros)).toBe('Almacén')
    expect(rubroDeCategoria(null, cats, rubros)).toBe('')
    expect(rubroDeCategoria(9, cats, rubros)).toBe('')
  })
  it('fecha del historial «14/12 17:06» en Buenos Aires', () => {
    expect(fechaHistorial('2026-12-14T20:06:00Z')).toBe('14/12 17:06')
  })
})

// RF-93 (T-DIS-23): subtítulo y pestañas de Productos con los grupos de precio.
describe('grupos de precio en Productos', () => {
  it('pestañas: «Productos · 4.012», «Grupos de precio · 7» y sin cantidad solo el nombre', () => {
    expect(textoPestana('Productos', 4012)).toBe('Productos · 4.012')
    expect(textoPestana('Grupos de precio', 7)).toBe('Grupos de precio · 7')
    expect(textoPestana('Grupos de precio', null)).toBe('Grupos de precio')
  })
})

// U-055: el producto recién dado de alta va en la lista aunque caiga más allá de la primera página (viene por orden de carga).
describe('conElRecienCreado (U-055)', () => {
  const p = (id: number) => ({ id }) as Producto
  it('si no está en la página, va primero', () => {
    expect(conElRecienCreado([p(1), p(2)], p(900)).map((x) => x.id)).toEqual([900, 1, 2])
  })
  it('si ya está, la lista no cambia; sin nuevo, tampoco', () => {
    const lista = [p(1), p(2)]
    expect(conElRecienCreado(lista, p(2))).toBe(lista)
    expect(conElRecienCreado(lista, null)).toBe(lista)
  })
  // Revisor de caja: con un filtro puesto mostraba arriba uno que no lo cumple; dado de baja seguía entre los activos.
  it('con un filtro o una búsqueda puestos no se agrega', () => {
    const lista = [p(1), p(2)]
    expect(conElRecienCreado(lista, p(900), true)).toBe(lista)
  })
  it('dado de baja no se agrega', () => {
    const lista = [p(1)]
    expect(conElRecienCreado(lista, { id: 900, activo: false } as Producto)).toBe(lista)
  })
})
