// T-DIS-17: la lista de Productos busca como la caja (RF-87).
import { describe, expect, it } from 'vitest'
import type { FilaBusqueda } from './busqueda'
import { filasDeBusqueda, productoDeFilaBusqueda, rubrosDeBusqueda, usaBusquedaCaja } from './productosBusqueda'
import type { Producto } from './productosApi'

function fila(p: Partial<FilaBusqueda>): FilaBusqueda {
  return {
    productoId: 1, nombre: 'Yerba Mate 1 kg', marca: 'Taragüí', tipo: 'NORMAL', precioVentaCentavos: 450_000, precioKgCentavos: null,
    codigoGenerico: null, plu: null, referencia: null, codigo: '7790001', codigoExacto: false, unidadesPorPack: 1,
    precioPackCentavos: null, rubroNombre: 'Almacén', categoriaNombre: 'Yerbas', controlaStockEfectivo: false, stockMilesimas: null, ...p,
  }
}

describe('usaBusquedaCaja', () => {
  it('con texto, sin filtros y sin lector', () => {
    expect(usaBusquedaCaja('yrba', 'todos', 0, false)).toBe(true)
    expect(usaBusquedaCaja('yrba', 'pesables', 0, false)).toBe(true)
  })
  it('sin texto usa el orden por defecto', () => {
    expect(usaBusquedaCaja('  ', 'todos', 0, false)).toBe(false)
  })
  it('dados de baja, filtros y lector siguen con la búsqueda de la lista', () => {
    expect(usaBusquedaCaja('yrba', 'bajas', 0, false)).toBe(false)
    expect(usaBusquedaCaja('yrba', 'todos', 1, false)).toBe(false)
    expect(usaBusquedaCaja('779', 'todos', 0, true)).toBe(false)
  })
})

describe('filasDeBusqueda', () => {
  it('arma el producto con lo que trae la búsqueda', () => {
    const p = productoDeFilaBusqueda(fila({}))
    expect(p).toMatchObject({ id: 1, nombre: 'Yerba Mate 1 kg', codigoPrincipal: '7790001', activo: true, precioActualizadoEn: '', notaVencimiento: null })
  })
  it('conserva el orden de la búsqueda y completa con la lista común', () => {
    const completo = { id: 2, nombre: 'Yerba B', precioActualizadoEn: '2026-12-14T15:00:00Z', notaVencimiento: 'Vence 22/12', categoriaId: 7, codigoPrincipal: null } as Producto
    const r = filasDeBusqueda([fila({ productoId: 2, nombre: 'Yerba B' }), fila({ productoId: 1 })], [completo], false)
    expect(r.map((p) => p.id)).toEqual([2, 1])
    expect(r[0].notaVencimiento).toBe('Vence 22/12')
    expect(r[0].codigoPrincipal).toBe('7790001')
    expect(r[1].notaVencimiento).toBeNull()
  })
  it('«Pesables» deja solo los pesables', () => {
    const r = filasDeBusqueda([fila({ productoId: 1 }), fila({ productoId: 2, tipo: 'PESABLE' })], [], true)
    expect(r.map((p) => p.id)).toEqual([2])
  })
  it('el rubro sale de la fila', () => {
    expect(rubrosDeBusqueda([fila({ productoId: 5, rubroNombre: 'Verdulería' })]).get(5)).toBe('Verdulería')
  })
})
