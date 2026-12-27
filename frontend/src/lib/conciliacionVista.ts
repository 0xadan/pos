// Textos y reglas de la pantalla de conciliación (RF-89, HU-12, CP-68). Puro: sin DOM ni red. Los importes
// llegan en centavos enteros y se muestran con `formatearPantalla`; el porcentaje del tope lo calcula el backend.
import type { ConsultaCuenta, DevolucionMes, Inconsistencia, TopeCuit } from './conciliacionApi'
import { formatearPantalla } from './dinero'
import { fechaEnAR } from './periodo'
import { numeroVenta } from './ventasLista'

export type TonoInsignia = 'exito' | 'info' | 'aviso' | 'error' | 'neutra'

const MESES = ['Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio', 'Julio', 'Agosto', 'Septiembre', 'Octubre', 'Noviembre', 'Diciembre']
const PATRON_MES = /^(\d{4})-(0[1-9]|1[0-2])$/

export const MESES_OFRECIDOS = 24

/** Del 1 al 10 abre con el mes anterior (el contador cierra el mes en esos días); después, con el en curso. */
export function mesPorDefecto(ahora: Date): string {
  const [a, m, d] = fechaEnAR(ahora).split('-').map(Number)
  if (d > 10) return `${a}-${String(m).padStart(2, '0')}`
  return m === 1 ? `${a - 1}-12` : `${a}-${String(m - 1).padStart(2, '0')}`
}

export function mesValido(mes: string): boolean {
  return PATRON_MES.test(mes)
}

/** '2026-11' → «Noviembre 2026»; si no es un mes, el texto tal cual. */
export function textoMes(mes: string): string {
  const m = PATRON_MES.exec(mes)
  return m ? `${MESES[Number(m[2]) - 1]} ${m[1]}` : mes
}

/** Los últimos 24 meses (el en curso primero); un mes elegido válido que quedó afuera se suma en su lugar. */
export function opcionesMes(ahora: Date, elegido?: string): { id: string; texto: string }[] {
  const [a0, m0] = fechaEnAR(ahora).split('-').map(Number)
  const ids: string[] = []
  let a = a0
  let m = m0
  for (let i = 0; i < MESES_OFRECIDOS; i++) {
    ids.push(`${a}-${String(m).padStart(2, '0')}`)
    m--
    if (m === 0) {
      m = 12
      a--
    }
  }
  if (elegido !== undefined && mesValido(elegido) && !ids.includes(elegido)) {
    ids.push(elegido)
    ids.sort((x, y) => (x < y ? 1 : x > y ? -1 : 0))
  }
  return ids.map((id) => ({ id, texto: textoMes(id) }))
}

/** '20123456789' → «20-12345678-9»; vacío → «—»; si no son 11 dígitos, tal cual. */
export function cuitConGuiones(cuit: string): string {
  if (cuit === '') return '—'
  return /^\d{11}$/.test(cuit) ? `${cuit.slice(0, 2)}-${cuit.slice(2, 10)}-${cuit.slice(10)}` : cuit
}

/** '2026-11-03' (o un instante ISO) → «03/11». */
export function diaCorto(fecha: string): string {
  const m = /^\d{4}-(\d{2})-(\d{2})/.exec(fecha)
  return m ? `${m[2]}/${m[1]}` : '—'
}

const FORMATO_HORA = new Intl.DateTimeFormat('en-GB', {
  timeZone: 'America/Argentina/Buenos_Aires',
  day: '2-digit',
  month: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

/** Instante ISO → «09/11 10:42» en hora argentina; vacío o inválido → «—». */
export function fechaHoraBA(iso: string): string {
  if (iso === '') return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  const p = Object.fromEntries(FORMATO_HORA.formatToParts(d).map((x) => [x.type, x.value]))
  return `${p.day}/${p.month} ${p.hour}:${p.minute}`
}

const TITULOS: Record<string, string> = {
  sin_comprobante: 'Pago sin factura',
  pendiente_vencido: 'Factura en trámite hace más de 24 h',
  rechazado: 'Factura rechazada por ARCA',
  descartado: 'Factura descartada por el Dueño',
  cobro_sin_factura: 'Cobro recibido sin factura',
  monto_distinto: 'Factura por otro monto',
  devolucion_sin_nc: 'Devolución sin Nota de Crédito',
  doble_comprobante: 'Pago con dos facturas',
  cuit_distinto: 'Factura de otro CUIT',
  anulada_sin_rehacer: 'Factura anulada y sin rehacer',
}
const TITULOS_NC: Record<string, string> = {
  pendiente_vencido: 'Nota de Crédito en trámite hace más de 24 h',
  rechazado: 'Nota de Crédito rechazada por ARCA',
}

/** Una línea por tipo y, debajo, «Venta 0412» (con «· factura por $9.000» si el monto difiere). Sin venta, sin detalle. */
export function textoInconsistencia(i: Inconsistencia): { titulo: string; detalle: string } {
  const titulo = (i.notaCredito ? TITULOS_NC[i.tipo] : undefined) ?? TITULOS[i.tipo] ?? i.detalle
  let detalle = ''
  if (i.ventaNumero !== null) {
    detalle = `Venta ${numeroVenta(i.ventaNumero)}`
    if (i.tipo === 'monto_distinto' && i.montoComprobanteCentavos !== null) {
      detalle += ` · factura por ${formatearPantalla(i.montoComprobanteCentavos)}`
    }
  }
  return { titulo, detalle }
}

const NOMBRES_MEDIO: Record<string, string> = {
  TRANSFERENCIA: 'Transferencia',
  QR: 'QR',
  TARJETA_POINT: 'Tarjeta con Point',
  TARJETA_MANUAL: 'Tarjeta a mano',
  OTRO: 'Otros ingresos',
}

export function nombreMedio(medio: string): string {
  return NOMBRES_MEDIO[medio] ?? medio
}

/** «Qué falta» de una fila que no cierra, en pocas palabras. */
export function queFalta(i: Pick<Inconsistencia, 'tipo' | 'notaCredito' | 'montoComprobanteCentavos'>): string {
  switch (i.tipo) {
    case 'sin_comprobante':
    case 'cobro_sin_factura':
      return 'Cobrado y sin facturar'
    case 'pendiente_vencido':
      return i.notaCredito ? 'Nota de crédito sin respuesta' : 'Sin respuesta de ARCA'
    case 'rechazado':
      return i.notaCredito ? 'Nota de crédito rechazada' : 'Rechazada por ARCA'
    case 'descartado':
      return 'Factura descartada'
    case 'monto_distinto':
      return i.montoComprobanteCentavos === null ? 'Facturada por otro monto' : `Facturada por ${formatearPantalla(i.montoComprobanteCentavos)}`
    case 'devolucion_sin_nc':
      return 'Falta la nota de crédito'
    case 'doble_comprobante':
      return 'Tiene dos facturas'
    case 'cuit_distinto':
      return 'Facturada con otro CUIT'
    case 'anulada_sin_rehacer':
      return 'Falta hacerla de nuevo'
    default:
      return 'Para revisar'
  }
}

/** Adónde lleva un botón de fila: un hash, o la caja con Alt+T (con la venta, o sin ella). Nunca llama a la API. */
export type DestinoAccion = string | { caja: { ventaId: number; dia: string } | null }

export function destinoAccion(i: Inconsistencia): DestinoAccion {
  if (i.pantalla === 'contingencia') return i.comprobanteId !== null ? `#/facturacion-pendiente/${i.comprobanteId}` : '#/facturacion-pendiente'
  if (i.pantalla === 'cobros_recibidos') {
    return i.cobroRecibidoId !== null ? `#/cobros-recibidos/${i.cobroRecibidoId}` : '#/cobros-recibidos'
  }
  if (i.ventaId !== null) return { caja: { ventaId: i.ventaId, dia: i.fecha } }
  if (i.pantalla === 'comprobantes' && i.cobroRecibidoId !== null) return `#/cobros-recibidos/${i.cobroRecibidoId}`
  return { caja: null }
}

/** El botón único de la fila: dice a dónde lleva. */
export function textoDestino(destino: DestinoAccion): string {
  if (typeof destino !== 'string') return 'Ir a la venta'
  return destino.startsWith('#/facturacion-pendiente') ? 'Ir a Facturas' : 'Ir a Cobros'
}

/** Ancho de la barra del tope en % entero, de 0 a 100; sin porcentaje no hay barra. */
export function anchoBarra(pb: number | null): number | null {
  if (pb === null) return null
  const v = Math.trunc(pb / 100)
  return v <= 0 ? 0 : v > 100 ? 100 : v
}

/** «$6.420.000 de $10.200.000»; sin tope cargado, vacío. */
export function textoTopeMontos(t: TopeCuit): string {
  if (t.topeAnualCentavos === null) return ''
  return `${formatearPantalla(t.facturado12MesesCentavos)} de ${formatearPantalla(t.topeAnualCentavos)}`
}

/** «− $4.500» (signo menos y espacio). */
export function textoNC(centavos: number): string {
  return `− ${formatearPantalla(centavos)}`
}

export function estadoDevolucion(d: Pick<DevolucionMes, 'notaCreditoEstado' | 'pagoFacturado'>): { texto: string; tono: TonoInsignia } {
  switch (d.notaCreditoEstado) {
    case 'con_cae':
      return { texto: '✓ Con Nota de Crédito', tono: 'exito' }
    case 'trabada':
      return { texto: '! Nota de Crédito trabada', tono: 'aviso' }
    case 'en_tramite':
      return { texto: '… Nota de Crédito en trámite', tono: 'info' }
  }
  return d.pagoFacturado ? { texto: '! Sin Nota de Crédito', tono: 'aviso' } : { texto: 'Sin factura', tono: 'neutra' }
}

export function estadoConsulta(c: Pick<ConsultaCuenta, 'ultimaConsultaEn' | 'estadoConsulta'>): { texto: string; tono: TonoInsignia; fecha: string } {
  if (c.ultimaConsultaEn === '') return { texto: 'Todavía no consultó', tono: 'neutra', fecha: '—' }
  const fecha = fechaHoraBA(c.ultimaConsultaEn)
  switch (c.estadoConsulta) {
    case 'OK':
      return { texto: '✓ Al día', tono: 'exito', fecha }
    case 'SIN_CONEXION':
      return { texto: '! Sin internet', tono: 'aviso', fecha }
    case 'TOKEN_RECHAZADO':
      return { texto: '✕ Hay que reconectarla', tono: 'error', fecha }
  }
  return { texto: '—', tono: 'neutra', fecha }
}
