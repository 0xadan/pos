// Cliente de GET /api/caja/teclado (RF-27, 10.5): el mapa de atajos vigente
// (config/atajos.json, validado por el backend) y lector_umbral_ms. La forma
// se valida: una respuesta rara no deja a la caja con un mapa a medias.
// T-PC1-11.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export type ModoAtajo = 'escaneo' | 'busqueda' | 'cobro' | 'global'

export interface Atajo {
  accion: string
  tecla: string
  modo: ModoAtajo
  descripcion: string
  etapa: string
  /** Columna de la ayuda H (T-DIS-04, lienzo Ayuda); ausente si el backend no la manda. */
  tema?: TemaAyuda
  /** Texto corto de la ayuda H (lienzo Ayuda). */
  corto?: string
}

/** Columnas de la ayuda H, en el orden del lienzo: Venta, Cobro y panel, Turno y dinero, Otros. T-DIS-04. */
export type TemaAyuda = 'venta' | 'cobro_panel' | 'turno_dinero' | 'otros'

const TEMAS: ReadonlySet<string> = new Set(['venta', 'cobro_panel', 'turno_dinero', 'otros'])

export interface ConfigTeclado {
  lectorUmbralMs: number
  atajos: Atajo[]
  /** Orden de las columnas de la ayuda H (T-DIS-04); ausente con un backend viejo. */
  temas?: TemaAyuda[]
  fijas: string[]
  eliminadas: string[]
  reservadas: string[]
  bloqueadas: string[]
}

export interface ClienteTeclado {
  obtener(): Promise<ConfigTeclado>
}

const MODOS: ReadonlySet<string> = new Set(['escaneo', 'busqueda', 'cobro', 'global'])
const UMBRAL_MIN = 1
const UMBRAL_MAX = 500

function textoNoVacio(v: unknown): v is string {
  return typeof v === 'string' && v !== ''
}

function listaDeTextos(v: unknown): string[] | null {
  if (!Array.isArray(v)) return null
  for (const x of v) if (typeof x !== 'string') return null
  return [...(v as string[])]
}

function atajoValido(v: unknown): Atajo | null {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) return null
  const { accion, tecla, modo, descripcion, etapa, tema, corto } = v as Record<string, unknown>
  if (!textoNoVacio(accion) || !textoNoVacio(tecla) || !textoNoVacio(descripcion) || !textoNoVacio(etapa)) return null
  if (typeof modo !== 'string' || !MODOS.has(modo)) return null
  const a: Atajo = { accion, tecla, modo: modo as ModoAtajo, descripcion, etapa }
  // T-DIS-04: tema y corto son opcionales; un valor raro se ignora (la ayuda cae en «Otros»).
  if (typeof tema === 'string' && TEMAS.has(tema)) a.tema = tema as TemaAyuda
  if (textoNoVacio(corto)) a.corto = corto
  return a
}

function invalida(): never {
  throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

/** Valida y mapea la respuesta; tira ErrorApi 'error_interno' si la forma no es la esperada. */
export function validarConfigTeclado(v: unknown): ConfigTeclado {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) invalida()
  const r = v as Record<string, unknown>
  const u = r.lector_umbral_ms
  if (typeof u !== 'number' || !Number.isInteger(u) || u < UMBRAL_MIN || u > UMBRAL_MAX) invalida()
  if (!Array.isArray(r.atajos) || r.atajos.length === 0) invalida()
  const atajos: Atajo[] = []
  const vistas = new Set<string>()
  for (const x of r.atajos) {
    const a = atajoValido(x)
    if (a === null || vistas.has(a.accion)) invalida()
    vistas.add(a.accion)
    atajos.push(a)
  }
  const fijas = listaDeTextos(r.fijas)
  const eliminadas = listaDeTextos(r.eliminadas)
  const reservadas = listaDeTextos(r.reservadas)
  const bloqueadas = listaDeTextos(r.bloqueadas)
  if (fijas === null || eliminadas === null || reservadas === null || bloqueadas === null) invalida()
  const config: ConfigTeclado = { lectorUmbralMs: u, atajos, fijas, eliminadas, reservadas, bloqueadas }
  const temas = listaDeTextos(r.temas)
  if (temas !== null && temas.every((t) => TEMAS.has(t))) config.temas = temas as TemaAyuda[]
  return config
}

export function crearClienteTeclado(api: Api): ClienteTeclado {
  return {
    async obtener() {
      const r = await api.pedir<unknown>('GET', '/api/caja/teclado')
      return validarConfigTeclado(r)
    },
  }
}
