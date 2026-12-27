// Validadores de lo que contesta la API (F-102). Un campo mal formado no se muestra: es un error de la API.
// Cada cliente elige su variante con `validadores(...)`; las diferencias quedan a la vista en esa línea.
import { ErrorApi, MENSAJE_GENERICO } from './api'

export interface Variante {
  /** Estado del error. 200: la API contestó algo mal armado. 0: igual que un pedido sin respuesta. */
  estado?: 200 | 0
  /** Los `…ONulo` toman el campo ausente (`undefined`) como nulo. */
  ausenteEsNulo?: boolean
  /** `texto` rechaza el vacío (`textoONulo` no). */
  sinTextoVacio?: boolean
  /** `lista` devuelve [] si viene nula o ausente. */
  listaNulaVacia?: boolean
}

/** El error de una respuesta mal armada, para los clientes que lo tiran en el momento. */
export function fallarRespuesta(): never {
  throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

/** El id que se va a mandar en la ruta: entero mayor a cero; si no, ni se pide. */
export function exigirId(id: number, mensaje = 'Ese número no es válido.'): void {
  if (!Number.isSafeInteger(id) || id <= 0) throw new ErrorApi('datos_invalidos', mensaje, 0)
}

export function validadores({ estado = 200, ausenteEsNulo = false, sinTextoVacio = false, listaNulaVacia = false }: Variante = {}) {
  const invalido = (): ErrorApi => new ErrorApi('error_interno', MENSAJE_GENERICO, estado)
  const esNulo = (v: unknown): boolean => v === null || (ausenteEsNulo && v === undefined)

  function objeto(v: unknown): Record<string, unknown> {
    if (typeof v !== 'object' || v === null || Array.isArray(v)) throw invalido()
    return v as Record<string, unknown>
  }
  function lista(v: unknown): unknown[] {
    if (listaNulaVacia && (v === null || v === undefined)) return []
    if (!Array.isArray(v)) throw invalido()
    return v
  }
  function enteroDesde(v: unknown, minimo = Number.MIN_SAFE_INTEGER): number {
    if (typeof v !== 'number' || !Number.isSafeInteger(v) || v < minimo) throw invalido()
    return v
  }
  // De un solo parámetro a propósito: se usa como `.map(entero)`.
  function entero(v: unknown): number {
    return enteroDesde(v)
  }
  function texto(v: unknown): string {
    if (typeof v !== 'string' || (sinTextoVacio && v === '')) throw invalido()
    return v
  }
  // El de `textoONulo`: en un campo que puede faltar, el vacío vale aunque `texto` lo rechace.
  function textoLibre(v: unknown): string {
    if (typeof v !== 'string') throw invalido()
    return v
  }
  function booleano(v: unknown): boolean {
    if (typeof v !== 'boolean') throw invalido()
    return v
  }
  /** `…ONulo` de cualquier validador, con la regla de ausente de este cliente. */
  function opcional<T>(leer: (v: unknown) => T): (v: unknown) => T | null {
    return (v) => (esNulo(v) ? null : leer(v))
  }
  const enteroONulo = opcional(entero)
  const textoONulo = opcional(textoLibre)

  return { invalido, objeto, lista, entero, enteroDesde, texto, booleano, opcional, enteroONulo, textoONulo }
}
