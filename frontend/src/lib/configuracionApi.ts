// Cliente HTTP de la pantalla de Configuración (RNF-10, RN-21, RF-27, RF-59).
// Las claves de `valores` pasan tal cual: son las de cada archivo. El PIN
// viaja en el cuerpo y no se guarda. Nunca reintenta. T-PC1-24.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export type NombreSeccion = 'flags' | 'comercio' | 'impresora' | 'atajos' | 'cobros_recibidos' | 'balanza' | 'recargos_cuotas'

export interface Seccion {
  huella: string
  pendienteReinicio: boolean
  valores: Record<string, unknown>
}

export interface FlagCatalogo {
  clave: string
  etapa: string
  editable: boolean
  aplica: string
}

/** Formato de etiqueta de balanza que se puede elegir (RF-03); `valor` es lo que va en `balanza_ean`. */
export interface FormatoBalanza {
  clave: string
  nombre: string
  valor: unknown
}

export interface Configuracion {
  flags: Seccion & { catalogo: FlagCatalogo[]; formatosBalanza?: FormatoBalanza[] }
  comercio: Seccion
  impresora: Seccion
  atajos: Seccion
  cobros_recibidos?: Seccion
  balanza?: Seccion
  recargos_cuotas?: Seccion
}

export interface Resultado {
  huella: string
  sinCambios: boolean
  pendienteReinicio: boolean
}

export interface Generico {
  id: number
  codigo: string
  nombre: string
  categoriaId: number
  margenEstimadoPb: number
}

type Objeto = Record<string, unknown>

function invalida(): never {
  throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function objeto(v: unknown): Objeto {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) invalida()
  return v as Objeto
}

function texto(v: unknown): string {
  if (typeof v !== 'string') invalida()
  return v
}

function booleano(v: unknown): boolean {
  if (typeof v !== 'boolean') invalida()
  return v
}

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) invalida()
  return v
}

function seccion(v: unknown): Seccion {
  const o = objeto(v)
  return { huella: texto(o.huella), pendienteReinicio: booleano(o.pendiente_reinicio), valores: objeto(o.valores) }
}

function resultado(v: unknown): Resultado {
  const o = objeto(v)
  return { huella: texto(o.huella), sinCambios: booleano(o.sin_cambios), pendienteReinicio: booleano(o.pendiente_reinicio) }
}

function generico(v: unknown): Generico {
  const o = objeto(v)
  return {
    id: entero(o.id),
    codigo: texto(o.codigo),
    nombre: texto(o.nombre),
    categoriaId: entero(o.categoria_id),
    // Con un Cajero el backend saca el margen (RN-21): ausente o nulo = 0.
    margenEstimadoPb: o.margen_estimado_pb == null ? 0 : entero(o.margen_estimado_pb),
  }
}

const cuerpoGenerico = (d: Omit<Generico, 'id' | 'codigo'>, pin: string) => ({
  nombre: d.nombre,
  categoria_id: d.categoriaId,
  margen_estimado_pb: d.margenEstimadoPb,
  pin,
})

const RUTA = '/api/configuracion'
const rutaGenerico = (codigo: string) => `${RUTA}/genericos/${encodeURIComponent(codigo)}`

export function crearClienteConfiguracion(api: Api) {
  return {
    async obtener(): Promise<Configuracion> {
      const o = objeto(await api.pedir<unknown>('GET', RUTA))
      const catalogo = objeto(o.flags).catalogo
      if (!Array.isArray(catalogo)) invalida()
      return {
        flags: {
          ...seccion(o.flags),
          catalogo: catalogo.map((x) => {
            const f = objeto(x)
            return { clave: texto(f.clave), etapa: texto(f.etapa), editable: booleano(f.editable), aplica: texto(f.aplica) }
          }),
          ...(Array.isArray(objeto(o.flags).formatos_balanza_ean)
            ? {
                formatosBalanza: (objeto(o.flags).formatos_balanza_ean as unknown[]).map((x) => {
                  const f = objeto(x)
                  return { clave: texto(f.clave), nombre: texto(f.nombre), valor: f.valor }
                }),
              }
            : {}),
        },
        comercio: seccion(o.comercio),
        impresora: seccion(o.impresora),
        atajos: seccion(o.atajos),
        ...(o.cobros_recibidos !== undefined ? { cobros_recibidos: seccion(o.cobros_recibidos) } : {}),
        ...(o.balanza !== undefined ? { balanza: seccion(o.balanza) } : {}),
        ...(o.recargos_cuotas !== undefined ? { recargos_cuotas: seccion(o.recargos_cuotas) } : {}),
      }
    },
    async guardar(s: NombreSeccion, d: { huella: string; valores: Record<string, unknown>; pin?: string }): Promise<Resultado> {
      return resultado(await api.pedir<unknown>('PUT', `${RUTA}/${s}`, d))
    },
    async restaurarAtajos(d: { huella: string; pin: string }): Promise<Resultado> {
      return resultado(await api.pedir<unknown>('POST', `${RUTA}/atajos/restaurar`, d))
    },
    async cambiarPin(actual: string, nuevo: string): Promise<void> {
      await api.pedir<unknown>('POST', `${RUTA}/pin-dueno`, { pin_actual: actual, pin_nuevo: nuevo })
    },
    async genericos(): Promise<Generico[]> {
      const r = await api.pedir<unknown>('GET', `${RUTA}/genericos`)
      if (!Array.isArray(r)) invalida()
      return r.map(generico)
    },
    async crearGenerico(d: Omit<Generico, 'id'>, pin: string): Promise<Generico> {
      return generico(await api.pedir<unknown>('POST', `${RUTA}/genericos`, { codigo: d.codigo, ...cuerpoGenerico(d, pin) }))
    },
    async modificarGenerico(codigo: string, d: Omit<Generico, 'id' | 'codigo'>, pin: string): Promise<Generico> {
      return generico(await api.pedir<unknown>('PUT', rutaGenerico(codigo), cuerpoGenerico(d, pin)))
    },
    async bajaGenerico(codigo: string, pin: string): Promise<void> {
      await api.pedir<unknown>('POST', `${rutaGenerico(codigo)}/baja`, { pin })
    },
  }
}

export type ClienteConfiguracion = ReturnType<typeof crearClienteConfiguracion>
