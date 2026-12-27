// T-DIS-06 carril A: textos de la lista de Productos como el lienzo (relevamiento b.1: 1.1, 1.3, 1.5, 1.6, 1.7,
// 1.9, 1.11) y de la ficha (2.5, 2.7). Funciones puras; importes en centavos enteros. RF-12, RF-13, RF-15.
import { describe, expect, it } from 'vitest'
import {
  CHIPS_LISTA,
  codigoDeFila,
  conElRecienCreado,
  filtroDeChip,
  filtroDeTexto,
  fechaCortaHistorial,
  fechaHistorial,
  precioDeFila,
  rubroDeCategoria,
  subtituloProductos,
  textoCantidadGrupos,
  textoPestana,
  textoBotonEtiquetas,
  textoCantidadProductos,
  textoPrecioCambiado,
  textoPrecioPack,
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

describe('contador y botón de etiquetas (1.1, 1.3)', () => {
  it('cuenta con separador de miles', () => {
    expect(textoCantidadProductos(4012)).toBe('4.012 productos')
    expect(textoCantidadProductos(1)).toBe('1 producto')
    expect(textoCantidadProductos(0)).toBe('0 productos')
  })
  it('«Etiquetas · N» solo con pendientes', () => {
    expect(textoBotonEtiquetas(3)).toBe('Etiquetas · 3')
    expect(textoBotonEtiquetas(0)).toBe('Etiquetas')
  })
})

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
  it('código: principal, PLU del pesable o código genérico', () => {
    expect(codigoDeFila(prod({}))).toBe('7790387000123')
    expect(codigoDeFila(prod({ tipo: 'PESABLE', plu: 101, codigoPrincipal: null }))).toBe('101')
    expect(codigoDeFila(prod({ tipo: 'PRECIO_LIBRE', codigoGenerico: '03', codigoPrincipal: null }))).toBe('03')
    expect(codigoDeFila(prod({ codigoPrincipal: null }))).toBe('—')
  })
  it('precio: «$12.000/kg», «Importe libre» y sin precio «—»', () => {
    expect(precioDeFila(prod({}))).toBe('$4.500')
    expect(precioDeFila(prod({ tipo: 'PESABLE', precioKgCentavos: 1_200_000 }))).toBe('$12.000/kg')
    expect(precioDeFila(prod({ tipo: 'PRECIO_LIBRE' }))).toBe('Importe libre')
    expect(precioDeFila(prod({ precioVentaCentavos: null }))).toBe('—')
  })
  it('precio del pack del chip', () => {
    expect(textoPrecioPack({ codigo: '7790895000997', unidadesPorPack: 6, precioPackCentavos: 850_000 })).toBe('7790895000997 · pack ×6 · $8.500')
    expect(textoPrecioPack({ codigo: '7790895000997', unidadesPorPack: 6, precioPackCentavos: null })).toBe('7790895000997 · pack ×6')
    expect(textoPrecioPack({ codigo: '7790895000997', unidadesPorPack: 1, precioPackCentavos: null })).toBe('7790895000997')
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
  it('fecha corta del historial de la ficha «14/12/26» en Buenos Aires (T-DIS-23)', () => {
    expect(fechaCortaHistorial('2026-12-14T20:06:00Z')).toBe('14/12/26')
    expect(fechaCortaHistorial('2026-12-15T01:30:00Z')).toBe('14/12/26')
  })
})

// RF-93 (T-DIS-23): subtítulo y pestañas de Productos con los grupos de precio.
describe('grupos de precio en Productos', () => {
  it('«1 grupo de precio» y «7 grupos de precio»', () => {
    expect(textoCantidadGrupos(1)).toBe('1 grupo de precio')
    expect(textoCantidadGrupos(7)).toBe('7 grupos de precio')
  })
  it('subtítulo: suma los grupos solo si hay; el Cajero (null) no los ve', () => {
    expect(subtituloProductos(4012, 7)).toBe('4.012 productos · 7 grupos de precio')
    expect(subtituloProductos(1, 1)).toBe('1 producto · 1 grupo de precio')
    expect(subtituloProductos(4012, 0)).toBe('4.012 productos')
    expect(subtituloProductos(4012, null)).toBe('4.012 productos')
  })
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
