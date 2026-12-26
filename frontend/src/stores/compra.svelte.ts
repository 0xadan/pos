// Borrador de la compra en curso (RF-65). Vive en el módulo para no perderse al
// salir a la caja y volver; se reinicia al guardar. T-PC1-21.
import { hoyAR } from '../components/compras/fecha'
import { borradorVacio, type Borrador } from '../lib/compra'
import type { CompraPrecargada } from '../lib/compraPrecargada'
import type { RevisionCosto } from '../lib/comprasApi'

// La clave identifica el borrador: repetir el envío no duplica la compra.
const nuevo = (): Borrador => borradorVacio(crypto.randomUUID(), hoyAR())

export const compraEnCurso = $state<{ borrador: Borrador }>({ borrador: nuevo() })

export function reiniciarCompra(): void {
  compraEnCurso.borrador = nuevo()
}

/** Si no se cargó nada, arranca de nuevo para que la fecha sea la de hoy. */
export function refrescarCompraSinUsar(): void {
  const b = compraEnCurso.borrador
  if (b.proveedorId === null && b.numero === '' && b.lineas.length === 0) reiniciarCompra()
}

/**
 * La compra recién guardada (RF-65, RF-72, HU-20). Las alertas de costo no se guardan en el backend (decisión 3 del
 * plan T-PC5-09): se ven en el detalle mientras se vuelva a la misma compra sin pasar por la lista (AdD 1).
 */
export interface CompraGuardadaInfo {
  id: number
  origen: 'boleta' | 'mano'
  alertasCosto: RevisionCosto[]
  /** Texto del backend cuando la foto no se pudo archivar (la compra sí quedó guardada). */
  avisoFoto: string | null
  /** `producto_id` de las líneas pesables: llevan «kg» y «/kg». */
  pesables: number[]
  /** Faltó alguna revisión para armar las alertas de un 200 de repetición. */
  alertasNoDisponibles: boolean
  /** Aviso suave cuando no se pudo recordar cómo pasa los precios el proveedor (RF-92); la compra sí quedó guardada. */
  avisoRecordar?: string | null
  /** Los vencimientos que no se pudieron pasar a la ficha (RF-36); la compra sí quedó guardada. */
  avisoVence?: string | null
  /** Productos a los que ya se les aplicó el precio desde las alertas: al volver a la compra no se ofrecen de nuevo. */
  preciosAplicados?: number[]
}

export const compraGuardada = $state<{ actual: CompraGuardadaInfo | null }>({ actual: null })

export function recordarCompraGuardada(info: CompraGuardadaInfo): void {
  compraGuardada.actual = info
}

/** La compra guardada si es la de ese id; null si no. No la borra. */
export function compraGuardadaDe(id: number): CompraGuardadaInfo | null {
  const g = compraGuardada.actual
  return g !== null && g.id === id ? g : null
}

/** Anota los productos con el precio ya aplicado en la compra recién guardada (si sigue siendo esa). */
export function anotarPreciosAplicados(id: number, productos: number[]): void {
  const g = compraGuardadaDe(id)
  if (g === null) return
  const antes = g.preciosAplicados ?? []
  g.preciosAplicados = [...antes, ...productos.filter((p) => !antes.includes(p))]
}

export function olvidarCompraGuardada(): void {
  compraGuardada.actual = null
}

/** Una compra con datos ya puestos (pedido que llegó, corrección, ficha del proveedor) que espera a «Cargar compra». */
export const compraPrecargada = $state<{ actual: CompraPrecargada | null }>({ actual: null })

/** La deja lista; después hay que ir a «Cargar compra», que la toma (y pregunta si hay otra a medio cargar). */
export function precargarCompra(c: CompraPrecargada): void {
  compraPrecargada.actual = c
}
