// RF-18, CP-87 (T-NUE-136): en «Hoy», lo anotado con «Se acabó» va primero en lo que falta reponer.
import { expect, it } from 'vitest'
import { paraReponer } from './hoyVista'
import type { ItemReposicion, Reposicion } from './reposicionApi'

const item = (productoId: number, extra: Partial<ItemReposicion> = {}): ItemReposicion =>
  ({ productoId, nombre: `P${productoId}`, tipo: 'NORMAL', vendidoMilesimas: 0, cantidadSugeridaMilesimas: 1000, unidadesPorPack: 1, ...extra }) as ItemReposicion
const anotado = { anotadoEn: '2026-12-25T12:00:00Z', usuarioNombre: 'Marta', nivel: 'ACABADO' as const }

it('los anotados van antes que los de stock bajo, también los que no tienen proveedor', () => {
  const r = {
    grupos: [{ proveedorNombre: 'Sur', items: [item(1, { stockMilesimas: 0, stockAvisoMilesimas: 5000 }), item(2, { vendidoMilesimas: 90000 })] }],
    sinProveedor: [item(3, { anotado })],
  } as unknown as Reposicion
  expect(paraReponer(r).filas.map((f) => f.productoId)).toEqual([3, 1, 2])
})
