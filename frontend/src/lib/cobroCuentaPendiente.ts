// Cobro de cuenta corriente sin pagos dobles (T-PC6-15, RF-21, RN-22, CP-29, CP-47). Puro salvo el
// almacenamiento, que se inyecta. El pendiente guarda el pedido exacto de cada envío, SIN PIN.
import { ErrorApi } from './api'
import type { PedidoCobroCC } from './clientesApi'
import type { ReceptorCobro } from './cobro'
import { esErrorDePin } from './ventanaPin'

export const PREFIJO_PENDIENTE = 'pos.cobro_cc_pendiente.'
export const MENSAJE_NO_GUARDADO = 'No se pudo guardar el cobro. Probá de nuevo.'

export interface AlmacenPendiente {
  getItem(k: string): string | null
  setItem(k: string, v: string): void
  removeItem(k: string): void
  readonly length?: number
  key?(i: number): string | null
}

/** El pedido sin clave ni PIN (el tipo no tiene `pin`). */
export interface PedidoGuardado {
  montoCentavos: number
  efectivoRecibidoCentavos: number | null
  nota: string | null
  medio: 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA'
  cuentaCobroId: number | null
  marcaTarjeta: string | null
  cuotas: number | null
  lote: string | null
  cupon: string | null
  receptor: ReceptorCobro | null
  /** «Hacer factura por este pago», su CUIT, «Imprimir el comprobante» y pagar de más (van iguales al reintentar). */
  facturar?: boolean
  cuitFactura?: string | null
  imprimir?: boolean
  aFavor?: boolean
}

export interface PendienteCobroCC {
  clave: string
  pedido: PedidoGuardado
  nombre: string
  nombreMedio: string
  /** ISO 8601 UTC del primer guardado de esta clave (RN-22: para ver pendientes que nadie reabrió). */
  creadoEn: string
}

/** No se pudo guardar el pendiente: no se envía nada. */
export class ErrorNoGuardado extends Error {
  constructor(mensaje = MENSAJE_NO_GUARDADO) {
    super(mensaje)
    this.name = 'ErrorNoGuardado'
  }
}

export function claveNueva(): string {
  return crypto.randomUUID()
}

const RE_CLAVE = /^[\x21-\x7e]{1,100}$/

function almacenPorDefecto(): AlmacenPendiente | null {
  try {
    return globalThis.localStorage ?? null
  } catch {
    return null
  }
}

function llave(clienteId: number): string {
  return PREFIJO_PENDIENTE + String(clienteId)
}

const MEDIOS = ['EFECTIVO', 'TRANSFERENCIA', 'QR', 'TARJETA']
const esEntero = (v: unknown): v is number => typeof v === 'number' && Number.isSafeInteger(v)
const esTextoONulo = (v: unknown): v is string | null => v === null || typeof v === 'string'
const esEnteroONulo = (v: unknown): v is number | null => v === null || esEntero(v)

function receptorValido(v: unknown): v is ReceptorCobro | null {
  if (v === null) return true
  if (typeof v !== 'object') return false
  const r = v as Record<string, unknown>
  return (r.docTipo === 80 || r.docTipo === 86 || r.docTipo === 96) && typeof r.docNro === 'string' && esEntero(r.condicionIva)
}

function validar(v: unknown): PendienteCobroCC | null {
  if (typeof v !== 'object' || v === null) return null
  const o = v as Record<string, unknown>
  if ('pin' in o) return null
  const p = o.pedido as Record<string, unknown> | null
  if (typeof o.clave !== 'string' || !RE_CLAVE.test(o.clave)) return null
  if (typeof o.nombre !== 'string' || typeof o.nombreMedio !== 'string') return null
  if (typeof o.creadoEn !== 'string' || Number.isNaN(Date.parse(o.creadoEn))) return null
  if (typeof p !== 'object' || p === null || 'pin' in p) return null
  if (!esEntero(p.montoCentavos) || p.montoCentavos < 1) return null
  if (!esEnteroONulo(p.efectivoRecibidoCentavos) || !esEnteroONulo(p.cuentaCobroId) || !esEnteroONulo(p.cuotas)) return null
  if (!esTextoONulo(p.nota) || !esTextoONulo(p.marcaTarjeta) || !esTextoONulo(p.lote) || !esTextoONulo(p.cupon)) return null
  if (typeof p.medio !== 'string' || !MEDIOS.includes(p.medio)) return null
  if (!receptorValido(p.receptor)) return null
  const r = p.receptor as ReceptorCobro | null
  return {
    clave: o.clave,
    nombre: o.nombre,
    nombreMedio: o.nombreMedio,
    creadoEn: o.creadoEn,
    pedido: {
      montoCentavos: p.montoCentavos,
      efectivoRecibidoCentavos: p.efectivoRecibidoCentavos as number | null,
      nota: p.nota as string | null,
      medio: p.medio as PedidoGuardado['medio'],
      cuentaCobroId: p.cuentaCobroId as number | null,
      marcaTarjeta: p.marcaTarjeta as string | null,
      cuotas: p.cuotas as number | null,
      lote: p.lote as string | null,
      cupon: p.cupon as string | null,
      receptor: r === null ? null : { docTipo: r.docTipo, docNro: r.docNro, condicionIva: r.condicionIva },
      ...extras(p),
    },
  }
}

/** Los campos opcionales del pedido, solo si están puestos. */
function extras(p: Partial<Record<keyof PedidoGuardado, unknown>>): Pick<PedidoGuardado, 'facturar' | 'cuitFactura' | 'imprimir' | 'aFavor'> {
  return {
    ...(p.facturar === true ? { facturar: true } : {}),
    ...(typeof p.cuitFactura === 'string' && p.cuitFactura !== '' ? { cuitFactura: p.cuitFactura } : {}),
    ...(p.imprimir === true ? { imprimir: true } : {}),
    ...(p.aFavor === true ? { aFavor: true } : {}),
  }
}

/** Guarda (sobrescribe) el pendiente del cliente. Copia solo los campos conocidos: un `pin` colado no se guarda. Si falla, tira ErrorNoGuardado. */
export function guardarPendiente(clienteId: number, p: PendienteCobroCC, almacen: AlmacenPendiente | null = almacenPorDefecto()): void {
  const q = p.pedido
  const limpio: PendienteCobroCC = {
    clave: p.clave,
    nombre: p.nombre,
    nombreMedio: p.nombreMedio,
    creadoEn: p.creadoEn,
    pedido: {
      montoCentavos: q.montoCentavos,
      efectivoRecibidoCentavos: q.efectivoRecibidoCentavos,
      nota: q.nota,
      medio: q.medio,
      cuentaCobroId: q.cuentaCobroId,
      marcaTarjeta: q.marcaTarjeta,
      cuotas: q.cuotas,
      lote: q.lote,
      cupon: q.cupon,
      receptor: q.receptor === null ? null : { docTipo: q.receptor.docTipo, docNro: q.receptor.docNro, condicionIva: q.receptor.condicionIva },
      ...extras(q),
    },
  }
  if (almacen === null || validar(limpio) === null) throw new ErrorNoGuardado()
  try {
    almacen.setItem(llave(clienteId), JSON.stringify(limpio))
  } catch {
    throw new ErrorNoGuardado()
  }
}

/** Lee el pendiente del cliente; ilegible o inválido = se ignora y se borra. */
export function leerPendiente(clienteId: number, almacen: AlmacenPendiente | null = almacenPorDefecto()): PendienteCobroCC | null {
  if (almacen === null) return null
  let crudo: string | null
  try {
    crudo = almacen.getItem(llave(clienteId))
  } catch {
    return null
  }
  if (crudo === null) return null
  let v: PendienteCobroCC | null
  try {
    v = validar(JSON.parse(crudo))
  } catch {
    v = null
  }
  if (v === null) borrarPendiente(clienteId, almacen)
  return v
}

export function borrarPendiente(clienteId: number, almacen: AlmacenPendiente | null = almacenPorDefecto()): void {
  try {
    almacen?.removeItem(llave(clienteId))
  } catch {
    /* sin almacenamiento: no hay nada que borrar */
  }
}

/** Ids de los clientes con pendiente guardado y legible (los ilegibles se borran). */
export function clientesConPendiente(almacen: AlmacenPendiente | null = almacenPorDefecto()): number[] {
  if (almacen === null || typeof almacen.key !== 'function' || typeof almacen.length !== 'number') return []
  const ids: number[] = []
  for (let i = 0; i < almacen.length; i++) {
    const k = almacen.key(i)
    if (k === null || !k.startsWith(PREFIJO_PENDIENTE)) continue
    const id = Number(k.slice(PREFIJO_PENDIENTE.length))
    if (Number.isSafeInteger(id) && id > 0) ids.push(id)
  }
  return ids.filter((id) => leerPendiente(id, almacen) !== null)
}

/**
 * El pedido para `registrarPago`, con la clave del pendiente. El PIN y las transferencias vistas los pone quien llama y nunca se
 * guardan: tras un corte se vuelve a preguntar.
 */
export function pedidoDelPendiente(p: PendienteCobroCC, pin?: string, vistas: readonly string[] = []): PedidoCobroCC {
  const q = p.pedido
  return {
    claveSolicitud: p.clave,
    montoCentavos: q.montoCentavos,
    efectivoRecibidoCentavos: q.efectivoRecibidoCentavos,
    nota: q.nota,
    medio: q.medio,
    cuentaCobroId: q.cuentaCobroId,
    ...(q.medio === 'TARJETA' ? { marcaTarjeta: q.marcaTarjeta, cuotas: q.cuotas, lote: q.lote, cupon: q.cupon } : {}),
    ...(q.receptor !== null ? { receptor: q.receptor } : {}),
    ...extras(q),
    ...(vistas.length > 0 ? { transferenciasVistas: vistas } : {}),
    ...(pin !== undefined ? { pin } : {}),
  }
}

export type ClaseError = 'incierto' | 'clave_repetida' | 'pin' | 'rechazo' | 'no_guardado'

/** Códigos de negocio del backend que prueban que el cobro NO se registró (lista blanca; ante la duda, incierto). */
const CODIGOS_RECHAZO = new Set([
  'datos_invalidos', 'falta_receptor', 'cliente_inactivo', 'sin_deuda', 'abono_supera_deuda', 'no_disponible',
  'sin_turno', 'cupon_repetido', 'no_existe', 'sin_cuit_facturable', 'cuit_factura_requerido', 'cuit_factura_invalido',
  'nada_para_facturar', 'transferencia_repetida',
])

function esRechazoDeNegocio(e: ErrorApi): boolean {
  if (e.estado < 400 || e.estado >= 500 || e.estado === 401 || e.estado === 403 || e.estado === 429) return false
  return CODIGOS_RECHAZO.has(e.codigo) || e.codigo.startsWith('monto_')
}

/**
 * Qué hacer con un error del POST del cobro. Por código y con lista blanca, no por status.
 * `primerEnvio` = no hubo ningún incierto desde que nació la clave; solo ahí un 4xx de negocio es rechazo
 * (y `pin` borra el pendiente si el cajero cancela). Desde un incierto, solo 200, 201 y `clave_repetida` lo
 * resuelven; un 4xx de negocio con cuerpo válido prueba que no se cobró; todo lo demás sigue incierto.
 */
export function clasificarError(e: unknown, primerEnvio: boolean): ClaseError {
  if (e instanceof ErrorNoGuardado) return 'no_guardado'
  if (!(e instanceof ErrorApi)) return 'incierto'
  // Validación local: corre antes de guardar y de enviar; tras un incierto no prueba nada, sigue incierto.
  if (e.codigo === 'datos_invalidos' && e.estado === 0) return primerEnvio ? 'rechazo' : 'incierto'
  if (e.codigo === 'clave_repetida' && e.estado === 409) return 'clave_repetida'
  if (esErrorDePin(e.codigo) || e.estado === 429) return 'pin'
  if (esRechazoDeNegocio(e)) return 'rechazo'
  return 'incierto'
}

export type EstadoCobroCC = 'formulario' | 'cobrando' | 'registrado' | 'yaRegistrado' | 'incierto' | 'revisando' | 'otrosDatos'
/** Estados que reemplazan el formulario por un panel (el resto se ve en el formulario). */
export type EstadoPanelCC = Extract<EstadoCobroCC, 'revisando' | 'incierto' | 'registrado' | 'yaRegistrado' | 'otrosDatos'>

export function esEstadoPanelCC(e: EstadoCobroCC): e is EstadoPanelCC {
  return e === 'revisando' || e === 'incierto' || e === 'registrado' || e === 'yaRegistrado' || e === 'otrosDatos'
}
export type EventoCobroCC =
  | 'cobrar' // formulario → cobrando (primer envío)
  | 'abrirConPendiente' // formulario → revisando (reenvía lo guardado)
  | 'reintentar' // incierto → revisando
  | 'creado' // 201
  | 'yaEstaba' // 200
  | 'repetida' // 409 clave_repetida
  | 'incierto'
  | 'rechazo'
  | 'noGuardado'
  | 'pinCancelado'

const TRANSICIONES: Record<EstadoCobroCC, Partial<Record<EventoCobroCC, EstadoCobroCC>>> = {
  formulario: { cobrar: 'cobrando', abrirConPendiente: 'revisando' },
  cobrando: {
    creado: 'registrado', yaEstaba: 'yaRegistrado', repetida: 'otrosDatos', incierto: 'incierto',
    rechazo: 'formulario', noGuardado: 'formulario', pinCancelado: 'formulario',
  },
  revisando: {
    creado: 'registrado', yaEstaba: 'yaRegistrado', repetida: 'otrosDatos', incierto: 'incierto',
    rechazo: 'formulario', noGuardado: 'incierto', pinCancelado: 'incierto',
  },
  incierto: { reintentar: 'revisando' },
  registrado: {},
  yaRegistrado: {},
  otrosDatos: {},
}

/** Próximo estado, o null si el evento no corresponde (se ignora: p. ej. un segundo toque en «Cobrar»). */
export function transicion(estado: EstadoCobroCC, evento: EventoCobroCC): EstadoCobroCC | null {
  return TRANSICIONES[estado][evento] ?? null
}
