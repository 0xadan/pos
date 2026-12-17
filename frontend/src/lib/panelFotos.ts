// Regla de la pestaña del panel con fotos (RF-56, RF-63; T-PC5-04, tanda 2): si algún botón de la pestaña tiene
// foto, todos van iguales (misma altura, PLU debajo del nombre); sin ninguna, la pestaña queda como siempre.
import type { ProductoPanel } from './panel'

export function pestanaConFotos(productos: readonly Pick<ProductoPanel, 'fotoUrl'>[]): boolean {
  return productos.some((p) => p.fotoUrl !== null)
}
