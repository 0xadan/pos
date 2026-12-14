// Vista previa del ajuste (T-DIS-04 carril B): POST /api/caja/ticket/ajustes/previa con el mismo cuerpo que
// /ajustes (docs/tareas/T-DIS-04/03-api.md). El prorrateo y el redondeo son del backend (RN-08, shared/dinero):
// el frontend solo muestra las cifras. No guarda, no pide PIN y no audita.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import type { PreviaAjuste } from './modalesDinero'
import type { PedidoAgregarAjuste } from './ticket'

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
  return v
}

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
      }
    },
  }
}
