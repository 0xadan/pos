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

/** Lo que llegó de un renglón (RF-98): «2 packs», «1 pack · faltó 1», «12 u. · faltó 4 u.» o «No llegó». */
export function textoLlego(r: { esperadaMilesimas: number; recibidaMilesimas: number; unidadesPorPack: number }, tipo: TipoReposicion): { tono: 'listo' | 'atencion'; texto: string } {
  if (r.recibidaMilesimas === 0) return { tono: 'atencion', texto: 'No llegó' }
  const llego = textoPacks(r.recibidaMilesimas, r.unidadesPorPack, tipo)
  const falta = r.esperadaMilesimas - r.recibidaMilesimas
  if (falta <= 0) return { tono: 'listo', texto: llego }
  const f = cantidadEnPacks(falta, r.unidadesPorPack, tipo)
  // Si lo que llegó y lo que falta van en packs, la palabra no se repite.
  const enPacks = f.enPacks && cantidadEnPacks(r.recibidaMilesimas, r.unidadesPorPack, tipo).enPacks
  return { tono: 'atencion', texto: `${llego} · ${enPacks && f.numero !== '1' ? 'faltaron' : 'faltó'} ${enPacks ? f.numero : textoPacks(falta, r.unidadesPorPack, tipo)}` }
}
