// Vista previa del ajuste (T-DIS-04 carril B): POST /api/caja/ticket/ajustes/previa con el mismo cuerpo que
// /ajustes (docs/tareas/T-DIS-04/03-api.md). El prorrateo y el redondeo son del backend (RN-08, shared/dinero):
// el frontend solo muestra las cifras. No guarda, no pide PIN y no audita.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import type { PreviaAjuste } from './modalesDinero'
import type { PedidoAgregarAjuste } from './ticket'
import { validadores } from './respuesta'

const { entero } = validadores({ estado: 0 })

export function crearClientePreviaAjuste(api: Api) {
  return {
    async previa(p: PedidoAgregarAjuste): Promise<PreviaAjuste> {
      const cuerpo: Record<string, unknown> = { tipo: p.tipo, alcance: p.alcance }
      if (p.alcance === 'ITEM' && p.itemId != null) cuerpo.item_id = p.itemId
      cuerpo.modo = p.modo
      cuerpo.valor = p.valor
      const r = await api.pedir<Record<string, unknown> | null>('POST', '/api/caja/ticket/ajustes/previa', cuerpo)
      if (typeof r !== 'object' || r === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return {
        totalActualCentavos: entero(r.total_actual_centavos),
        ajusteCentavos: entero(r.ajuste_centavos),
        totalNuevoCentavos: entero(r.total_nuevo_centavos),
        ofertaBajoMargen: Array.isArray(r.oferta_bajo_margen) ? r.oferta_bajo_margen.filter((n): n is string => typeof n === 'string') : [],
      }
    },
  }
}

/** RN-31: el aviso del descuento a mano. Solo nombres: el cajero no ve costos ni márgenes (RN-21). */
export function textoBajoMargen(nombres: readonly string[]): { titulo: string; texto: string } | null {
  if (nombres.length === 0) return null
  const quienes = nombres.length === 1 ? nombres[0] : nombres.length === 2 ? `${nombres[0]} y ${nombres[1]}` : `${nombres[0]} y ${nombres.length - 1} más`
  return { titulo: `${quienes} ya ${nombres.length === 1 ? 'está' : 'están'} en oferta.`, texto: 'Con este descuento queda por debajo del margen mínimo.' }
}
