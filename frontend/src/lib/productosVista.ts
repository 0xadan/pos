// Textos de la pantalla de Productos como el lienzo (T-DIS-06 carril A; relevamiento b.1 y b.2). Puro, sin DOM.
// Importes en centavos enteros: el formato sale de dinero.formatearPantalla. Fechas en Buenos Aires.
import { formatearPantalla } from './dinero'
import type { Categoria, Producto, Rubro, TipoProducto } from './productosApi'

const ZONA = 'America/Argentina/Buenos_Aires'

function miles(n: number): string {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, '.')
}

/** Pestañas de Productos : «Productos · 4.012» y «Grupos de precio · 7»; sin la cantidad, solo el nombre. */
export function textoPestana(nombre: string, n: number | null): string {
  return n === null ? nombre : `${nombre} · ${miles(n)}`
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

/** Columna Precio (1.9, 1.11): «$12.000/kg», «Precio libre», «—» sin precio. */
export function precioDeFila(p: Producto): string {
  if (p.tipo === 'PRECIO_LIBRE') return 'Importe libre'
  const c = p.tipo === 'PESABLE' ? p.precioKgCentavos : p.precioVentaCentavos
  if (c === null) return '—'
  return p.tipo === 'PESABLE' ? `${formatearPantalla(c)}/kg` : formatearPantalla(c)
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
