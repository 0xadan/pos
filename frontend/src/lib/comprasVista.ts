// Presentación de Compras (T-DIS-06 carril B; lienzo Compras y CompraNueva, bocetos CompraDetalle y Proveedores).
// Puro, sin DOM. RF-65, RF-66. Los totales los calcula el backend; acá solo se suman para la tarjeta del mes.
import type { Compra } from './comprasApi'
import type { DatosProveedor } from './proveedores'

export type PeriodoCompras = 'este-mes' | 'mes-pasado' | 'todo' | 'otro'

export const PERIODOS_COMPRAS: readonly { id: PeriodoCompras; texto: string }[] = [
  { id: 'este-mes', texto: 'Este mes' },
  { id: 'mes-pasado', texto: 'Mes pasado' },
  { id: 'todo', texto: 'Todo' },
  { id: 'otro', texto: 'Otro rango' },
]

function dosCifras(n: number): string {
  return String(n).padStart(2, '0')
}

function ultimoDia(anio: number, mes: number): number {
  // Día 0 del mes siguiente, en UTC (sin zona: solo calendario).
  return new Date(Date.UTC(anio, mes, 0)).getUTCDate()
}

/** Desde/Hasta («AAAA-MM-DD», inclusive) de un período rápido; 'todo' y 'otro' sin fechas. `hoy` en Argentina. */
export function rangoPeriodoCompras(p: PeriodoCompras, hoy: string): { desde: string; hasta: string } {
  if (p === 'todo' || p === 'otro') return { desde: '', hasta: '' }
  let anio = Number(hoy.slice(0, 4))
  let mes = Number(hoy.slice(5, 7))
  if (p === 'mes-pasado') {
    mes -= 1
    if (mes === 0) {
      mes = 12
      anio -= 1
    }
  }
  const base = `${anio}-${dosCifras(mes)}`
  return { desde: `${base}-01`, hasta: `${base}-${dosCifras(ultimoDia(anio, mes))}` }
}

/** Total comprado y cantidad de compras (centavos enteros). */
export function resumenCompras(compras: readonly Compra[]): { totalCentavos: number; cantidad: number } {
  return { totalCentavos: compras.reduce((s, c) => s + c.totalCentavos, 0), cantidad: compras.length }
}

function normalizar(t: string): string {
  return t
    .normalize('NFD')
    .replace(/\p{M}/gu, '')
    .toLocaleLowerCase('es-AR')
}

/** Filtra en pantalla por nombre del proveedor o número de factura (la API filtra por fechas y proveedor). */
export function filtrarCompras(compras: readonly Compra[], texto: string, nombreProveedor: (id: number) => string): Compra[] {
  const q = normalizar(texto.trim())
  if (q === '') return [...compras]
  return compras.filter((c) => normalizar(nombreProveedor(c.proveedorId)).includes(q) || normalizar(c.numeroComprobante ?? '').includes(q))
}

/** «12/12» si es del año de `hoy`; si no, «30/11/2025». */
export function fechaDiaMes(fecha: string, hoy: string): string {
  const [a, m, d] = fecha.split('-')
  return a === hoy.slice(0, 4) ? `${d}/${m}` : `${d}/${m}/${a}`
}

/** Subtítulo del detalle: «12/12/2026 · A-0003-00012345». */
export function subtituloDetalle(c: Compra): string {
  const fecha = c.fecha.split('-').reverse().join('/')
  return c.numeroComprobante ? `${fecha} · ${c.numeroComprobante}` : fecha
}

/** Segunda línea de la tarjeta del proveedor: los datos que tenga, separados por «·». */
export function detalleProveedor(p: Pick<DatosProveedor, 'contacto' | 'telefono' | 'diasVisita' | 'cuit' | 'notas'>): string {
  return [p.contacto, p.telefono, p.diasVisita, p.cuit, p.notas].filter((x): x is string => typeof x === 'string' && x.trim() !== '').join(' · ')
}

/** Id de la compra de la subruta `#/compras/<id>`; null en la lista, «nueva» o «proveedores». */
export function compraIdDeRuta(partes: readonly string[]): number | null {
  const p = partes[0]
  if (p === undefined || !/^[0-9]{1,15}$/.test(p)) return null
  const n = Number(p)
  return n > 0 ? n : null
}

/** Subpantalla de `#/compras/listas[/subir]` (T-PC6-01): la comparación (abre ahí) o la subida de una lista. */
export function subrutaListas(partes: readonly string[]): 'comparar' | 'subir' {
  return partes[0] === 'listas' && partes[1] === 'subir' ? 'subir' : 'comparar'
}

/** Id de la lectura del asistente de `#/compras/boleta/lectura/<id>` (RF-83); null en cualquier otra subruta. */
export function lecturaIdDeRuta(partes: readonly string[]): number | null {
  if (partes[0] !== 'boleta' || partes[1] !== 'lectura' || partes.length !== 3) return null
  const p = partes[2]
  if (p === undefined || !/^[0-9]{1,15}$/.test(p)) return null
  const n = Number(p)
  return n > 0 ? n : null
}
