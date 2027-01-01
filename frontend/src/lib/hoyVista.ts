// Pantalla «Hoy» del Dueño (lienzo 64be, GestInicio): textos y cuentas de lo que se muestra, sin DOM ni red. Los importes
// vienen calculados del backend (informes, rentabilidad); acá solo se suman medios y se les da formato.
import { pasoBarra } from './barras'
import { formatearCantidadEntera, formatearPantalla } from './dinero'
import { numeroDeVenta } from './pendientes'
import { montoAbreviado } from './informeVentasVista'
import { restarDias } from './periodo'
import { hrefComisionesCuenta, hrefGestion, hrefSeccionConfiguracion } from './gestion'
import type { PagoPendiente } from './agendaApi'
import type { Cliente } from './clientesApi'
import { resumenDeuda } from './clientesVista'
import type { AvisoCartel } from './cartelesApi'
import { detalleApagada, diaMesDeFecha } from './ofertasVista'
import type { SalidaOferta } from './ofertasApi'
import { avisoSalida } from './participantesOferta'
import type { Aviso } from './saludApi'
import { partirAviso, type AvisoPartido } from './saludVista'
import type { InformeVentas } from './informesApi'
import type { ProductoRentabilidad } from './rentabilidadApi'
import type { ItemReposicion, Reposicion } from './reposicionApi'
import { textoCantidad } from './reposicionVista'

const DIAS = ['domingo', 'lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábado']
const MESES = ['enero', 'febrero', 'marzo', 'abril', 'mayo', 'junio', 'julio', 'agosto', 'septiembre', 'octubre', 'noviembre', 'diciembre']

/** «Sábado 19 de diciembre» de una fecha AAAA-MM-DD. */
export function fechaLarga(fecha: string): string {
  const [a, m, d] = fecha.split('-').map(Number)
  const dia = DIAS[new Date(Date.UTC(a, m - 1, d)).getUTCDay()]
  return `${dia.charAt(0).toUpperCase()}${dia.slice(1)} ${d} de ${MESES[m - 1]}`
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

/** Los `n` productos de más venta (por importe). */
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
  /** Solo la cantidad, para la columna «Quedan». */
  cantidad: string
  bajo: boolean
}

function textoQuedan(i: ItemReposicion): string {
  if (i.stockMilesimas == null) return `Pedir ${textoCantidad(i.cantidadSugeridaMilesimas, i.tipo)}`
  const t = textoCantidad(i.stockMilesimas, i.tipo)
  const singular = i.tipo === 'PESABLE' || i.stockMilesimas === 1000
  return `${singular ? 'Queda' : 'Quedan'} ${t}`
}

/** Lo que más urge reponer: lo anotado con «Se acabó»; con stock conocido, lo que menos queda; sin él, lo que más se vendió. Total y primeros `n`. */
export function paraReponer(r: Reposicion, n = 5): { total: number; filas: FilaReponer[]; principal: { nombre: string; cantidad: number } | null } {
  const todos = [
    ...r.grupos.flatMap((g) => g.items.map((i) => ({ i, proveedor: g.proveedorNombre }))),
    ...r.sinProveedor.map((i) => ({ i, proveedor: 'Sin proveedor' })),
  ]
  const orden = (x: { i: ItemReposicion }): number => (x.i.stockMilesimas == null ? Number.MAX_SAFE_INTEGER : x.i.stockMilesimas)
  // Primero lo anotado con «Se acabó» (RF-18) y después lo que ya está en el aviso de stock bajo.
  const anotado = (x: { i: ItemReposicion }): boolean => x.i.anotado != null
  const bajo = (x: { i: ItemReposicion }): boolean => x.i.stockMilesimas != null && x.i.stockAvisoMilesimas != null && x.i.stockMilesimas <= x.i.stockAvisoMilesimas
  todos.sort((a, b) => Number(anotado(b)) - Number(anotado(a)) || Number(bajo(b)) - Number(bajo(a)) || orden(a) - orden(b) || b.i.vendidoMilesimas - a.i.vendidoMilesimas)
  const mayor = [...r.grupos].sort((a, b) => b.items.length - a.items.length)[0]
  return {
    total: todos.length,
    // De qué proveedor es la mayor parte (para «6 son de Distribuidora Sur»).
    principal: mayor && mayor.items.length > 0 ? { nombre: mayor.proveedorNombre, cantidad: mayor.items.length } : null,
    filas: todos.slice(0, n).map(({ i, proveedor }) => ({
      productoId: i.productoId,
      nombre: i.nombre,
      proveedor,
      texto: textoQuedan(i),
      cantidad: i.stockMilesimas == null ? '—' : `${textoCantidad(i.stockMilesimas, i.tipo)}${i.tipo === 'PESABLE' ? '' : ' u.'}`,
      bajo: i.stockMilesimas != null && i.stockAvisoMilesimas != null && i.stockMilesimas <= i.stockAvisoMilesimas,
    })),
  }
}

export interface FilaPago {
  id: number
  proveedor: string
  /** «Vencido 15/12», «Hoy», «Mañana» o «02/01». */
  cuando: string
  estado: 'vencido' | 'urgente' | 'normal'
  montoCentavos: number
}

/** Pagos pendientes vencidos y de hoy a siete días, el más atrasado primero. */
export function pagosDeLaSemana(pagos: readonly PagoPendiente[], n = 6): FilaPago[] {
  return pagos
    .filter((p) => p.estado === 'PENDIENTE' && p.diasParaVencer !== null && p.diasParaVencer <= 7)
    .sort((a, b) => a.vence.localeCompare(b.vence))
    .slice(0, n)
    .map((p) => {
      const [, m, d] = p.vence.split('-')
      const dias = p.diasParaVencer ?? 0
      return {
        id: p.id,
        proveedor: p.proveedorNombre,
        cuando: dias < 0 ? `Vencido ${d}/${m}` : dias === 0 ? 'Hoy' : dias === 1 ? 'Mañana' : `${d}/${m}`,
        estado: dias < 0 ? 'vencido' : dias <= 1 ? 'urgente' : 'normal',
        montoCentavos: p.montoCentavos,
      }
    })
}

export interface BarraSemana {
  fecha: string
  rotulo: string
  monto: string
  /** Paso 0..20 de la altura. */
  paso: number
  hoy: boolean
}

const DIAS_CORTOS = ['Dom', 'Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb']

const diaDeSemana = (fecha: string): number => new Date(`${fecha}T12:00:00Z`).getUTCDay()

/**
 * El local no abre los domingos: ninguno de los que trae el informe tuvo ventas y ya pasó alguno desde la primera venta
 * (con un solo día de datos no se sabe).
 */
export function cierraLosDomingos(dias: readonly { fecha: string; tickets: number }[], desde: string, hoy: string): boolean {
  if (dias.some((d) => diaDeSemana(d.fecha) === 0 && d.tickets > 0)) return false
  const primera = dias.filter((d) => d.fecha >= desde && d.tickets > 0).map((d) => d.fecha).sort()[0]
  if (primera === undefined) return false
  for (let fecha = restarDias(hoy, 1); fecha > primera; fecha = restarDias(fecha, 1)) if (diaDeSemana(fecha) === 0) return true
  return false
}

/** Siete lugares: los últimos cuatro días con ventas, hoy y los dos días abiertos que siguen (todavía «—»). */
export function comoVieneLaSemana(dias: readonly { fecha: string; tickets: number; ventasCentavos: number }[], hoy: string, sinDomingos = false): BarraSemana[] {
  const abiertos = dias.filter((d) => d.tickets > 0 && d.fecha < hoy).sort((a, b) => a.fecha.localeCompare(b.fecha))
  const deHoy = dias.find((d) => d.fecha === hoy) ?? { fecha: hoy, tickets: 0, ventasCentavos: 0 }
  const lista = [...abiertos.slice(-4), deHoy]
  for (let i = 1; lista.length < Math.min(abiertos.length, 4) + 3; i++) {
    const fecha = restarDias(hoy, -i)
    if (sinDomingos && diaDeSemana(fecha) === 0) continue
    lista.push({ fecha, tickets: 0, ventasCentavos: 0 })
  }
  const mayor = lista.reduce((m, d) => Math.max(m, d.ventasCentavos), 0)
  return lista.map((d) => ({
    fecha: d.fecha,
    rotulo: d.fecha === hoy ? 'Hoy' : DIAS_CORTOS[diaDeSemana(d.fecha)],
    monto: d.ventasCentavos > 0 ? montoAbreviado(d.ventasCentavos) : '—',
    paso: pasoBarra(d.ventasCentavos, mayor),
    hoy: d.fecha === hoy,
  }))
}

/** Lo cobrado sin efectivo: importe, cantidad de cobros (null si el backend no la manda) y parte de lo vendido en %. */
export function cobradoSinEfectivo(informe: InformeVentas): { centavos: number; cobros: number | null; porcentaje: number | null } {
  const medios = informe.medios.filter((m) => DIGITALES.has(m.medio))
  const centavos = cobradoDigitalCentavos(informe)
  const cobros = medios.every((m) => m.cobros !== undefined) ? medios.reduce((s, m) => s + (m.cobros ?? 0), 0) : null
  const vendido = informe.ventasCentavos
  return { centavos, cobros, porcentaje: vendido > 0 ? Math.floor((centavos * 200 + vendido) / (2 * vendido)) : null }
}

export interface AccionAviso {
  /** Rótulo del botón de la fila. */
  rotulo: string
  href: string
}

const SIN_AFUERA = 'FACTURADO_AFUERA_SIN_CARGAR'
const COMISION_DISTINTA = 'COMISION_DISTINTA'
const LOTES_SIN_CONTROLAR = 'LOTES_SIN_CONTROLAR'
/** Bloqueos de PIN por intentos fallidos en las últimas 24 horas (RN-21; auditoría 2026-12-26, B-022). */
const PIN_BLOQUEADO = 'PIN_BLOQUEADO'

/** El CUIT del aviso que se apaga con «No facturé nada afuera»; null en los demás. */
export function cuitSinAfuera(a: Aviso): string | null {
  return a.codigo === SIN_AFUERA && typeof a.datos.cuit === 'string' ? a.datos.cuit : null
}

/** Adónde lleva cada aviso de «Hoy»; los que no tienen pantalla propia (disco lleno) van sin botón. */
export function accionDeAviso(codigo: string, datos: Record<string, unknown> = {}): AccionAviso | null {
  if (codigo.startsWith('PAGO_PROVEEDOR')) return { rotulo: 'Ir a Pagos', href: hrefGestion('compras', 'reposicion', 'agenda') }
  if (codigo === 'PENDIENTE_CAE' || codigo === 'FACTURA_RECHAZADA') return { rotulo: 'Ir a Facturas', href: hrefGestion('facturacion-pendiente') }
  if (codigo.startsWith('BACKUP_')) return { rotulo: 'Ir a Copias', href: hrefSeccionConfiguracion('backup') }
  if (codigo === 'CERTIFICADO_VENCIDO' || codigo === 'CERTIFICADO_POR_VENCER' || codigo === 'TOPE_ANUAL_ALTO' || codigo === 'TOPE_SIN_CARGAR' || codigo === SIN_AFUERA) {
    return { rotulo: 'Ir a Facturación', href: hrefSeccionConfiguracion('facturacion') }
  }
  if (codigo === 'TURNO_SIN_CERRAR') return { rotulo: 'Ir a la caja', href: '#/' }
  if (codigo === 'DEUDA_VENCIDA') return { rotulo: 'Ir a Deudores', href: hrefGestion('clientes', 'deudores') }
  if (codigo === LOTES_SIN_CONTROLAR) return { rotulo: 'Ir a Lotes', href: hrefGestion('lotes-tarjeta') }
  if (codigo === PIN_BLOQUEADO) return { rotulo: 'Ir a Auditoría', href: hrefGestion('informes', 'control', 'auditoria') }
  if (codigo === COMISION_DISTINTA) {
    if (Number.isInteger(datos.cuenta_id)) return { rotulo: 'Ir a Comisiones', href: hrefComisionesCuenta(datos.cuenta_id as number) }
    return { rotulo: 'Ir a Cuentas de cobro', href: hrefSeccionConfiguracion('cuentas-de-cobro') }
  }
  if (codigo === 'PRIMER_USO_PENDIENTE') {
    if (datos.paso === 'local') return { rotulo: 'Ir a Comercio', href: hrefSeccionConfiguracion('comercio') }
    if (datos.paso === 'cobros') return { rotulo: 'Ir a Cuentas de cobro', href: hrefSeccionConfiguracion('cuentas-de-cobro') }
    if (datos.paso === 'usuarios') return { rotulo: 'Ir a Usuarios', href: hrefSeccionConfiguracion('usuarios') }
    if (datos.paso === 'productos') return { rotulo: 'Ir a Productos', href: hrefGestion('productos') }
  }
  return null
}

/** En «Hoy» esto es para tener en cuenta; lo demás se resuelve. */
const PARA_TENER_EN_CUENTA = new Set(['TOPE_ANUAL_ALTO', 'DEUDA_VENCIDA', 'BACKUP_NO_SUBIDO', 'PRIMER_USO_PENDIENTE', 'TOPE_SIN_CARGAR', SIN_AFUERA, COMISION_DISTINTA, LOTES_SIN_CONTROLAR, PIN_BLOQUEADO])

/** El detalle de «Hoy», cuando es distinto del de la lista de avisos. */
const DETALLE_HOY: Record<string, string> = {
  TOPE_ANUAL_ALTO: 'Conviene cobrar con otra cuenta.',
  TOPE_SIN_CARGAR: 'Sin el tope no te puedo avisar cuando te acercás.',
  [SIN_AFUERA]: 'Cuenta para el tope anual.',
  [LOTES_SIN_CONTROLAR]: 'Compará cada uno con la liquidación.',
  [PIN_BLOQUEADO]: 'Alguien escribió mal un PIN cinco veces seguidas. Mirá cuándo fue.',
  DEUDA_VENCIDA: 'Avisales por WhatsApp.',
  BACKUP_NO_SUBIDO: 'Revisá la conexión.',
  IMPRESORA_SIN_RESPUESTA: 'Revisá el cable y que esté prendida.',
}

/** «Venta 1.281 · $15.300.» de cada factura rechazada que manda el aviso. */
function detalleRechazadas(datos: Record<string, unknown>): string {
  const facturas = Array.isArray(datos.facturas) ? datos.facturas : []
  return facturas
    .map((f: { numero_ticket?: unknown; monto_centavos?: unknown }) => {
      if (!Number.isInteger(f?.monto_centavos)) return ''
      const venta = Number.isInteger(f.numero_ticket) ? `Venta ${numeroDeVenta(f.numero_ticket as number)} · ` : ''
      return `${venta}${formatearPantalla(f.monto_centavos as number)}.`
    })
    .filter(Boolean)
    .join(' ')
}

export interface RenglonCartel {
  clave: string
  titulo: string
  detalle: string
  boton: string
  /** Lo que marca el botón. */
  ofertaIds: number[]
}

/** RN-31: un renglón por oferta por categoría con productos que salieron solos. */
export function avisosDeSalidas(salidas: readonly SalidaOferta[]): { clave: string; titulo: string; detalle: string; boton: string; ofertaId: number }[] {
  return salidas.map((s) => ({ clave: `salidas-${s.ofertaId}`, ...avisoSalida(s), ofertaId: s.ofertaId }))
}

/**
 * «Sacá el cartel de…» (RF-16, propuesta 0134; RN-25, propuesta 0192): primero las apagadas y las que se quedaron sin
 * productos, una por una; después las terminadas, un renglón por oferta o, con más de tres, uno solo con los nombres.
 */
export function avisosDeCartel(avisos: readonly AvisoCartel[], hoy: string): RenglonCartel[] {
  const sinProductos = (a: AvisoCartel): boolean => !a.apagada && a.tipo === 'SIN_PRODUCTOS'
  const apagadas = avisos.flatMap((a) => {
    if (a.apagada) return [renglonCartel(a, detalleApagada(a.apagada))]
    return sinProductos(a) ? [renglonCartel(a, 'Se quedó sin productos: la caja cobra el precio normal.')] : []
  })
  const terminadas = avisos.filter((a) => !a.apagada && !sinProductos(a))
  if (terminadas.length > 3) {
    const nombres = terminadas.map((a) => a.titulo)
    const ultimo = nombres.pop()
    return [...apagadas, { clave: 'carteles', titulo: `Sacá los carteles de ${terminadas.length} ofertas.`, detalle: `${nombres.join(', ')} y ${ultimo}.`, boton: 'Ya los saqué', ofertaIds: terminadas.map((a) => a.oferta_id) }]
  }
  return [
    ...apagadas,
    ...terminadas.map((a) => {
      const cuando = a.termino_dia === hoy ? 'hoy' : a.termino_dia === restarDias(hoy, 1) ? 'ayer' : `el ${diaMesDeFecha(a.termino_dia)}`
      return renglonCartel(a, `Terminó ${cuando}. La caja ya cobra el precio normal.`)
    }),
  ]
}

function renglonCartel(a: AvisoCartel, detalle: string): RenglonCartel {
  return { clave: `cartel-${a.oferta_id}`, titulo: `Sacá el cartel de ${a.titulo}.`, detalle, boton: 'Ya lo saqué', ofertaIds: [a.oferta_id] }
}

export function partirAvisoHoy(a: Aviso): AvisoPartido {
  const p = partirAviso(a)
  const enCuenta = PARA_TENER_EN_CUENTA.has(a.codigo)
  // «… Cuenta Almacén MP.» va en el renglón de abajo.
  const cuenta = ` Cuenta ${String(a.datos.cuenta)}.`
  if (a.codigo === COMISION_DISTINTA && p.titulo.endsWith(cuenta)) {
    return { ...p, titulo: p.titulo.slice(0, -cuenta.length), detalle: cuenta.trim(), grupo: 'tener-en-cuenta' }
  }
  return {
    ...p,
    detalle: a.codigo === 'FACTURA_RECHAZADA' ? detalleRechazadas(a.datos) : (DETALLE_HOY[a.codigo] ?? p.detalle),
    grupo: enCuenta ? 'tener-en-cuenta' : p.grupo,
  }
}

/**
 * Lo que falta cargar de la puesta en marcha (propuesta 0160, punto 1): en «Hoy» va junto en un renglón. La comisión
 * cuenta solo si no hay ninguna cargada. La contraseña de las copias no entra: sin ella no se arma ninguna copia y
 * tiene que seguir a la vista, en rojo, en «Hay que resolver».
 */
export function esPuestaEnMarcha(a: Aviso): boolean {
  if (a.codigo === 'PRIMER_USO_PENDIENTE' || a.codigo === 'TOPE_SIN_CARGAR' || a.codigo === SIN_AFUERA) return true
  return a.codigo === COMISION_DISTINTA && a.datos.cargada_pb === null
}

export function textoPuestaEnMarcha(n: number): string {
  return `${n === 1 ? 'Falta 1 cosa' : `Faltan ${n} cosas`} de la puesta en marcha`
}

/** En ámbar, como en «Cómo está el sistema»: ninguno frena la venta (propuesta 0160, punto 2). */
const EN_AMBAR = new Set(['PENDIENTE_CAE', 'TURNO_SIN_CERRAR', 'HORA_POSTERIOR_EN_TURNO'])

export function tonoRenglonHoy(codigo: string): 'atencion' | undefined {
  return EN_AMBAR.has(codigo) ? 'atencion' : undefined
}

/** «Te deben $141.550» (propuesta 0161, punto 33), en centavos; null si nadie debe. Cuántos son está en Clientes. */
export function textoTeDeben(clientes: readonly Cliente[]): string | null {
  const r = resumenDeuda(clientes)
  return r.conDeuda === 0 ? null : `Te deben ${formatearPantalla(r.deudaCentavos)}`
}
