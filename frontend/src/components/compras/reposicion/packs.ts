// Cantidades de un pedido mostradas en packs (láminas Q-Reposicion y Q-Pedido-borrador). Cuando lo pedido no entra justo
// en packs, se muestra en unidades; lo que se guarda son siempre milésimas enteras (RNF-12).
import { textoBultos, textoCantidad, textoCantidadCampo } from '../../../lib/reposicionVista'
import type { TipoReposicion } from '../../../lib/reposicionApi'

/** El número que va en el control: packs si entra justo (pack > 1); si no, unidades o kilos. */
export function cantidadEnPacks(milesimas: number, pack: number, tipo: TipoReposicion): { numero: string; enPacks: boolean } {
  if (tipo !== 'PESABLE' && pack > 1 && textoBultos(milesimas, pack) !== null) return { numero: String(milesimas / (pack * 1000)), enPacks: true }
  return { numero: textoCantidadCampo(milesimas, tipo), enPacks: false }
}

/** «4 packs», «1 pack», «13 u.» o «4,5 kg». */
export function textoPacks(milesimas: number, pack: number, tipo: TipoReposicion): string {
  if (tipo === 'PESABLE') return textoCantidad(milesimas, tipo)
  const c = cantidadEnPacks(milesimas, pack, tipo)
  if (c.enPacks) return `${c.numero} ${c.numero === '1' ? 'pack' : 'packs'}`
  return `${c.numero} u.`
}
