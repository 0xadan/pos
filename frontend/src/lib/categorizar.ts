// Categorizar productos ya cargados (RF-62, HU-05): sugerencias de la IA de a un lote, siguiendo desde donde quedó la
// última vez en este equipo, y cambio de categoría de varios productos juntos.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import type { ClienteImportador, LoteSugerencias, ResultadoAplicar } from './importadorApi'

const CLAVE_DESDE = 'pos.categorias.desde'
/** Tope de productos por pedido de aplicar (ADR 0009). */
const TOPE_APLICAR = 100

type Almacen = Pick<Storage, 'getItem' | 'setItem'>

function almacenLocal(): Almacen | null {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage
  } catch {
    return null
  }
}

function leerDesde(a: Almacen | null): number {
  try {
    const n = Number(a?.getItem(CLAVE_DESDE) ?? 0)
    return Number.isSafeInteger(n) && n > 0 ? n : 0
  } catch {
    return 0
  }
}

function guardarDesde(desde: number, a: Almacen | null): void {
  try {
    a?.setItem(CLAVE_DESDE, String(desde))
  } catch {
    // Sin almacenamiento, la próxima vez empieza de cero.
  }
}

/** Pide un lote y anota dónde quedó. `desde` null = seguir desde la última vez; si ahí no queda ninguno, los primeros. */
export async function pedirLote(cliente: Pick<ClienteImportador, 'sugerirProductos'>, desde: number | null, a: Almacen | null = almacenLocal()): Promise<{ desde: number; lote: LoteSugerencias }> {
  let d = desde ?? leerDesde(a)
  let lote = await cliente.sugerirProductos(d)
  if (d > 0 && lote.siguiente_desde_id === null && lote.sugerencias.length + lote.sin_sugerencia.length === 0) {
    d = 0
    lote = await cliente.sugerirProductos(0)
  }
  guardarDesde(d, a)
  return { desde: d, lote }
}

export interface ProductoACambiar {
  id: number
  categoriaId: number
  marca: string | null
}

/** Pasa los productos a la categoría; los que ya están ahí no se mandan. `rechazados` = los que el servidor no aceptó. */
export async function cambiarCategoria(api: Api, productos: readonly ProductoACambiar[], categoriaId: number): Promise<{ aplicados: number[]; rechazados: number }> {
  const items = productos
    .filter((p) => p.categoriaId !== categoriaId)
    .map((p) => ({ producto_id: p.id, categoria_id_actual: p.categoriaId, marca_actual: p.marca, categoria_id: categoriaId, categoria_nueva: null, marca: null }))
  const aplicados: number[] = []
  for (let i = 0; i < items.length; i += TOPE_APLICAR) {
    try {
      const r = await api.pedir<ResultadoAplicar>('POST', '/api/catalogo/categorizacion/aplicar', { items: items.slice(i, i + TOPE_APLICAR) })
      if (!Array.isArray(r?.aplicados)) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
      aplicados.push(...r.aplicados)
    } catch (e) {
      // Lo de los pedidos anteriores ya quedó guardado: se informa, y el resto cuenta como no cambiado.
      if (aplicados.length === 0) throw e
      break
    }
  }
  return { aplicados, rechazados: items.length - aplicados.length }
}
