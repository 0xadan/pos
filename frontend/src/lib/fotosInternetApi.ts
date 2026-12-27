// «Buscar fotos que faltan» (RF-12, RF-56, ADR 0135): el servidor busca de fondo, por código de barras, la foto de los
// productos sin foto; acá se sigue el avance y se piden las encontradas para revisar. Ninguna se guarda sola.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { mapearOpcionFoto, type OpcionFoto } from './fotosApi'

export interface BusquedaFotos {
  buscando: boolean
  revisados: number
  total: number
  /** Se cortó porque no contestó ninguna fuente. */
  sinConexion: boolean
  /** Productos con una foto encontrada para revisar. */
  porRevisar: number
  /** Productos con código que todavía no se buscaron. */
  sinBuscar: number
}

export interface FotoPorRevisar {
  productoId: number
  nombre: string
  opciones: OpcionFoto[]
}

export interface ClienteFotosInternet {
  estado(): Promise<BusquedaFotos>
  buscar(): Promise<BusquedaFotos>
  detener(): Promise<BusquedaFotos>
  porRevisar(limite: number): Promise<FotoPorRevisar[]>
  /** Ninguna de las encontradas sirve: no se vuelven a mostrar para revisar. */
  descartar(productoId: number): Promise<void>
}

const invalido = (): ErrorApi => new ErrorApi('error_interno', MENSAJE_GENERICO, 200)

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v) || v < 0) throw invalido()
  return v
}

function mapearEstado(v: unknown): BusquedaFotos {
  if (typeof v !== 'object' || v === null) throw invalido()
  const o = v as Record<string, unknown>
  return {
    buscando: o.buscando === true,
    revisados: entero(o.revisados),
    total: entero(o.total),
    sinConexion: o.sin_conexion === true,
    porRevisar: entero(o.por_revisar),
    sinBuscar: entero(o.sin_buscar),
  }
}

export function crearClienteFotosInternet(api: Api): ClienteFotosInternet {
  return {
    estado: async () => mapearEstado(await api.pedir<unknown>('GET', '/api/fotos-internet')),
    buscar: async () => mapearEstado(await api.pedir<unknown>('POST', '/api/fotos-internet/buscar')),
    detener: async () => mapearEstado(await api.pedir<unknown>('POST', '/api/fotos-internet/detener')),
    async porRevisar(limite) {
      const r = await api.pedir<unknown>('GET', `/api/fotos-internet/por-revisar?limite=${limite}`)
      if (!Array.isArray(r)) throw invalido()
      return r.map((v) => {
        const o = v as Record<string, unknown>
        if (typeof o.nombre !== 'string' || !Array.isArray(o.opciones) || o.opciones.length === 0) throw invalido()
        return { productoId: entero(o.producto_id), nombre: o.nombre, opciones: o.opciones.map(mapearOpcionFoto) }
      })
    },
    descartar: (id) => api.pedir<void>('POST', `/api/productos/${id}/foto/sugerida/descartar`),
  }
}
