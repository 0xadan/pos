// Rubros: resumen, botón en la caja y borrar (ADR 0086). El color del rubro queda afuera a propósito: se manda el que
// ya tiene (o null) porque el `PUT` pide los dos campos.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export interface ResumenRubro {
  id: number
  color: string | null
  botonEnCaja: boolean
  productos: number
  /** Por qué no se puede borrar; null = se puede. */
  noBorrable: 'con_productos' | 'cuit' | 'cuenta' | null
}

export interface ClienteRubrosAjustes {
  resumen(): Promise<ResumenRubro[]>
  ajustar(id: number, a: { color: string | null; botonEnCaja: boolean }): Promise<void>
  borrar(id: number): Promise<void>
}

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

export function crearClienteRubrosAjustes(api: Api): ClienteRubrosAjustes {
  return {
    async resumen() {
      const r = await api.pedir<unknown>('GET', '/api/rubros/resumen')
      if (!Array.isArray(r)) throw invalido()
      return r.map((v) => {
        const o = v as Record<string, unknown>
        if (typeof o?.id !== 'number' || typeof o.productos !== 'number') throw invalido()
        return { id: o.id, color: typeof o.color === 'string' ? o.color : null, botonEnCaja: o.boton_en_caja === true, productos: o.productos, noBorrable: o.no_borrable === 'con_productos' || o.no_borrable === 'cuit' || o.no_borrable === 'cuenta' ? o.no_borrable : null }
      })
    },
    async ajustar(id, a) {
      await api.pedir<void>('PUT', `/api/rubros/${id}/ajustes`, { color: a.color, boton_en_caja: a.botonEnCaja })
    },
    async borrar(id) {
      await api.pedir<void>('DELETE', `/api/rubros/${id}`)
    },
  }
}
