// Cuándo se ve «Vender sin sistema» (#/sin-sistema…) y cuándo se pasa de una venta a la otra (RF-95, láminas 04h). Puro.
import type { Rol } from './apiCelular'
import type { Pantalla } from './estado'

export const SIN_SISTEMA = '#/sin-sistema'
export const VENDER = '#/mas/vender'

const SIN_VENTA: readonly Pantalla[] = ['cargando', 'vincular', 'instalar', 'dado_de_baja']

/** Sin conexión, sin nadie adentro o con el Dueño o un Cajero. Una venta empezada se termina aunque haya vuelto la conexión. */
export function seVeSinSistema(v: {
  pantalla: Pantalla
  rol: Rol | null
  sinRed: boolean
  enCurso: boolean
  /** Un cobro en línea del que no se sabe: no se carga otra venta que podría ser la misma. */
  hayPendiente?: boolean
}): boolean {
  if (SIN_VENTA.includes(v.pantalla) || v.rol === 'ENCARGADO') return false
  if (v.hayPendiente && !v.enCurso) return false
  return v.sinRed || v.rol !== null || v.enCurso
}

/** A qué venta hay que pasar, o null si está bien donde está. */
export function cambioDeVenta(v: {
  partes: readonly string[]
  rol: Rol | null
  sinRed: boolean
  hayCopia: boolean
  /** Hay un ticket sin sistema, o una venta recién guardada a la vista. */
  enCurso: boolean
  /** La venta con conexión no tiene ticket ni un cobro sin resolver. */
  enLineaLibre: boolean
}): string | null {
  if (v.rol === null || v.rol === 'ENCARGADO') return null
  const [a, b] = v.partes
  if (a === 'mas' && b === 'vender') {
    if (!v.enLineaLibre) return null
    return v.enCurso || (v.sinRed && v.hayCopia) ? SIN_SISTEMA : null
  }
  if (a === 'sin-sistema' && b !== 'guardadas' && !v.sinRed && !v.enCurso) return VENDER
  return null
}
