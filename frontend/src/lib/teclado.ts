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
}

export interface ConfigTeclado {
  lectorUmbralMs: number
  atajos: Atajo[]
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
  const { accion, tecla, modo, descripcion, etapa } = v as Record<string, unknown>
  if (!textoNoVacio(accion) || !textoNoVacio(tecla) || !textoNoVacio(descripcion) || !textoNoVacio(etapa)) return null
  if (typeof modo !== 'string' || !MODOS.has(modo)) return null
  return { accion, tecla, modo: modo as ModoAtajo, descripcion, etapa }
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
  return { lectorUmbralMs: u, atajos, fijas, eliminadas, reservadas, bloqueadas }
}

export function crearClienteTeclado(api: Api): ClienteTeclado {
  return {
    async obtener() {
      const r = await api.pedir<unknown>('GET', '/api/caja/teclado')
      return validarConfigTeclado(r)
    },
  }
}
