// Textos y reglas del panel Control (RF-45, HU-15 @PC-6; dibujos Almacén ControlPrecios*). Puro: sin DOM ni red.
// Las subpestañas van por datos: «Eventos» (el informe de control, la que abre), «Auditoría» y «Precios desactualizados».
import { formatearPantalla } from './dinero'
import type { TipoFila } from './preciosDesactualizadosApi'

export type PestanaControl = 'eventos' | 'auditoria' | 'precios'

export const PESTANAS_CONTROL: readonly { id: PestanaControl; texto: string }[] = [
  { id: 'eventos', texto: 'Eventos' },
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

/** El aviso de arriba de la tabla. `subieron` solo se dice con todo cargado (null: todavía no se sabe). */
export function textoSobreTabla(dias: number, total: number, subieron: number | null): { titulo: string; resto: string } {
  const titulo = `${total === 1 ? '1 producto lleva' : `${total} productos llevan`} más de ${textoDias(dias)} con el mismo precio.`
  if (subieron === null) return { titulo, resto: '' }
  return { titulo, resto: subieron === 0 ? 'En ninguno subió el costo desde entonces.' : `En ${subieron} subió el costo desde entonces.` }
}

export function textoVacioPrecios(dias: number): string {
  return `Ningún precio lleva más de ${textoDias(dias)} sin cambiar.`
}

/** Precio de la fila: el pesable por kilo («$9.600 / kg»), el resto el de venta; sin precio, una raya. */
export function textoPrecioFila(p: { tipo: TipoFila; precioVentaCentavos: number | null; precioKgCentavos: number | null }): string {
  if (p.tipo === 'PESABLE' && p.precioKgCentavos !== null) return `${formatearPantalla(p.precioKgCentavos)} / kg`
  if (p.precioVentaCentavos !== null) return formatearPantalla(p.precioVentaCentavos)
  if (p.precioKgCentavos !== null) return `${formatearPantalla(p.precioKgCentavos)} / kg`
  return '—'
}

/** «Subió 12 %», «Bajó 5 %», «Igual» o «Sin compras» (de puntos básicos truncados por el backend). */
export function textoVariacionCosto(pb: number | null): string {
  if (pb === null) return 'Sin compras'
  if (pb === 0) return 'Igual'
  const abs = Math.abs(pb)
  const texto = abs < 100 ? `0,${String(Math.floor(abs / 10))}` : String(Math.round(abs / 100))
  return `${pb > 0 ? 'Subió' : 'Bajó'} ${texto} %`
}

export type FiltroPrecios = 'todos' | 'subio' | 'sin_compras'

/** Lo que filtra la pantalla sobre lo cargado: nombre, rubro y qué pasó con el costo. */
export function filtrarPrecios<T extends { nombre: string; rubroNombre: string; costoVariacionPb: number | null }>(
  filas: readonly T[],
  f: { texto: string; rubro: string; filtro: FiltroPrecios },
): T[] {
  const t = f.texto.trim().toLocaleLowerCase('es')
  return filas.filter(
    (p) =>
      (t === '' || p.nombre.toLocaleLowerCase('es').includes(t)) &&
      (f.rubro === '' || p.rubroNombre === f.rubro) &&
      (f.filtro === 'todos' || (f.filtro === 'subio' ? (p.costoVariacionPb ?? 0) > 0 : p.costoVariacionPb === null)),
  )
}

export function hayMas(cargados: number, total: number): boolean {
  return cargados < total
}

/** Subpestaña que pide la ruta `#/informes/control/<sub>` (`partes[0]` es «control»); sin ella o desconocida, «Eventos». */
export function pestanaControlDe(partes: readonly string[]): PestanaControl {
  const sub = partes[1]
  return PESTANAS_CONTROL.find((p) => p.id === sub)?.id ?? 'eventos'
}
