// Pantalla «Hoy» del Dueño (lienzo 64be, GestInicio): textos y cuentas de lo que se muestra, sin DOM ni red. Los importes
// vienen calculados del backend (informes, rentabilidad); acá solo se suman medios y se les da formato.
import { formatearCantidadEntera } from './dinero'
import { hrefGestion, hrefSeccionConfiguracion } from './gestion'
import type { PagoPendiente } from './agendaApi'
import type { InformeVentas } from './informesApi'
import type { ProductoRentabilidad } from './rentabilidadApi'
import type { ItemReposicion, Reposicion } from './reposicionApi'
import { textoCantidad } from './reposicionVista'

const DIAS = ['domingo', 'lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábado']
const MESES = ['enero', 'febrero', 'marzo', 'abril', 'mayo', 'junio', 'julio', 'agosto', 'septiembre', 'octubre', 'noviembre', 'diciembre']
const HORA_AR = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', hour: '2-digit', minute: '2-digit', hour12: false })

/** «Sábado 19 de diciembre» de una fecha AAAA-MM-DD. */
export function fechaLarga(fecha: string): string {
  const [a, m, d] = fecha.split('-').map(Number)
  const dia = DIAS[new Date(Date.UTC(a, m - 1, d)).getUTCDay()]
  return `${dia.charAt(0).toUpperCase()}${dia.slice(1)} ${d} de ${MESES[m - 1]}`
}

/** «turno abierto desde las 08:02 (Ana)» o «sin turno abierto». */
export function textoTurno(turno: { apertura: string; usuario: { nombre: string } } | null): string {
  if (turno === null) return 'sin turno abierto'
  const t = Date.parse(turno.apertura)
  return Number.isNaN(t) ? 'turno abierto' : `turno abierto desde las ${HORA_AR.format(new Date(t))} (${turno.usuario.nombre})`
}

const DIGITALES = new Set(['TRANSFERENCIA', 'QR', 'TARJETA'])

/** Lo cobrado por transferencia, QR y tarjeta (lo que se factura solo, RN-04). */
export function cobradoDigitalCentavos(informe: InformeVentas): number {
  return informe.medios.filter((m) => DIGITALES.has(m.medio)).reduce((s, m) => s + m.montoCentavos, 0)
}

/** Productos vendidos cuya ganancia no sale de un costo real (sin costo cargado o estimado). */
export function productosSinCosto(productos: readonly Pick<ProductoRentabilidad, 'gananciaTipo'>[]): number {
  return productos.filter((p) => p.gananciaTipo !== 'real').length
}

export interface FilaVendida {
  nombre: string
  cantidad: string
  montoCentavos: number
}

/** Los tres productos de más venta (por importe). */
export function masVendidos(informe: InformeVentas, n = 3): FilaVendida[] {
  return [...informe.productos]
    .filter((p) => p.montoCentavos > 0)
    .sort((a, b) => b.montoCentavos - a.montoCentavos)
    .slice(0, n)
    .map((p) => {
      if (p.unidad === 'kg') return { nombre: p.nombre, cantidad: textoCantidad(p.cantidadMilesimas, 'PESABLE'), montoCentavos: p.montoCentavos }
      const u = formatearCantidadEntera(p.cantidadMilesimas)
      return { nombre: p.nombre, cantidad: `${u} ${u === '1' ? 'unidad' : 'unidades'}`, montoCentavos: p.montoCentavos }
    })
}

export interface FilaReponer {
  productoId: number
  nombre: string
  proveedor: string
  /** «Quedan 3», «Queda 1,2 kg»; sin stock conocido, «Pedir 6». */
  texto: string
  bajo: boolean
}

function textoQuedan(i: ItemReposicion): string {
  if (i.stockMilesimas == null) return `Pedir ${textoCantidad(i.cantidadSugeridaMilesimas, i.tipo)}`
  const t = textoCantidad(i.stockMilesimas, i.tipo)
  const singular = i.tipo === 'PESABLE' || i.stockMilesimas === 1000
  return `${singular ? 'Queda' : 'Quedan'} ${t}`
}

/** Lo que más urge reponer: con stock conocido, lo que menos queda; sin él, lo que más se vendió. Total y primeros `n`. */
export function paraReponer(r: Reposicion, n = 5): { total: number; filas: FilaReponer[] } {
  const todos = [
    ...r.grupos.flatMap((g) => g.items.map((i) => ({ i, proveedor: g.proveedorNombre }))),
    ...r.sinProveedor.map((i) => ({ i, proveedor: 'Sin proveedor' })),
  ]
  const orden = (x: { i: ItemReposicion }): number => (x.i.stockMilesimas == null ? Number.MAX_SAFE_INTEGER : x.i.stockMilesimas)
  todos.sort((a, b) => orden(a) - orden(b) || b.i.vendidoMilesimas - a.i.vendidoMilesimas)
  return {
    total: todos.length,
    filas: todos.slice(0, n).map(({ i, proveedor }) => ({
      productoId: i.productoId,
      nombre: i.nombre,
      proveedor,
      texto: textoQuedan(i),
      bajo: i.stockMilesimas != null && i.stockAvisoMilesimas != null && i.stockMilesimas <= i.stockAvisoMilesimas,
    })),
  }
}

export interface FilaPago {
  id: number
  proveedor: string
  /** «Vence hoy», «Vence mañana» o «02/01». */
  cuando: string
  urgente: boolean
  montoCentavos: number
}

/** Pagos pendientes que vencen de hoy a siete días, el más cercano primero (los vencidos van en «Hay que resolver»). */
export function pagosDeLaSemana(pagos: readonly PagoPendiente[], n = 3): FilaPago[] {
  return pagos
    .filter((p) => p.estado === 'PENDIENTE' && p.diasParaVencer !== null && p.diasParaVencer >= 0 && p.diasParaVencer <= 7)
    .sort((a, b) => a.vence.localeCompare(b.vence))
    .slice(0, n)
    .map((p) => {
      const [, m, d] = p.vence.split('-')
      return {
        id: p.id,
        proveedor: p.proveedorNombre,
        cuando: p.diasParaVencer === 0 ? 'Vence hoy' : p.diasParaVencer === 1 ? 'Vence mañana' : `${d}/${m}`,
        urgente: (p.diasParaVencer ?? 9) <= 1,
        montoCentavos: p.montoCentavos,
      }
    })
}

export interface AccionAviso {
  /** Rótulo del botón de la fila. */
  rotulo: string
  href: string
}

/** Adónde lleva cada aviso de «Hoy»; los que no tienen pantalla propia (disco lleno) van sin botón. */
export function accionDeAviso(codigo: string): AccionAviso | null {
  if (codigo.startsWith('PAGO_PROVEEDOR')) return { rotulo: 'Ver agenda', href: hrefGestion('compras', 'reposicion', 'agenda') }
  if (codigo === 'PENDIENTE_CAE') return { rotulo: 'Destrabar', href: hrefGestion('facturacion-pendiente') }
  if (codigo.startsWith('BACKUP_')) return { rotulo: 'Revisar', href: hrefSeccionConfiguracion('backup') }
  if (codigo === 'CERTIFICADO_VENCIDO') return { rotulo: 'Renovar', href: hrefSeccionConfiguracion('facturacion') }
  if (codigo === 'CERTIFICADO_POR_VENCER') return { rotulo: 'Renovar', href: hrefSeccionConfiguracion('facturacion') }
  return null
}
