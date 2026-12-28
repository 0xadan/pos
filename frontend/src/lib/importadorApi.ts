// Importar desde StarPOS por pantalla (N8, T-NUE-06; RF-49, RF-62). Solo el Dueño. Sin estado en el servidor: el
// archivo se vuelve a subir en cada paso (multipart `archivo` + `opciones`). Importes en centavos enteros.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { validadores } from './respuesta'

const { invalido } = validadores()

export type Separador = ',' | ';'
export type Codificacion = 'UTF-8' | 'Windows-1252'

export interface OpcionesImportar {
  separador?: Separador
  codificacion?: Codificacion
  mapeo?: Record<string, string>
  actualizar_existentes?: boolean
  sumar_iva_al_costo?: boolean
  incluir_inactivos?: boolean
}

export interface Analisis {
  codificacion: string
  separador: string
  columnas: string[]
  mapeo_sugerido: Record<string, string>
  filas_total: number
  primeras_filas: string[][]
}

export type EstadoFila = 'nuevo' | 'existe' | 'descartado' | 'error'

export interface FilaImportacion {
  fila: number
  estado: EstadoFila
  renumerado: boolean
  /** Entra (o ya está), pero conviene revisarlo: el motivo va en `mensaje`. */
  advertencia: boolean
  /** Falta en la vista previa de un alta y en lo que no entra. */
  producto_id?: number
  referencia_original: string
  barra_original: string
  barra_final: string
  nombre: string
  categoria: string
  marca: string
  precio_centavos: number
  mensaje: string
}

/** Respuesta de previsualizar e importar. Se conserva entera (`crudo`) porque «Descargar» la manda tal cual. */
export interface Resumen {
  totales: {
    leidos: number
    nuevos: number
    existentes: number
    con_error: number
    descartados: number
  }
  detalle: FilaImportacion[]
}

export interface SugerenciaCategoria {
  rubro_id: number
  rubro: string
  categoria_id: number | null
  categoria: string
  marca: string
}

export interface FilaSugerida extends SugerenciaCategoria {
  fila: number
}

export interface SugerenciaProducto {
  producto_id: number
  nombre: string
  marca_actual: string | null
  categoria_actual: { id: number; nombre: string }
  sugerencia: SugerenciaCategoria
  aplicar_categoria: boolean
  aplicar_marca: boolean
}

export interface LoteSugerencias {
  sugerencias: SugerenciaProducto[]
  sin_sugerencia: { producto_id: number; nombre?: string; motivo: string }[]
  siguiente_desde_id: number | null
}

export interface ResultadoAplicar {
  aplicados: number[]
  rechazados: { producto_id: number; mensaje: string }[]
}

export interface ClienteImportador {
  /** Tope de tamaño configurado para el archivo; null si no se pudo saber. */
  maxArchivoBytes(): Promise<number | null>
  analizar(archivo: File, o: OpcionesImportar): Promise<Analisis>
  previsualizar(archivo: File, o: OpcionesImportar): Promise<Resumen>
  importar(archivo: File, o: OpcionesImportar): Promise<Resumen>
  /** El resumen (o una parte de sus filas) como CSV. */
  exportar(resumen: Resumen): Promise<Blob>
  sugerirFilas(filas: { fila: number; nombre: string; marca: string }[]): Promise<FilaSugerida[]>
  sugerirProductos(desdeId: number): Promise<LoteSugerencias>
  aplicar(items: SugerenciaProducto[]): Promise<ResultadoAplicar>
}

const RUTA = '/api/catalogo/importar/starpos'

function formulario(archivo: File, o: OpcionesImportar): FormData {
  const f = new FormData()
  f.append('archivo', archivo, archivo.name)
  f.append('opciones', JSON.stringify(o))
  return f
}

function resumen(v: unknown): Resumen {
  const r = v as Resumen
  if (typeof r?.totales?.nuevos !== 'number' || !Array.isArray(r.detalle)) throw invalido()
  if (r.detalle.some((d) => !Number.isSafeInteger(d.precio_centavos))) throw invalido()
  return r
}

export function crearClienteImportador(api: Api, f: typeof fetch = (...a) => fetch(...a)): ClienteImportador {
  return {
    async maxArchivoBytes() {
      try {
        const r = await api.pedir<{ max_archivo_bytes?: unknown }>('GET', `${RUTA}/config`)
        const n = r?.max_archivo_bytes
        return typeof n === 'number' && n > 0 ? n : null
      } catch {
        return null
      }
    },
    async analizar(archivo, o) {
      const r = await api.pedir<Analisis>('POST', `${RUTA}/analizar`, formulario(archivo, o))
      if (!Array.isArray(r?.columnas) || !Array.isArray(r.primeras_filas)) throw invalido()
      return r
    },
    async previsualizar(archivo, o) {
      return resumen(await api.pedir<unknown>('POST', `${RUTA}/previsualizar`, formulario(archivo, o)))
    },
    async importar(archivo, o) {
      return resumen(await api.pedir<unknown>('POST', RUTA, formulario(archivo, o)))
    },
    async exportar(r) {
      // La respuesta es un CSV, no JSON: va con `fetch` directo.
      const res = await f(`${RUTA}/exportar?formato=csv`, {
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(r),
      })
      if (!res.ok) throw new ErrorApi('error', MENSAJE_GENERICO, res.status)
      return res.blob()
    },
    async sugerirFilas(filas) {
      const r = await api.pedir<{ sugerencias: FilaSugerida[] }>('POST', '/api/ia/categorizacion/sugerir-filas', { filas })
      if (!Array.isArray(r?.sugerencias)) throw invalido()
      return r.sugerencias
    },
    async sugerirProductos(desdeId) {
      const r = await api.pedir<LoteSugerencias>('POST', '/api/ia/categorizacion/sugerir', { categoria_id: null, desde_id: desdeId })
      if (!Array.isArray(r?.sugerencias) || !Array.isArray(r.sin_sugerencia)) throw invalido()
      return r
    },
    async aplicar(items) {
      const r = await api.pedir<ResultadoAplicar>('POST', '/api/catalogo/categorizacion/aplicar', {
        items: items.map((i) => ({
          producto_id: i.producto_id,
          categoria_id_actual: i.categoria_actual.id,
          marca_actual: i.marca_actual,
          categoria_id: i.aplicar_categoria ? i.sugerencia.categoria_id : null,
          categoria_nueva: i.aplicar_categoria && i.sugerencia.categoria_id === null ? { rubro_id: i.sugerencia.rubro_id, nombre: i.sugerencia.categoria } : null,
          marca: i.aplicar_marca && i.sugerencia.marca !== '' ? i.sugerencia.marca : null,
        })),
      })
      if (!Array.isArray(r?.aplicados)) throw invalido()
      return r
    },
  }
}
