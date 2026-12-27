// Textos de la pantalla de Productos como el lienzo (T-DIS-06 carril A; relevamiento b.1 y b.2). Puro, sin DOM.
// Importes en centavos enteros: el formato sale de dinero.formatearPantalla. Fechas en Buenos Aires.
import { formatearPantalla } from './dinero'
import type { Categoria, CodigoBarra, Producto, Rubro, TipoProducto } from './productosApi'

const ZONA = 'America/Argentina/Buenos_Aires'

function miles(n: number): string {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, '.')
}

/** «4.012 productos» bajo el título (1.1). */
export function textoCantidadProductos(n: number): string {
  return n === 1 ? '1 producto' : `${miles(n)} productos`
}

/** «7 grupos de precio» (RF-93); «1 grupo de precio». */
export function textoCantidadGrupos(n: number): string {
  return n === 1 ? '1 grupo de precio' : `${miles(n)} grupos de precio`
}

/** Subtítulo de Productos: «4.012 productos» y, si hay grupos de precio, « · 7 grupos de precio». */
export function subtituloProductos(productos: number, grupos: number | null): string {
  return grupos !== null && grupos > 0 ? `${textoCantidadProductos(productos)} · ${textoCantidadGrupos(grupos)}` : textoCantidadProductos(productos)
}

/** Pestañas de Productos : «Productos · 4.012» y «Grupos de precio · 7»; sin la cantidad, solo el nombre. */
export function textoPestana(nombre: string, n: number | null): string {
  return n === null ? nombre : `${nombre} · ${miles(n)}`
}

/** «Etiquetas · 3» en la cabecera (1.3); sin pendientes, «Etiquetas». */
export function textoBotonEtiquetas(pendientes: number): string {
  return pendientes > 0 ? `Etiquetas · ${pendientes}` : 'Etiquetas'
}

export type ChipLista = 'todos' | 'pesables' | 'genericos' | 'bajas'

/** Chips del lienzo; «Sin rubro» no puede existir (el rubro es de la categoría): va «Dados de baja» (1.6). */
export const CHIPS_LISTA: readonly { id: ChipLista; texto: string }[] = [
  { id: 'todos', texto: 'Todos' },
  { id: 'pesables', texto: 'Pesables' },
  { id: 'genericos', texto: 'Genéricos' },
  { id: 'bajas', texto: 'De baja' },
]

/** Filtro de la API para cada chip. «Dados de baja» pide todos y la pantalla deja solo los de baja. */
export function filtroDeChip(c: ChipLista): { tipo: TipoProducto | undefined; incluirBajas: boolean; soloBajas: boolean } {
  return {
    tipo: c === 'pesables' ? 'PESABLE' : c === 'genericos' ? 'PRECIO_LIBRE' : undefined,
    incluirBajas: c === 'bajas',
    soloBajas: c === 'bajas',
  }
}

/** Cómo viaja el texto del buscador: lo tecleado busca como la caja (`buscar`, RF-87); lo leído por el lector, por código exacto (`texto`). */
export function filtroDeTexto(texto: string, codigoLeido: boolean): { texto?: string; buscar?: string } {
  return codigoLeido ? { texto } : { buscar: texto }
}

/** Columna Código (1.7): el principal; el PLU en los pesables y el código genérico en los de precio libre. */
export function codigoDeFila(p: Producto): string {
  if (p.tipo === 'PESABLE' && p.plu !== null) return String(p.plu)
  if (p.tipo === 'PRECIO_LIBRE' && p.codigoGenerico !== null) return p.codigoGenerico
  return p.codigoPrincipal ?? '—'
}

/** Columna Precio (1.9, 1.11): «$12.000/kg», «Precio libre», «—» sin precio. */
export function precioDeFila(p: Producto): string {
  if (p.tipo === 'PRECIO_LIBRE') return 'Importe libre'
  const c = p.tipo === 'PESABLE' ? p.precioKgCentavos : p.precioVentaCentavos
  if (c === null) return '—'
  return p.tipo === 'PESABLE' ? `${formatearPantalla(c)}/kg` : formatearPantalla(c)
}

/** Texto del chip de un código (2.6): «7790895000997 · pack ×6 · $8.500». */
export function textoPrecioPack(c: Pick<CodigoBarra, 'codigo' | 'unidadesPorPack' | 'precioPackCentavos'>): string {
  if (c.unidadesPorPack <= 1) return c.codigo
  const precio = c.precioPackCentavos !== null ? ` · ${formatearPantalla(c.precioPackCentavos)}` : ''
  return `${c.codigo} · pack ×${c.unidadesPorPack}${precio}`
}

const formatoDia = new Intl.DateTimeFormat('en-CA', { timeZone: ZONA, year: 'numeric', month: '2-digit', day: '2-digit' })

/** Días de calendario (en Buenos Aires) desde 1970: sirve para restar fechas. */
function diaBA(f: Date): number {
  const [a, m, d] = formatoDia.format(f).split('-').map(Number)
  return Math.round(Date.UTC(a, m - 1, d) / 86_400_000)
}

/** Columna «Precio cambiado» (1.7): hoy, ayer, hace 3 días, hace 1 semana, hace 2 meses… */
export function textoPrecioCambiado(iso: string, ahora: Date = new Date()): string {
  const f = new Date(iso)
  if (Number.isNaN(f.getTime())) return ''
  const dias = Math.max(0, diaBA(ahora) - diaBA(f))
  if (dias === 0) return 'hoy'
  if (dias === 1) return 'ayer'
  if (dias < 7) return `hace ${dias} días`
  if (dias < 30) {
    const s = Math.floor(dias / 7)
    return s === 1 ? 'hace 1 semana' : `hace ${s} semanas`
  }
  if (dias < 365) {
    const m = Math.floor(dias / 30)
    return m === 1 ? 'hace 1 mes' : `hace ${m} meses`
  }
  return 'hace más de un año'
}

/** Rubro fijo de la categoría elegida (2.7: el producto no tiene rubro propio). */
export function rubroDeCategoria(categoriaId: number | null, categorias: readonly Categoria[], rubros: readonly Rubro[]): string {
  if (categoriaId === null) return ''
  const c = categorias.find((x) => x.id === categoriaId)
  if (!c) return ''
  return rubros.find((r) => r.id === c.rubroId)?.nombre ?? ''
}

const formatoFechaCorta = new Intl.DateTimeFormat('es-AR', { timeZone: ZONA, day: '2-digit', month: '2-digit', year: '2-digit' })

/** Fecha corta del historial de la ficha (T-DIS-23): «12/12/26», en Buenos Aires. */
export function fechaCortaHistorial(iso: string): string {
  const f = new Date(iso)
  if (Number.isNaN(f.getTime())) return iso
  const p = Object.fromEntries(formatoFechaCorta.formatToParts(f).map((x) => [x.type, x.value]))
  return `${p.day}/${p.month}/${p.year}`
}

const formatoHistorial = new Intl.DateTimeFormat('es-AR', {
  timeZone: ZONA,
  day: '2-digit',
  month: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

/** Fecha del historial (2.5, guía): «14/12 17:06». */
export function fechaHistorial(iso: string): string {
  const f = new Date(iso)
  if (Number.isNaN(f.getTime())) return iso
  const p = Object.fromEntries(formatoHistorial.formatToParts(f).map((x) => [x.type, x.value]))
  return `${p.day}/${p.month} ${p.hour}:${p.minute}`
}

/** La lista con el recién dado de alta a la vista: viene por orden de carga y puede caer en otra página (U-055). */
export function conElRecienCreado(lista: Producto[], nuevo: Producto | null, hayFiltros = false): Producto[] {
  // Con un filtro o una búsqueda puestos puede no cumplirlos; dado de baja ya no va entre los activos.
  if (nuevo === null || hayFiltros || nuevo.activo === false) return lista
  return lista.some((p) => p.id === nuevo.id) ? lista : [nuevo, ...lista]
}
