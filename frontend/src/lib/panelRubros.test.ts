// T-DIS-07 tanda 1, D1 y D10: las píldoras son rubros. RF-27 RF-63 HU-02 RN-15 (Alt+1..5 por orden de píldora).
// Contrato esperado en frontend/src/lib/panelRubros.ts:
//   agruparPorRubro(panel: PanelLateral): PanelLateral
//   - masUsados y turnoId tal cual (los productos sin rubro viven solo ahí);
//   - categorias = una por rubroId, en orden de primera aparición; categoriaId = rubroId,
//     categoriaNombre = rubroNombre, atajo = el de su primera categoría; productos = los de sus
//     categorías, en orden; las categorías sin rubro (rubroId <= 0 o rubroNombre vacío) no aparecen;
//   - no muta la entrada.
import { describe, expect, it } from 'vitest'
import type { CategoriaPanel, PanelLateral, ProductoPanel } from './panel'
import { agruparPorRubro } from './panelRubros'

function prod(id: number, nombre: string, rubroId: number, rubroNombre: string, categoriaId: number): ProductoPanel {
  return { posicion: null, productoId: id, nombre, tipo: 'NORMAL', codigoGenerico: null, plu: null, precioVentaCentavos: 100, precioKgCentavos: null, categoriaId, categoriaNombre: `cat${categoriaId}`, rubroId, rubroNombre, activo: true, fotoUrl: null }
}
function cat(categoriaId: number, nombre: string, rubroId: number, rubroNombre: string, atajo: string | null, productos: ProductoPanel[]): CategoriaPanel {
  return { categoriaId, categoriaNombre: nombre, rubroId, rubroNombre, atajo, productos }
}
const masUsados = [prod(1, 'Fiambres', 2, 'Fiambrería', 3), prod(9, 'Varios', 0, '', 8)]

const PANEL: PanelLateral = {
  turnoId: 7,
  masUsados,
  categorias: [
    cat(3, 'Fiambrería', 2, 'Fiambrería', 'Alt+2', [prod(11, 'Jamón cocido', 2, 'Fiambrería', 3)]),
    cat(4, 'Panadería', 3, 'Panadería', 'Alt+3', [prod(2, 'Pan', 3, 'Panadería', 4)]),
    cat(2, 'Almacén', 1, 'Almacén', 'Alt+4', [prod(5, 'Huevos', 1, 'Almacén', 2)]),
    cat(6, 'Bebidas y Copetín', 1, 'Almacén', null, [prod(30, 'Aceitunas', 1, 'Almacén', 6)]),
    cat(7, 'Rotisería', 1, 'Almacén', null, [prod(31, 'Pollo arrollado', 1, 'Almacén', 7)]),
    cat(8, 'Otros', 0, '', null, [prod(9, 'Varios', 0, '', 8)]),
  ],
}

describe('agruparPorRubro', () => {
  it('reúne las categorías de un mismo rubro en una sola píldora, con sus productos en orden', () => {
    const r = agruparPorRubro(PANEL)
    const almacen = r.categorias.find((c) => c.categoriaNombre === 'Almacén')!
    expect(almacen.productos.map((p) => p.nombre)).toEqual(['Huevos', 'Aceitunas', 'Pollo arrollado'])
    expect(almacen).toMatchObject({ categoriaId: 1, rubroId: 1, rubroNombre: 'Almacén', atajo: 'Alt+4' })
  })

  it('orden de primera aparición (respeta la prioridad que manda Go) y una píldora por rubro', () => {
    const r = agruparPorRubro(PANEL)
    expect(r.categorias.map((c) => c.categoriaNombre)).toEqual(['Fiambrería', 'Panadería', 'Almacén'])
    expect(r.categorias.map((c) => c.categoriaId)).toEqual([2, 3, 1])
  })

  it('los productos sin rubro quedan solo en Más usados (D10)', () => {
    const r = agruparPorRubro(PANEL)
    expect(r.masUsados).toEqual(masUsados)
    expect(r.masUsados.map((p) => p.nombre)).toContain('Varios')
    expect(r.categorias.flatMap((c) => c.productos).map((p) => p.nombre)).not.toContain('Varios')
  })

  it('mantiene turnoId y no muta la entrada', () => {
    const copia = structuredClone(PANEL)
    const r = agruparPorRubro(PANEL)
    expect(r.turnoId).toBe(7)
    expect(PANEL).toEqual(copia)
  })

  it('sin categorías → sin píldoras de rubro; mismo rubro en categorías separadas → una', () => {
    expect(agruparPorRubro({ turnoId: 1, masUsados: [], categorias: [] }).categorias).toEqual([])
    const dos: PanelLateral = {
      turnoId: 1,
      masUsados: [],
      categorias: [cat(1, 'A', 5, 'Bebidas', 'Alt+2', [prod(1, 'x', 5, 'Bebidas', 1)]), cat(2, 'B', 5, 'Bebidas', null, [prod(2, 'y', 5, 'Bebidas', 2)])],
    }
    const r = agruparPorRubro(dos)
    expect(r.categorias).toHaveLength(1)
    expect(r.categorias[0].productos.map((p) => p.productoId)).toEqual([1, 2])
  })
})

describe('agruparPorRubro: categorías sin rubro válido', () => {
  const sola = (c: CategoriaPanel): PanelLateral => ({ turnoId: 1, masUsados: [], categorias: [c] })
  it('rubroId 0 con nombre no vacío no forma píldora', () => {
    expect(agruparPorRubro(sola(cat(1, 'A', 0, 'Almacén', null, [prod(1, 'x', 0, 'Almacén', 1)]))).categorias).toEqual([])
  })
  it('rubroId > 0 con nombre vacío o de solo espacios no forma píldora', () => {
    expect(agruparPorRubro(sola(cat(1, 'A', 4, '', null, [prod(1, 'x', 4, '', 1)]))).categorias).toEqual([])
    expect(agruparPorRubro(sola(cat(1, 'A', 4, '   ', null, [prod(1, 'x', 4, '   ', 1)]))).categorias).toEqual([])
  })
  it('rubroId negativo no forma píldora', () => {
    expect(agruparPorRubro(sola(cat(1, 'A', -1, 'Almacén', null, [prod(1, 'x', -1, 'Almacén', 1)]))).categorias).toEqual([])
  })
})
