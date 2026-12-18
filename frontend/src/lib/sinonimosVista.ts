// Lógica de la pantalla «Sinónimos de búsqueda» (RF-87, T-PC5-11), sin DOM. La validación local repite la del
// backend (`catalogo/dominio/sinonimo.go`) con sus mismos textos; el backend valida igual.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import type { ClienteSinonimos, DatosSinonimo, TipoSinonimo } from './sinonimosApi'

export const MAX_PALABRA = 50

export type CampoSinonimo = 'termino' | 'equivalente' | 'categoria'

export interface ErrorCampo {
  campo: CampoSinonimo | null
  mensaje: string
}

export interface BorradorSinonimo {
  tipo: TipoSinonimo
  termino: string
  equivalente: string
  /** Id de categoría como texto del desplegable ('' = sin elegir). */
  categoriaId: string
  ambosSentidos: boolean
}

/** Igual que `NormalizarTexto` del backend: minúsculas, sin tildes ni diéresis (ñ → n), espacios colapsados. */
export function normalizar(texto: string): string {
  return texto
    .normalize('NFD')
    .replace(/\p{M}/gu, '')
    .toLowerCase()
    .replace(/\s+/gu, ' ')
    .trim()
}

function unaPalabra(texto: string, campo: 'termino' | 'equivalente'): ErrorCampo | null {
  const n = normalizar(texto)
  const nombre = campo === 'termino' ? 'la palabra' : 'la palabra equivalente'
  if (n === '') return { campo, mensaje: `Falta ${nombre}.` }
  if (n.includes(' ')) return { campo, mensaje: 'Va una sola palabra.' }
  if ([...n].length > MAX_PALABRA) return { campo, mensaje: `Es muy larga la palabra de ${nombre} (hasta ${MAX_PALABRA} letras).` }
  return null
}

/** Primer error del borrador (en el orden del backend) o null si se puede mandar. */
export function validarBorrador(b: BorradorSinonimo): ErrorCampo | null {
  const t = unaPalabra(b.termino, 'termino')
  if (t) return t
  if (b.tipo === 'PALABRA') {
    const e = unaPalabra(b.equivalente, 'equivalente')
    if (e) return e
    if (normalizar(b.equivalente) === normalizar(b.termino)) return { campo: 'equivalente', mensaje: 'La palabra y su equivalente son la misma.' }
    return null
  }
  if (b.categoriaId === '' || !(Number(b.categoriaId) > 0)) return { campo: 'categoria', mensaje: 'Elegí la categoría.' }
  return null
}

/** Cuerpo completo del POST; lo que no aplica va en null/false. */
export function armarCuerpo(b: BorradorSinonimo): DatosSinonimo {
  if (b.tipo === 'PALABRA') {
    return { termino: normalizar(b.termino), tipo: 'PALABRA', equivalente: normalizar(b.equivalente), categoria_id: null, ambos_sentidos: b.ambosSentidos }
  }
  return { termino: normalizar(b.termino), tipo: 'CATEGORIA', equivalente: null, categoria_id: Number(b.categoriaId), ambos_sentidos: false }
}

export interface Sentido {
  simbolo: '↔' | '→'
  nombre: string
}

export function sentido(ambos: boolean): Sentido {
  return ambos ? { simbolo: '↔', nombre: 'en los dos sentidos' } : { simbolo: '→', nombre: 'en un solo sentido' }
}

/** Error del servidor (o de red) con el campo que va en rojo. Solo la categoría tiene campo propio. */
export function errorDelServidor(e: unknown): ErrorCampo {
  if (e instanceof ErrorApi) {
    const mensaje = e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return { campo: e.codigo === 'padre_inactivo' || e.codigo === 'no_existe' ? 'categoria' : null, mensaje }
  }
  return { campo: null, mensaje: MENSAJE_GENERICO }
}

export function mensajeDeCarga(e: unknown): string {
  if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
  return MENSAJE_GENERICO
}

export type ResultadoAlta = { ok: true } | { ok: false; error: ErrorCampo }

/** Valida, arma el cuerpo y manda el alta. */
export async function enviarAlta(api: ClienteSinonimos, b: BorradorSinonimo): Promise<ResultadoAlta> {
  const local = validarBorrador(b)
  if (local) return { ok: false, error: local }
  try {
    await api.crear(armarCuerpo(b))
    return { ok: true }
  } catch (e) {
    return { ok: false, error: errorDelServidor(e) }
  }
}

export const BORRADOR_VACIO: BorradorSinonimo = { tipo: 'PALABRA', termino: '', equivalente: '', categoriaId: '', ambosSentidos: true }
