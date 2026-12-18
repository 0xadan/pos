// Qué muestra la fila de stock de la ficha de producto (RF-19, RN-05, RN-21, T-PC6-04). Puro: decide visibilidad y
// permisos; el backend valida igual. Sin control global, en el alta, o con precio libre no hay fila.
import type { Categoria, Producto } from './productosApi'
import { formatearStock } from './stock'

export interface EntradaFilaStock {
  /** `stock_control_global` (GET /api/configuracion). */
  global: boolean
  /** null = alta antes del primer «Guardar». */
  producto: Pick<Producto, 'tipo' | 'categoriaId' | 'controlaStock' | 'controlaStockEfectivo' | 'stockMilesimas'> | null
  categorias: readonly Pick<Categoria, 'id' | 'controlaStock'>[]
  /** Rol DUENO y verificado con PIN. */
  duenoVerificado: boolean
}

export interface VistaFilaStock {
  visible: boolean
  /** Casilla «Controlar stock» (solo Dueño verificado). */
  casilla: boolean
  /** «Ajustar stock» (solo Dueño verificado y con control efectivo). */
  ajustar: boolean
  /** «Stock 12 unidades» (null = no se muestra). */
  stock: string | null
  /** «Lo controla la categoría.» */
  porCategoria: boolean
}

const SIN_FILA: VistaFilaStock = { visible: false, casilla: false, ajustar: false, stock: null, porCategoria: false }

export function vistaFilaStock(e: EntradaFilaStock): VistaFilaStock {
  const p = e.producto
  if (!e.global || p === null || p.tipo === 'PRECIO_LIBRE') return SIN_FILA
  const efectivo = p.controlaStockEfectivo
  if (!efectivo && !e.duenoVerificado) return SIN_FILA
  const cat = e.categorias.find((c) => c.id === p.categoriaId)
  return {
    visible: true,
    casilla: e.duenoVerificado,
    ajustar: e.duenoVerificado && efectivo,
    stock: efectivo && p.stockMilesimas !== null ? formatearStock(p.stockMilesimas, p.tipo === 'PESABLE') : null,
    porCategoria: efectivo && !p.controlaStock && cat?.controlaStock === true,
  }
}

/**
 * `controla_stock` del PUT/POST de producto o categoría (RF-19): solo lo manda el Dueño verificado y solo si
 * la casilla cambió; si no, no viaja (así el Cajero no recibe un 403 por un valor viejo).
 */
export function controlaStockAEnviar(puede: boolean, actual: boolean, inicial: boolean): boolean | undefined {
  return puede && actual !== inicial ? actual : undefined
}

/** Columna «Stock» y casilla de Categorías: solo con el control global prendido. */
export function textoStockCategoria(controlaStock: boolean): string {
  return controlaStock ? 'Sí' : 'No'
}

/** Alt+S sobre el resultado elegido (RF-19, RN-15): sin elegido no hace nada; si no controla stock, sonido de error. */
export function decidirAlternarStock(elegido: { controlaStockEfectivo: boolean } | undefined): 'alternar' | 'error' | 'nada' {
  if (elegido === undefined) return 'nada'
  return elegido.controlaStockEfectivo ? 'alternar' : 'error'
}
