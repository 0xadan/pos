// La lista sugerida del Dueño en el celular (RF-18, RF-78; láminas 04b y 04n): por qué está cada producto, cuánto pedir y
// cuánto suma. Lo que se guarda es un pedido en borrador como cualquier otro (lib/pedidosCelular.ts).
import { formatearKgCorto, importeLinea } from '../../lib/dinero'
import type { ItemReposicion, MotivoPedido, Reposicion } from '../../lib/reposicionApi'
import { nuevoRenglon, textoCantidad, type Renglon } from './pedidosCelular'

export interface RenglonSugerido extends Renglon {
  motivo: MotivoPedido | null
  sugerida: number | null
  /** Vacío si vino de un pedido guardado y no está entre lo sugerido. */
  rubro: string
  /** Unidades que mueven «−» y «+»: el bulto, o 1 si la cantidad no entra en bultos. */
  paso: number
  /** Lo que se sabe del producto; null si no estaba en la lista sugerida. */
  datos: Pick<ItemReposicion, 'vendidoMilesimas' | 'stockMilesimas' | 'anotado'> | null
}

const pasoDe = (r: Pick<Renglon, 'pesable' | 'cantidad' | 'pack'>): number => (!r.pesable && r.pack > 1 && r.cantidad % (r.pack * 1000) === 0 ? r.pack : 1)

/** Lo sugerido y, si había un pedido guardado, sus cantidades: lo sugerido que no lleva queda en cero. */
export function armar(repo: Reposicion, proveedorId: number, guardado: readonly Renglon[] | null): RenglonSugerido[] {
  const items = repo.grupos.find((g) => g.proveedorId === proveedorId)?.items ?? []
  const lista = items.map((i): RenglonSugerido => {
    const g = guardado?.find((r) => r.productoId === i.productoId)
    const r = {
      productoId: i.productoId,
      nombre: i.nombre,
      pesable: i.tipo === 'PESABLE',
      cantidad: guardado === null ? i.cantidadSugeridaMilesimas : (g?.cantidad ?? 0),
      pack: g?.pack ?? i.unidadesPorPack,
      piezas: g?.piezas ?? null,
      costo: i.ultimoCostoCentavos !== null && i.ultimoCostoCentavos > 0 ? i.ultimoCostoCentavos : null,
      motivo: i.motivo ?? null,
      sugerida: i.cantidadSugeridaMilesimas,
      rubro: i.rubroNombre,
      datos: i,
    }
    return { ...r, paso: pasoDe(r) }
  })
  const aMano = (guardado ?? []).filter((g) => !items.some((i) => i.productoId === g.productoId))
  return [...lista, ...aMano.map((g): RenglonSugerido => ({ ...g, motivo: null, sugerida: null, rubro: '', paso: pasoDe(g), datos: null }))]
}

const unPaso = (r: RenglonSugerido): number => 1000 * (r.pesable ? 1 : r.paso)

/** «−» y «+»: de a un bulto, o de a un kilo. En cero queda a la vista. */
export const mover = (lista: readonly RenglonSugerido[], productoId: number, sentido: 1 | -1): RenglonSugerido[] =>
  lista.map((r) => (r.productoId === productoId ? { ...r, cantidad: Math.max(0, r.cantidad + sentido * unPaso(r)), piezas: null } : r))

/** Uno que estaba en cero vuelve; uno nuevo entra al final. */
export function agregar(
  lista: readonly RenglonSugerido[],
  p: { id: number; nombre: string; pesable: boolean; rubro: string; costo: number | null },
): RenglonSugerido[] {
  const esta = lista.find((r) => r.productoId === p.id)
  if (esta) return esta.cantidad > 0 ? [...lista] : mover(lista, p.id, 1)
  return [...lista, { ...nuevoRenglon(p.id, p.nombre, p.pesable), costo: p.costo, motivo: null, sugerida: null, rubro: p.rubro, paso: 1, datos: null }]
}

/** Lo que va en el pedido. */
export const pedidos = (lista: readonly RenglonSugerido[]): RenglonSugerido[] => lista.filter((r) => r.cantidad > 0)
export const cuantos = (lista: readonly RenglonSugerido[]): number => pedidos(lista).length

/** La misma cuenta que el total del pedido en la PC (TotalPedido): cada renglón redondeado. */
export const suma = (lista: readonly RenglonSugerido[]): number =>
  pedidos(lista).reduce((s, r) => s + (r.costo === null ? 0 : importeLinea(r.costo, r.cantidad)), 0)

export const enBultos = (r: RenglonSugerido): string => (r.pesable ? textoCantidad(r) : String(r.cantidad / (r.paso * 1000)))

const unidades = (r: RenglonSugerido, milesimas: number): string => (r.pesable ? formatearKgCorto(milesimas) : String(milesimas / 1000))

/** «Vendiste 21, quedan 0. Lo anotó Marta. Bulto de 12» */
export function detalleDe(r: RenglonSugerido, yo: string): string {
  if (r.datos === null) return 'Agregado a mano'
  const { vendidoMilesimas: vendido, stockMilesimas: stock, anotado } = r.datos
  const queda = stock == null ? '' : `, quedan ${unidades(r, Math.max(0, stock))}`
  return [
    (vendido > 0 ? `Vendiste ${unidades(r, vendido)}` : 'No se vendió') + queda,
    anotado ? (anotado.usuarioNombre === yo ? 'Lo anotaste vos' : `Lo anotó ${anotado.usuarioNombre}`) : '',
    r.paso > 1 ? `Bulto de ${r.paso}` : '',
  ]
    .filter(Boolean)
    .join('. ')
}

export function periodo(r: Pick<Reposicion, 'dias' | 'desdeUltimaCompra'>): string {
  const dias = r.dias === 1 ? '1 día' : `${r.dias} días`
  return r.desdeUltimaCompra ? `Desde la última compra · ${dias}` : `Últimos ${dias}`
}
