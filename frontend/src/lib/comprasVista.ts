// Presentación de Compras (T-DIS-06 carril B; lienzo Compras y CompraNueva, bocetos CompraDetalle y Proveedores).
// Puro, sin DOM. RF-65, RF-66. Los totales los calcula el backend; acá solo se suman para la tarjeta del mes.
import type { Compra } from './comprasApi'
import type { EstadoLista } from './lista'

export type PeriodoCompras = 'este-mes' | 'mes-pasado' | 'todo' | 'sin-pagar' | 'otro'

// «Otro rango» va como enlace subrayado, igual que en Informes (marco/PildorasPeriodo).
export const PERIODOS_COMPRAS: readonly { id: PeriodoCompras; texto: string; enlace?: boolean }[] = [
  { id: 'este-mes', texto: 'Este mes' },
  { id: 'mes-pasado', texto: 'Mes pasado' },
  { id: 'todo', texto: 'Todo' },
  { id: 'sin-pagar', texto: 'Sin pagar' },
  { id: 'otro', texto: 'Otro rango', enlace: true },
]

function dosCifras(n: number): string {
  return String(n).padStart(2, '0')
}

function ultimoDia(anio: number, mes: number): number {
  // Día 0 del mes siguiente, en UTC (sin zona: solo calendario).
  return new Date(Date.UTC(anio, mes, 0)).getUTCDate()
}

/** Desde/Hasta («AAAA-MM-DD», inclusive) de un período rápido; 'todo', 'sin-pagar' y 'otro' sin fechas. `hoy` en Argentina. */
export function rangoPeriodoCompras(p: PeriodoCompras, hoy: string): { desde: string; hasta: string } {
  if (p === 'todo' || p === 'sin-pagar' || p === 'otro') return { desde: '', hasta: '' }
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

export const MENSAJE_FALTAN_FECHAS = 'Elegí las dos fechas.'
export const MENSAJE_FECHAS_INVERTIDAS = 'La fecha "Desde" es posterior a "Hasta".'

/** «Otro rango»: null si las dos fechas están y van en orden (AAAA-MM-DD); si no, el mensaje que va junto a los campos. */
export function errorOtroRango(desde: string, hasta: string): string | null {
  if (desde === '' || hasta === '') return MENSAJE_FALTAN_FECHAS
  return desde > hasta ? MENSAJE_FECHAS_INVERTIDAS : null
}

/** Total comprado y cantidad de compras (centavos enteros); las anuladas no cuentan. */
export function resumenCompras(compras: readonly Compra[]): { totalCentavos: number; cantidad: number } {
  const vivas = compras.filter((c) => c.anulada !== true)
  return { totalCentavos: vivas.reduce((s, c) => s + c.totalCentavos, 0), cantidad: vivas.length }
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

/** Columna «Pago» de la lista (lienzo 64be): «✓ Pagada», «Queda a pagar · vence 02/01» o «! Vencida hace 2 días»; sin dato, «—». */
export function textoPagoCompra(pago: Compra['pago'], hoy: string): { texto: string; tono: 'pagada' | 'debe' | 'vencida' | 'sin-dato' } {
  if (pago == null) return { texto: '—', tono: 'sin-dato' }
  if (pago.estado === 'PAGADA') return { texto: '✓ Pagada', tono: 'pagada' }
  if (pago.vence === null) return { texto: 'Queda a pagar', tono: 'debe' }
  const corta = fechaDiaMes(pago.vence, hoy).slice(0, 5)
  if (pago.vence >= hoy) return { texto: `Queda a pagar · vence ${corta}`, tono: 'debe' }
  // Días de calendario entre dos AAAA-MM-DD (sin zona).
  const dias = Math.round((Date.parse(hoy) - Date.parse(pago.vence)) / 86_400_000)
  return { texto: `! Vencida hace ${dias} ${dias === 1 ? 'día' : 'días'}`, tono: 'vencida' }
}

/** «1 compra», «8 compras». */
export function textoCompras(n: number): string {
  return n === 1 ? '1 compra' : `${n} compras`
}

/** ¿Hay trabajo hecho a mano en la revisión de una lista (línea editada o producto elegido)? Si sí, «Subir otra» lo confirma. */
export function hayTrabajoEnLista(estado: EstadoLista | null): boolean {
  return estado !== null && estado.lineas.some((l) => l.corregida || l.productoElegido || l.editadaDeVerdad)
}
