// Lógica pura de la pantalla de facturación pendiente (T-PC3-08). El backend decide y valida; acá solo se arman
// textos, se filtran acciones y se validan los campos antes de pedir el PIN. `ahora` siempre se inyecta.
import { validarDocumento, type ResultadoDocumento } from './cobro'
import { formatearPantalla } from './dinero'
import type {
  AccionPendiente,
  ComprobantePendiente,
  EventoPendiente,
  LadoComprobante,
  MotivoComprobante,
  MotivoEvento,
  Pendientes,
  ReceptorCompleto,
  ResultadoDestrabeTipo,
  ResultadoReintento,
} from './pendientesApi'

export const MOTIVO_MAX = 200
export const TIPO_NOTA_CREDITO_C = 13
export const AVISO_MOTIVO = 'No pongas el DNI ni el CUIT en el motivo.'
export const DESCRIPCION_PENDIENTES =
  'Facturas de pagos digitales que ARCA todavía no aprobó. La venta ya está cobrada: falta el comprobante. Si está vacía, está todo bien.'
/** Bajada de «Facturas pendientes» (lienzo 00f4, CobroPendientes). */
export const SUBTITULO_PENDIENTES = 'Facturas que ARCA todavía no aprobó. Cada una dice qué pasó y qué hacer.'
export const AVISO_PUNTO_VENTA = 'Antes de cambiar el punto de venta, resolvé la facturación pendiente.'

const MOTIVOS: Record<MotivoComprobante, string> = {
  MAS_DE_24H: 'Sin CAE hace más de 24 horas',
  RECHAZADO: 'Rechazado por ARCA',
  SERIE_TRABADA: 'Serie trabada',
  DETENIDA: 'Detenida al restaurar un backup',
  VENCIDO: 'Vencido: pasaron más de 5 días',
  EN_TRAMITE: 'En trámite',
}

const EVENTOS: Record<MotivoEvento, string> = {
  SIN_PUNTO_VENTA: 'Falta el punto de venta del CUIT',
  ELEGIR_TRANSFERENCIA: 'Falta elegir la transferencia',
  ERROR: 'Falló y no se reintenta solo',
  EN_ESPERA: 'En espera',
}

const RESULTADOS: Record<ResultadoDestrabeTipo, string> = {
  FACTURADO: 'ARCA ya lo tenía: quedó facturado.',
  REENCOLADO: 'Se vuelve a enviar a ARCA.',
  LIBERADO: 'Se liberó el número. Ahora lo podés reenviar o descartar.',
}

export function textoMotivo(m: MotivoComprobante): string {
  return MOTIVOS[m] ?? 'Pendiente'
}

export function textoEvento(m: MotivoEvento): string {
  return EVENTOS[m] ?? 'Pendiente'
}

export function textoResultadoDestrabe(r: ResultadoDestrabeTipo): string {
  return RESULTADOS[r] ?? 'Listo.'
}

export function nombreTipoCbte(tipo: number): string {
  if (tipo === 11) return 'Factura C'
  if (tipo === TIPO_NOTA_CREDITO_C) return 'Nota de crédito C'
  return 'Comprobante'
}

const ACCIONES: readonly AccionPendiente[] = ['reenviar', 'descartar', 'destrabar']

/** Acciones que se muestran: las del backend, sin descartar una nota de crédito (decisión 5). */
export function accionesVisibles(c: ComprobantePendiente): AccionPendiente[] {
  return c.acciones.filter((a) => ACCIONES.includes(a) && !(a === 'descartar' && c.tipoCbte === TIPO_NOTA_CREDITO_C))
}

/** En la nota de crédito el receptor no se corrige: es el de la factura (ADR 0044). */
export function puedeEditarReceptor(c: ComprobantePendiente): boolean {
  return c.tipoCbte !== TIPO_NOTA_CREDITO_C
}

export function antiguedad(creadoISO: string, ahora: Date): string {
  const t = new Date(creadoISO).getTime()
  if (Number.isNaN(t)) return ''
  const min = Math.floor((ahora.getTime() - t) / 60_000)
  if (min < 1) return 'hace un momento'
  if (min < 60) return `hace ${min} min`
  const h = Math.floor(min / 60)
  if (h < 24) return `hace ${h} h`
  const d = Math.floor(h / 24)
  return d === 1 ? 'hace 1 día' : `hace ${d} días`
}

export type ResultadoMotivo = { valido: true; motivo: string } | { valido: false; mensaje: string }

export function validarMotivo(texto: string): ResultadoMotivo {
  const m = texto.trim()
  if (m === '') return { valido: false, mensaje: 'Escribí el motivo.' }
  if ([...m].length > MOTIVO_MAX) return { valido: false, mensaje: `El motivo tiene hasta ${MOTIVO_MAX} letras.` }
  return { valido: true, motivo: m }
}

export type ResultadoReceptor = { valido: true; receptor: ReceptorCompleto } | Extract<ResultadoDocumento, { valido: false }>

export function validarReceptorReenvio(tipo: 80 | 86 | 96, nro: string, condicionIva: number): ResultadoReceptor {
  const r = validarDocumento(tipo, nro)
  if (!r.valido) return r
  return { valido: true, receptor: { docTipo: r.docTipo, docNro: r.docNro, condicionIva } }
}

/** Cantidad para el indicador: lo que marca alerta, o el número del backend si es mayor. */
export function cuentaAlertas(p: Pendientes | null): number {
  if (p === null) return 0
  const propias = [...p.comprobantes, ...p.eventos, ...p.omitidos].filter((x) => x.alerta).length
  return Math.max(propias, p.alertas)
}

export interface FilaConflicto {
  etiqueta: string
  arca: string
  propio: string
  difiere: boolean
}

function fechaAR(iso: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso)
  return m ? `${m[3]}/${m[2]}/${m[1]}` : iso
}

function nombreDoc(tipo: number): string {
  return tipo === 80 ? 'CUIT' : tipo === 86 ? 'CUIL' : tipo === 96 ? 'DNI' : 'Doc.'
}

/** Comparación ARCA / propio, una fila por dato, con marca de lo que difiere (ya enmascarados los documentos). */
export function filasConflicto(arca: LadoComprobante, propio: LadoComprobante): FilaConflicto[] {
  const fila = (etiqueta: string, a: string, p: string): FilaConflicto => ({ etiqueta, arca: a, propio: p, difiere: a !== p })
  return [
    fila('Número', String(arca.numero), String(propio.numero)),
    fila('Fecha', fechaAR(arca.fechaCbte), fechaAR(propio.fechaCbte)),
    fila('Monto', formatearPantalla(arca.montoCentavos), formatearPantalla(propio.montoCentavos)),
    fila('Documento', `${nombreDoc(arca.docTipo)} ${arca.docNroEnmascarado}`, `${nombreDoc(propio.docTipo)} ${propio.docNroEnmascarado}`),
  ]
}

/** Condiciones frente al IVA del receptor que ofrece el reenvío (ARCA); el backend valida igual. */
export const CONDICIONES_IVA: ReadonlyArray<{ id: number; descripcion: string }> = [
  { id: 5, descripcion: 'Consumidor Final' },
  { id: 1, descripcion: 'IVA Responsable Inscripto' },
  { id: 4, descripcion: 'IVA Sujeto Exento' },
  { id: 6, descripcion: 'Responsable Monotributo' },
  { id: 13, descripcion: 'Monotributista Social' },
  { id: 15, descripcion: 'IVA No Alcanzado' },
  { id: 16, descripcion: 'Monotributo Trabajador Independiente Promovido' },
]

/** Opciones de condición con la actual incluida aunque no esté en la lista. */
export function opcionesCondicion(actual: number): ReadonlyArray<{ id: number; descripcion: string }> {
  return CONDICIONES_IVA.some((c) => c.id === actual) ? CONDICIONES_IVA : [...CONDICIONES_IVA, { id: actual, descripcion: `Condición ${actual}` }]
}

/** «0003-00000123», o «sin número» si todavía no tomó uno. */
export function numeroComprobante(puntoVenta: number, numero: number | null): string {
  if (numero === null) return 'sin número'
  return `${String(puntoVenta).padStart(4, '0')}-${String(numero).padStart(8, '0')}`
}

// ── T-DIS-06 carril D: tarjetas como el lienzo FacturacionPendiente y el boceto PendienteEventos ──

export type EstadoTarjetaPendiente = 'aviso' | 'error' | 'info'

export interface PresentacionPendiente {
  estado: EstadoTarjetaPendiente
  /** Símbolo del círculo de 40 px: «!», «✕», «…» (nunca solo el color). */
  simbolo: string
  titulo: string
  /** Frase en lenguaje llano, del color del estado (lienzo 9.5). */
  frase: string
}

const SIMBOLO: Record<EstadoTarjetaPendiente, string> = { aviso: '!', error: '✕', info: '…' }

function presentacion(estado: EstadoTarjetaPendiente, titulo: string, frase: string): PresentacionPendiente {
  return { estado, simbolo: SIMBOLO[estado], titulo, frase }
}

/** «Factura C · $8.300 · venta 79» (cabecera del reenvío). */
export function resumenComprobante(c: Pick<ComprobantePendiente, 'tipoCbte' | 'montoCentavos' | 'ventaId'>): string {
  const partes = [nombreTipoCbte(c.tipoCbte), formatearPantalla(c.montoCentavos)]
  if (c.ventaId !== null) partes.push(`venta ${c.ventaId}`)
  return partes.join(' · ')
}

/** «Factura C · $6.100 · venta 84 · hace 3 h». */
export function tituloComprobante(c: Pick<ComprobantePendiente, 'tipoCbte' | 'montoCentavos' | 'ventaId' | 'creado'>, ahora: Date): string {
  const hace = antiguedad(c.creado, ahora)
  return hace === '' ? resumenComprobante(c) : `${resumenComprobante(c)} · ${hace}`
}

/** Círculo, título y frase de un comprobante pendiente según su motivo (7.4, ADR 0045). */
export function presentarComprobante(c: ComprobantePendiente, ahora: Date): PresentacionPendiente {
  const titulo = tituloComprobante(c, ahora)
  const solo = c.reintentable === true
  switch (c.motivo) {
    case 'RECHAZADO': {
      const m = c.rechazo[0]?.mensaje?.trim()
      const corregir = puedeEditarReceptor(c) ? ' Corregilo y volvé a mandarla.' : ''
      const hasta = c.limiteFecha ? ` Tenés hasta el ${c.limiteFecha.split('-').reverse().slice(0, 2).join('/')}.` : ''
      return presentacion('error', titulo, `${m ? `ARCA la rechazó: ${m.replace(/\.$/, '')}.` : 'ARCA la rechazó.'}${corregir}${hasta}`)
    }
    case 'SERIE_TRABADA':
      return presentacion('error', titulo, 'Quedó trabada y no se vuelve a intentar sola. Tocá «Destrabar» para que se mande de nuevo.')
    case 'DETENIDA': // ADR 0083: se restauró un backup y pudo haber salido después
      return presentacion('aviso', titulo, 'Quedó detenida al restaurar un backup: puede que ya haya salido. Buscala en ARCA y, si no está, tocá «Destrabar».')
    case 'VENCIDO':
      return presentacion('error', titulo, 'Vencido: pasaron más de 5 días.')
    case 'MAS_DE_24H':
      return presentacion('aviso', titulo, solo ? 'ARCA tarda más de un día en aprobarla. Se vuelve a intentar sola; no tenés que hacer nada.' : 'Sin CAE hace más de 24 horas.')
    default:
      if (solo && c.intentos > 0) return presentacion('aviso', titulo, 'Reintentando: ARCA no respondió. Se vuelve a probar sola.')
      return presentacion('info', titulo, 'Mandada. Esperando que ARCA la apruebe.')
  }
}

const ESTADO_EVENTO: Record<MotivoEvento, EstadoTarjetaPendiente> = { ERROR: 'error', SIN_PUNTO_VENTA: 'aviso', ELEGIR_TRANSFERENCIA: 'aviso', EN_ESPERA: 'info' }

export function presentarEvento(e: Pick<EventoPendiente, 'motivo'>): Omit<PresentacionPendiente, 'frase'> {
  const estado = ESTADO_EVENTO[e.motivo] ?? 'info'
  return { estado, simbolo: SIMBOLO[estado], titulo: textoEvento(e.motivo) }
}

function nombreDocReceptor(tipo: number): string {
  return tipo === 80 ? 'CUIT' : tipo === 86 ? 'CUIL' : 'DNI'
}

/** Tercera línea (boceto PendienteEventos): número, CUIT, punto de venta, intentos y cliente enmascarado. */
export function datosComprobante(c: ComprobantePendiente): string {
  const partes: string[] = []
  if (c.numero !== null) partes.push(`N° ${numeroComprobante(c.puntoVenta, c.numero)}`)
  partes.push(`CUIT ${c.cuit}`, `Punto de venta ${c.puntoVenta}`, `Intentos: ${c.intentos}`)
  partes.push(`Cliente: ${nombreDocReceptor(c.receptor.docTipo)} ${c.receptor.docNroEnmascarado}`)
  return partes.join(' · ')
}

/** «Ver detalle» (lienzo 00f4): siempre, porque ahí van el número, el CUIT, el punto de venta, los intentos y el cliente. */
export function tieneDetalle(_c: ComprobantePendiente): boolean {
  return true
}

/** Primario de la tarjeta (el candado ya dice que pide PIN): «Corregir y reenviar» (en la nota de crédito el cliente no se corrige). */
export function textoReenviar(c: ComprobantePendiente): string {
  return puedeEditarReceptor(c) ? 'Corregir y reenviar' : 'Reenviar'
}

/** «Reintentar ahora» (API T-DIS-06 §3): solo si el backend lo marca reintentable. */
export function puedeReintentar(c: ComprobantePendiente): boolean {
  return c.reintentable === true
}

/**
 * Aviso tras «Reintentar ahora». ADELANTADO no asegura que salga ya (la serie puede estar ocupada) y EN_CURSO incluye
 * «se probó hace menos de 30 s» (API T-DIS-06 §3): ninguno promete «ahora».
 */
export function textoResultadoReintento(r: ResultadoReintento): string {
  return r === 'ADELANTADO'
    ? 'Listo: se vuelve a mandar a ARCA apenas se pueda.'
    : 'Se está probando o se probó hace un momento. Sigue probando sola.'
}
