// Textos y reglas del panel Control (RF-45, HU-15 @PC-6; dibujos Almacén ControlPrecios*). Puro: sin DOM ni red.
// Las pestañas van por datos: «Auditoría» (la que abre, T-PC6-06) y «Precios desactualizados».
import { formatearPantalla } from './dinero'
import type { TipoFila } from './preciosDesactualizadosApi'

export type PestanaControl = 'auditoria' | 'precios'

export const PESTANAS_CONTROL: readonly { id: PestanaControl; texto: string }[] = [
  { id: 'auditoria', texto: 'Auditoría' },
  { id: 'precios', texto: 'Precios desactualizados' },
]

export const TEXTO_ERROR_PRECIOS = 'No se pudieron cargar los precios.'

/** Cantidad de filas por pedido («Ver más» trae otras tantas). */
export const FILAS_POR_PEDIDO = 100

/** «Precios desactualizados · 14»; sin total (todavía no cargó) o con 0, el nombre solo. */
export function nombrePestana(total: number | null): string {
  const base = 'Precios desactualizados'
  return total !== null && total > 0 ? `${base} · ${total}` : base
}

export function textoDias(n: number): string {
  return n === 1 ? '1 día' : `${n} días`
}

export function textoSobreTabla(dias: number): string {
  return `Más de ${textoDias(dias)} sin cambio`
}

export function textoVacioPrecios(dias: number): string {
  return `No hay productos con el precio sin tocar hace más de ${textoDias(dias)}.`
}

/** Precio de la fila: el pesable por kilo («$9.600 / kg»), el resto el de venta; sin precio, una raya. */
export function textoPrecioFila(p: { tipo: TipoFila; precioVentaCentavos: number | null; precioKgCentavos: number | null }): string {
  if (p.tipo === 'PESABLE' && p.precioKgCentavos !== null) return `${formatearPantalla(p.precioKgCentavos)} / kg`
  if (p.precioVentaCentavos !== null) return formatearPantalla(p.precioVentaCentavos)
  if (p.precioKgCentavos !== null) return `${formatearPantalla(p.precioKgCentavos)} / kg`
  return '—'
}

export function hayMas(cargados: number, total: number): boolean {
  return cargados < total
}
