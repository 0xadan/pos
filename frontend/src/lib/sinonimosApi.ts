// Cliente HTTP de los sinónimos de búsqueda (RF-87, T-PC5-11). Solo Dueño.
// Sin edición: se crea, se activa o desactiva y se quita (baja lógica). Sin reintentos automáticos en POST.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export type TipoSinonimo = 'PALABRA' | 'CATEGORIA'

export interface Sinonimo {
  id: number
  termino: string
  tipo: TipoSinonimo
  equivalente: string | null
  categoriaId: number | null
  categoriaNombre: string | null
  ambosSentidos: boolean
  activo: boolean
}

/** Cuerpo completo del POST: lo que no aplica va en null/false. */
export interface DatosSinonimo {
  termino: string
  tipo: TipoSinonimo
  equivalente: string | null
  categoria_id: number | null
  ambos_sentidos: boolean
}

export interface ClienteSinonimos {
  listar(soloActivos?: boolean): Promise<Sinonimo[]>
  crear(datos: DatosSinonimo): Promise<Sinonimo>
  activar(id: number): Promise<Sinonimo>
  desactivar(id: number): Promise<Sinonimo>
  quitar(id: number): Promise<void>
}

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function texto(v: unknown): string | null {
  return typeof v === 'string' ? v : null
}

function mapear(v: unknown): Sinonimo {
  if (typeof v !== 'object' || v === null) throw invalido()
  const r = v as Record<string, unknown>
  if (typeof r.id !== 'number' || typeof r.termino !== 'string' || (r.tipo !== 'PALABRA' && r.tipo !== 'CATEGORIA')) throw invalido()
  return {
    id: r.id,
    termino: r.termino,
    tipo: r.tipo,
    equivalente: texto(r.equivalente),
    categoriaId: typeof r.categoria_id === 'number' ? r.categoria_id : null,
    categoriaNombre: texto(r.categoria_nombre),
    ambosSentidos: r.ambos_sentidos === true,
    activo: r.activo === true,
  }
}

function exigirId(id: number): void {
  if (!Number.isSafeInteger(id) || id <= 0) throw new ErrorApi('datos_invalidos', 'Ese número no es válido.', 0)
}

export function crearClienteSinonimos(api: Api): ClienteSinonimos {
  return {
    async listar(soloActivos) {
      const ruta = soloActivos === undefined ? '/api/sinonimos' : `/api/sinonimos?solo_activos=${soloActivos ? 'true' : 'false'}`
      const r = await api.pedir<unknown>('GET', ruta)
      if (!Array.isArray(r)) throw invalido()
      return r.map(mapear)
    },
    async crear(datos) {
      return mapear(await api.pedir<unknown>('POST', '/api/sinonimos', datos))
    },
    async activar(id) {
      exigirId(id)
      return mapear(await api.pedir<unknown>('POST', `/api/sinonimos/${id}/activar`))
    },
    async desactivar(id) {
      exigirId(id)
      return mapear(await api.pedir<unknown>('POST', `/api/sinonimos/${id}/desactivar`))
    },
    async quitar(id) {
      exigirId(id)
      await api.pedir<void>('DELETE', `/api/sinonimos/${id}`)
    },
  }
}
