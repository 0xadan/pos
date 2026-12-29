// Lógica pura de la pantalla de facturación pendiente (T-PC3-08). El backend decide y valida; acá solo se arman
// textos, se filtran acciones y se validan los campos antes de pedir el PIN. `ahora` siempre se inyecta.
import { validarDocumento, type ResultadoDocumento } from './cobro'
import { formatearPantalla, miles } from './dinero'
import { cuandoVisible, diaVisible, fechaDM } from './fechaAR'
import type {
  AccionPendiente,
  ComprobantePendiente,
  LadoComprobante,
  MotivoEvento,
  Pendientes,
  ReceptorCompleto,
  ResultadoDestrabeTipo,
  ResultadoReintento,
} from './pendientesApi'

export const MOTIVO_MAX = 200
export const TIPO_NOTA_CREDITO_C = 13
export const AVISO_MOTIVO = 'No pongas el DNI ni el CUIT en el motivo.'

const RESULTADOS: Record<ResultadoDestrabeTipo, string> = {
  FACTURADO: 'ARCA ya lo tenía: quedó facturado.',
  REENCOLADO: 'Se vuelve a enviar a ARCA.',
  LIBERADO: 'Se liberó el número. Ahora lo podés reenviar o descartar.',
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
/**
 * Las acciones que se ofrecen. Operando un Cajero no va «Corregir y reenviar»: una factura rechazada la corrige solo el
 * Dueño (ADR 0045, enmienda de 2026-12-26). La nota de crédito, que no se corrige, se reenvía igual.
 */
export function accionesVisibles(c: ComprobantePendiente, cajero = false): AccionPendiente[] {
  return c.acciones.filter(
    (a) =>
      ACCIONES.includes(a) &&
      !(a === 'descartar' && c.tipoCbte === TIPO_NOTA_CREDITO_C) &&
      !(a === 'reenviar' && cajero && c.tipoCbte !== TIPO_NOTA_CREDITO_C),
  )
}

/** Lo que lee el Cajero en el lugar de «Corregir y reenviar». */
export const AVISO_REENVIA_DUENO = 'Corregirla y reenviarla lo hace el Dueño.'

/** Si al Cajero se le sacó «Corregir y reenviar» de este comprobante. */
export function reenviaSoloElDueno(c: ComprobantePendiente, cajero: boolean): boolean {
  return cajero && c.tipoCbte !== TIPO_NOTA_CREDITO_C && c.acciones.includes('reenviar')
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

/** DocTipo de ARCA para «sin documento». */
export const DOC_SIN_IDENTIFICAR = 99

/**
 * Receptor para reenviar una rechazada; null = va sin corregir. La que salió sin documento se reenvía igual si no se
 * escribe uno (el tope lo controla el servidor, RN-09); la que tenía uno no puede quedar sin él.
 */
export function receptorDelReenvio(
  inicial: ReceptorCompleto | null,
  tipo: 80 | 86 | 96,
  nro: string,
  condicionIva: number,
): { valido: true; receptor: ReceptorCompleto | null } | Extract<ResultadoReceptor, { valido: false }> {
  if (inicial?.docTipo === DOC_SIN_IDENTIFICAR && nro.trim() === '' && condicionIva === inicial.condicionIva) return { valido: true, receptor: null }
  if (nro.trim() === '') return { valido: false, mensaje: 'Ingresá el número de documento.' }
  return validarReceptorReenvio(tipo, nro, condicionIva)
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
export function filasConflicto(arca: LadoComprobante, propio: LadoComprobante, puntoVenta?: number): FilaConflicto[] {
  const fila = (etiqueta: string, a: string, p: string): FilaConflicto => ({ etiqueta, arca: a, propio: p, difiere: a !== p })
  const numero = (n: number): string => (puntoVenta === undefined ? String(n) : numeroComprobante(puntoVenta, n))
  return [
    fila('Número', numero(arca.numero), numero(propio.numero)),
    fila('Importe', formatearPantalla(arca.montoCentavos), formatearPantalla(propio.montoCentavos)),
    fila('Fecha', fechaAR(arca.fechaCbte), fechaAR(propio.fechaCbte)),
    fila('Cliente', `${nombreDoc(arca.docTipo)} ${arca.docNroEnmascarado}`, `${nombreDoc(propio.docTipo)} ${propio.docNroEnmascarado}`),
  ]
}

/** Condiciones frente al IVA del receptor que ofrece el reenvío (ARCA); el backend valida igual. */
export const CONDICIONES_IVA: ReadonlyArray<{ id: number; descripcion: string }> = [
  { id: 5, descripcion: 'Consumidor final' },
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

/** «1.281»: el número de venta como lo escribe la lámina. */
export function numeroDeVenta(n: number): string {
  return miles(n)
}

/** «Factura C · $8.300 · venta 79» (cabecera del reenvío). */
export function resumenComprobante(c: Pick<ComprobantePendiente, 'tipoCbte' | 'montoCentavos' | 'ventaId'>): string {
  const partes = [nombreTipoCbte(c.tipoCbte), formatearPantalla(c.montoCentavos)]
  if (c.ventaId !== null) partes.push(`venta ${numeroDeVenta(c.ventaId)}`)
  return partes.join(' · ')
}

/** Primario de la fila: en la nota de crédito el cliente no se corrige. */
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

// ── T-CERO-08: tablas de «Facturas» (láminas I-Facturas-*) ──


/** «12/12» (hora de Argentina); el año solo si no es este. */
export function diaCorto(iso: string, ahora: Date = new Date()): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const dia = diaVisible(d, ahora)
  return dia === 'Hoy' ? fechaDM(d) : dia
}

/** «Hoy 16:40» o «21/12 11:03». */
export function cuandoFue(iso: string, ahora: Date): string {
  return cuandoVisible(new Date(iso), ahora)
}

/** «Venta 84 · hoy 16:40», «Devolución · venta 70 · 12/12 10:00», «Cobro recibido · …». */
export function porQueSeHizo(c: Pick<ComprobantePendiente, 'tipoCbte' | 'ventaId' | 'pagoId' | 'creado'>, ahora: Date): string {
  const partes: string[] = []
  if (c.tipoCbte === TIPO_NOTA_CREDITO_C) partes.push('Devolución', ...(c.ventaId !== null ? [`venta ${numeroDeVenta(c.ventaId)}`] : []))
  else if (c.ventaId !== null) partes.push(`Venta ${numeroDeVenta(c.ventaId)}`)
  else partes.push(c.pagoId !== null ? 'Cobro de cuenta' : 'Cobro recibido')
  // De otro día, solo la fecha (como la lámina).
  const cuando = cuandoFue(c.creado, ahora)
  if (cuando !== '') partes.push(cuando.startsWith('Hoy') ? cuando : diaCorto(c.creado, ahora))
  return partes.join(' · ')
}

export interface QuePasa {
  tono: 'error' | 'atencion' | 'apagado'
  icono: 'atencion' | 'reloj' | 'prohibido'
  texto: string
}

/** Estado de un comprobante sin terminar, con ícono y palabra (7.4, ADR 0045). El reloj es solo para lo que espera. */
export function quePasa(c: ComprobantePendiente): QuePasa {
  switch (c.motivo) {
    case 'RECHAZADO': {
      const m = c.rechazo[0]?.mensaje?.trim().replace(/\.$/, '')
      return { tono: 'error', icono: 'atencion', texto: m ? `Rechazada: ${m}` : 'Rechazada por ARCA' }
    }
    case 'ESPERA_ANTERIOR':
      return { tono: 'atencion', icono: 'atencion', texto: 'Trabada: espera a la anterior' }
    case 'SERIE_TRABADA':
      return { tono: 'atencion', icono: 'atencion', texto: 'Trabada: no se vuelve a intentar sola' }
    case 'DETENIDA': // ADR 0083: se restauró un backup y pudo haber salido después
      return { tono: 'atencion', icono: 'atencion', texto: 'Detenida al restaurar un backup' }
    case 'VENCIDO': {
      const hasta = c.limiteFecha ? ` ${c.limiteFecha.split('-').reverse().slice(0, 2).join('/')}` : ''
      return { tono: 'error', icono: 'atencion', texto: `Vencido${hasta}` }
    }
    case 'MAS_DE_24H':
      return { tono: 'atencion', icono: 'atencion', texto: 'Lleva más de 24 horas sin salir' }
    default:
      return c.reintentable === true && c.intentos > 0
        ? { tono: 'apagado', icono: 'reloj', texto: 'Reintentando: ARCA no respondió' }
        : { tono: 'apagado', icono: 'reloj', texto: 'En trámite: esperando a ARCA' }
  }
}

export type AccionFila = 'reenviar' | 'reintentar' | 'destrabar' | 'ver'

/** El botón del renglón: corregir, reintentar o destrabar, en ese orden; si no hay ninguno, «Ver por qué». */
export function accionDeFila(c: ComprobantePendiente, cajero = false): AccionFila {
  const visibles = accionesVisibles(c, cajero)
  if (visibles.includes('reenviar')) return 'reenviar'
  if (puedeReintentar(c)) return 'reintentar'
  return visibles.includes('destrabar') ? 'destrabar' : 'ver'
}

/** De qué es un renglón de «Ventas sin factura»: la venta, un cobro de cuenta o un cobro recibido sin venta. */
export function origenSinFactura(s: { ventaId: number | null; numeroTicket?: number; cobroRecibidoId?: number | null }): string {
  if (s.ventaId !== null) return numeroDeVenta(s.numeroTicket ?? s.ventaId)
  return s.cobroRecibidoId != null ? 'Cobro recibido' : 'Cobro de cuenta'
}

/** Por qué una venta todavía no tiene factura (sin comprobante: evento del outbox u omitida). */
export function porQueSinFactura(motivo: MotivoEvento | 'OMITIDA'): QuePasa {
  switch (motivo) {
    case 'SIN_PUNTO_VENTA':
      return { tono: 'atencion', icono: 'atencion', texto: 'El negocio no tiene punto de venta cargado' }
    case 'ELEGIR_TRANSFERENCIA':
      return { tono: 'atencion', icono: 'atencion', texto: 'Falta elegir el cobro' }
    case 'ERROR':
      return { tono: 'error', icono: 'atencion', texto: 'Falló y no se reintenta solo' }
    case 'EN_ESPERA':
      return { tono: 'apagado', icono: 'reloj', texto: 'En espera' }
    default:
      return { tono: 'atencion', icono: 'atencion', texto: 'Faltan los datos del cliente' }
  }
}

export function nombreDocReceptor(tipo: number): string {
  return tipo === 80 ? 'CUIT' : tipo === 86 ? 'CUIL' : 'DNI'
}

export function textoCondicion(id: number): string {
  return opcionesCondicion(id).find((o) => o.id === id)?.descripcion ?? `Condición ${id}`
}

/** El cliente de un comprobante: sin documento no se escribe «DNI 0». */
export function textoReceptor(r: { docTipo: number; docNroEnmascarado: string; condicionIva: number }): string {
  if (r.docTipo === 99) return 'Consumidor final, sin documento'
  return `${nombreDocReceptor(r.docTipo)} ${r.docNroEnmascarado} · ${textoCondicion(r.condicionIva)}`
}

/** «Copiar los datos» (para el contador): solo lo que ya se ve, con el código de ARCA y el documento enmascarado. */
export function datosParaCopiar(c: ComprobantePendiente, negocio: string): string {
  const lineas = [
    `${nombreTipoCbte(c.tipoCbte)} · ${formatearPantalla(c.montoCentavos)}${c.ventaId !== null ? ` · venta ${c.ventaId}` : ''}`,
    `${negocio} · CUIT ${c.cuit} · Punto de venta ${c.puntoVenta} · número ${numeroComprobante(c.puntoVenta, c.numero)}`,
    `Cliente: ${textoReceptor(c.receptor)}`,
    `Qué pasa: ${quePasa(c).texto} · Intentos: ${c.intentos}`,
    ...c.rechazo.map((r) => `ARCA (${r.codigo}): ${r.mensaje}`),
  ]
  return lineas.join('\n')
}

/** El panel cuando no hay comprobantes trabados pero hay ventas que esperan (propuesta 0151), con el botón a la pestaña. */
export function tituloVentasEsperando(n: number): { titulo: string; boton: string } | null {
  if (n <= 0) return null
  return n === 1
    ? { titulo: 'Hay 1 venta que todavía espera su factura.', boton: 'Ver la venta' }
    : { titulo: `Hay ${n} ventas que todavía esperan su factura.`, boton: `Ver las ${n}` }
}

/**
 * El aviso de facturas pendientes sin internet. Solo las que esperan a ARCA (`reintentables`) salen solas cuando
 * vuelve: el worker las reintenta sin tope. Las rechazadas, trabadas o vencidas no, y no se les promete.
 */
export function avisoSinInternet(total: number, solas: number): string | null {
  if (solas <= 0) return null
  return solas >= total
    ? 'Sin internet: las facturas salen solas cuando vuelva.'
    : 'Sin internet: las que esperan a ARCA salen solas cuando vuelva. Las rechazadas o trabadas, no.'
}
