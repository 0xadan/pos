// Vista previa del ajuste (T-DIS-04 carril B): POST /api/caja/ticket/ajustes/previa con el mismo cuerpo que
// /ajustes (docs/tareas/T-DIS-04/03-api.md). El prorrateo y el redondeo son del backend (RN-08, shared/dinero):
// el frontend solo muestra las cifras. No guarda, no pide PIN y no audita.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { formatearPantalla } from './dinero'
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
        ...(r.vale === undefined ? {} : { vale: r.vale === 'MANO' || r.vale === 'MONTO' ? r.vale : null }),
        totalActualCentavos: entero(r.total_actual_centavos),
        ajusteCentavos: entero(r.ajuste_centavos),
        totalNuevoCentavos: entero(r.total_nuevo_centavos),
        ofertaBajoMargen: Array.isArray(r.oferta_bajo_margen) ? r.oferta_bajo_margen.filter((n): n is string => typeof n === 'string') : [],
      }
    },
  }
}

/** T-NUE-160: el descuento a mano al total no se suma al de monto; vale el mayor. */
export function textoValeMonto(p: Pick<PreviaAjuste, 'vale' | 'ajusteCentavos'>): { aviso: string; enPausa: string | null } | null {
  if (p.vale === 'MONTO') return { aviso: 'No se suma: vale el descuento por monto.', enPausa: `Descuento de ${formatearPantalla(Math.abs(p.ajusteCentavos))}, en pausa` }
  if (p.vale === 'MANO') return { aviso: 'Reemplaza al descuento por monto.', enPausa: null }
  return null
}

/** El rechazo de la previa que va debajo de «Cuánto»: el descuento haría pagar más. Otro error no se muestra ahí. */
export function rechazoDePrevia(e: unknown): string | null {
  return e instanceof ErrorApi && e.codigo === 'datos_invalidos' && e.message.includes('pierde el descuento por monto') ? e.message : null
}

/** RN-31: el aviso del descuento a mano. Solo nombres: el cajero no ve costos ni márgenes (RN-21). */
export function textoBajoMargen(nombres: readonly string[]): { titulo: string; texto: string } | null {
  if (nombres.length === 0) return null
  const quienes = nombres.length === 1 ? nombres[0] : nombres.length === 2 ? `${nombres[0]} y ${nombres[1]}` : `${nombres[0]} y ${nombres.length - 1} más`
  return { titulo: `${quienes} ya ${nombres.length === 1 ? 'está' : 'están'} en oferta.`, texto: 'Con este descuento queda por debajo del margen mínimo.' }
}
