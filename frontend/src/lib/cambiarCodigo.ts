// «Cambiar» un código de barras del producto (RF-12, T-DIS-13). El backend no tiene una operación para reemplazar el
// texto de un código: si cambia el código se agrega el nuevo y, solo si salió bien, se quita el viejo; así un error a
// mitad de camino nunca deja al producto sin código. Si el código es el mismo, solo cambia el pack (PUT
// /api/codigos/{codigo}). Sin DOM: se prueba con un cliente falso.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import type { ClienteProductos, NuevoCodigo } from './productosApi'

export type ResultadoCambioCodigo =
  | { ok: true }
  /** Nada cambió: el producto sigue con el código viejo. */
  | { ok: false; etapa: 'agregar'; error: string }
  /** El nuevo quedó y el viejo también (hay que quitarlo a mano). */
  | { ok: false; etapa: 'quitar'; error: string }

function mensaje(e: unknown): string {
  if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
  return MENSAJE_GENERICO
}

export async function cambiarCodigo(
  api: Pick<ClienteProductos, 'agregarCodigo' | 'quitarCodigo' | 'modificarCodigo'>,
  productoId: number,
  viejo: string,
  nuevo: NuevoCodigo,
): Promise<ResultadoCambioCodigo> {
  const codigo = nuevo.codigo.trim()
  if (codigo === viejo) {
    try {
      await api.modificarCodigo(viejo, productoId, { unidadesPorPack: nuevo.unidadesPorPack, precioPackCentavos: nuevo.precioPackCentavos })
      return { ok: true }
    } catch (e) {
      return { ok: false, etapa: 'agregar', error: mensaje(e) }
    }
  }
  try {
    await api.agregarCodigo(productoId, { ...nuevo, codigo })
  } catch (e) {
    return { ok: false, etapa: 'agregar', error: mensaje(e) }
  }
  try {
    await api.quitarCodigo(viejo)
    return { ok: true }
  } catch (e) {
    return { ok: false, etapa: 'quitar', error: `Se agregó el código nuevo, pero no se pudo quitar ${viejo}: ${mensaje(e)} Quitalo con la ✕.` }
  }
}
