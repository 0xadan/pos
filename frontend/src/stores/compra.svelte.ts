// Borrador de la compra en curso (RF-65). Vive en el módulo para no perderse al
// salir a la caja y volver; se reinicia al guardar. T-PC1-21.
import { hoyAR } from '../components/compras/fecha'
import { borradorVacio, type Borrador } from '../lib/compra'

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
