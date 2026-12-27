// «Categorías y rubros» (P-Categorias; ADR 0086, propuesta 0161 punto 15): lo que dice cada rubro y si se puede borrar.
import type { ResumenRubro } from './rubrosAjustesApi'

type Resumen = Pick<ResumenRubro, 'noBorrable' | 'productos'>

/** Debajo del rubro: por qué no se puede borrar o que se puede; con productos, solo cuántas categorías tiene. */
export function detalleRubro(categorias: number, res: Resumen | undefined): string {
  if (res?.noBorrable === 'cuit') return 'Lo usa un CUIT'
  if (res?.noBorrable === 'cuenta') return 'Lo usa una cuenta de cobro'
  if (res?.noBorrable === null && res.productos === 0) return 'Se puede borrar'
  return categorias === 1 ? '1 categoría' : `${categorias} categorías`
}

/** «Borrar» se dibuja solo donde se puede; sin el resumen todavía no se sabe. */
export function sePuedeBorrarRubro(res: Resumen | undefined): boolean {
  return res !== undefined && res.noBorrable === null
}
