// Lo que el Dueño recibió con el celular, visto desde la PC (RF-98, CP-117; lámina Q-Pedido-recibido-en-el-celular):
// está hasta que se carga la compra, y «Llegó» la abre con esto.
import type { Api } from './api'

export interface RenglonRecibido {
  productoId: number
  unidadesPorPack: number
  esperadaMilesimas: number
  /** 0: no llegó. */
  recibidaMilesimas: number
}

export interface Recepcion {
  recibidaEn: string
  /** Productos que no llegaron o llegaron de menos. */
  faltaron: number
  renglones: RenglonRecibido[]
}

export interface RecepcionPC {
  recepcion: Recepcion | null
  /** Las fotos del remito. */
  fotos: number[]
}

interface Cruda {
  recepcion: {
    recibida_en: string
    faltaron: number
    renglones: Array<{ producto_id: number; unidades_por_pack: number; esperada_milesimas: number; recibida_milesimas: number }>
  } | null
  fotos: number[]
}

export const urlRemito = (pedidoId: number, fotoId: number): string => `/api/pedidos/${pedidoId}/recepcion/fotos/${fotoId}`

export function crearClienteRecepcion(api: Pick<Api, 'pedir'>) {
  return {
    async ver(pedidoId: number): Promise<RecepcionPC> {
      const { recepcion: r, fotos } = await api.pedir<Cruda>('GET', `/api/pedidos/${pedidoId}/recepcion`)
      return {
        fotos,
        recepcion: r && {
          recibidaEn: r.recibida_en,
          faltaron: r.faltaron,
          renglones: r.renglones.map((x) => ({
            productoId: x.producto_id,
            unidadesPorPack: x.unidades_por_pack,
            esperadaMilesimas: x.esperada_milesimas,
            recibidaMilesimas: x.recibida_milesimas,
          })),
        },
      }
    },
  }
}
export type ClienteRecepcion = ReturnType<typeof crearClienteRecepcion>

/** «Faltaron 2 productos.»; vacío si llegó todo. */
export const textoFaltaron = (n: number): string => (n === 0 ? '' : n === 1 ? 'Faltó 1 producto.' : `Faltaron ${n} productos.`)
