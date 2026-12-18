// Borrador de la compra en curso (RF-65). Vive en el módulo para no perderse al
// salir a la caja y volver; se reinicia al guardar. T-PC1-21.
import { hoyAR } from '../components/compras/fecha'
import { borradorVacio, type Borrador } from '../lib/compra'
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

export function olvidarCompraGuardada(): void {
  compraGuardada.actual = null
}
