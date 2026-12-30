// Cliente HTTP de clientes, cuenta corriente, deudores y features (RF-05, RF-21, RF-47, RF-71, RN-22, RNF-03, RNF-09, RNF-12).
// Sin reintentos automáticos en POST. Plan T-PC1-15 / T-PC1-16.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { MAX_IMPORTE_CENTAVOS } from './dinero'
import { receptorAJSON, type ReceptorCobro } from './cobro'

/** Plazo del POST del cobro de cuenta: vencido = resultado incierto (T-PC6-15). */
export const PLAZO_COBRO_CC_MS = 15000

export type EstadoDeuda = 'sin_deuda' | 'dentro_limite' | 'limite_superado'
export type TipoMovimientoCC = 'CARGO' | 'PAGO' | 'AJUSTE' | 'SALDO_INICIAL'
export type ImpresionModo = 'siempre' | 'nunca' | 'preguntar'
export type ImpresionDefault = 'no_imprimir' | 'imprimir'

export interface Cliente {
  id: number
  nombre: string
  telefono: string | null
  docNro: string | null
  limiteCentavos: number
  saldoCentavos: number
  estadoDeuda: EstadoDeuda
  activo: boolean
  createdAt: string
  updatedAt: string
  deletedAt: string | null
  /** RF-86: plazo propio en días (null = usa el general). */
  plazoDias: number | null
  /** RF-86: plazo que rige hoy (propio o general). */
  plazoEfectivoDias: number | null
  /** RF-86, CP-62: null si el backend no la manda o no es coherente con el saldo. */
  antiguedad: Antiguedad | null
  /** Lo que ya debía antes de usar el sistema, con sus correcciones; 0 = no tenía (RF-21, ADR 0120). */
  deudaInicialCentavos?: number
}

export interface Antiguedad {
  tramo0a30Centavos: number
  tramo31a60Centavos: number
  tramoMas60Centavos: number
  vencidoCentavos: number
  diasDeudaMasVieja: number
  deudaMasViejaDesde: string
  /** Fecha (AAAA-MM-DD) en que venció lo más viejo; falta el backend. */
  vencidoDesde?: string
}

export interface MovimientoCC {
  id: number
  clienteId: number
  ventaId: number | null
  turnoId: number | null
  usuarioId: number
  tipo: TipoMovimientoCC
  montoCentavos: number
  facturado: boolean
  nota: string | null
  fechaHora: string
  createdAt: string
  /** Solo en la cuenta del cliente (T-DIS-06): ticket de la venta (null si no viene de una venta). */
  ventaNumeroTicket?: number | null
  /** Solo en la cuenta del cliente (T-DIS-06): saldo después de este movimiento, en centavos. */
  saldoDespuesCentavos?: number
  /** T-NUE-48: el cobro y con qué pagó (solo en los cobros de la cuenta del cliente). */
  pagoId?: number | null
  medio?: string | null
  factura?: FacturaCobroCC | null
  /** Solo en la cuenta del cliente: este AJUSTE corrige la deuda inicial (ADR 0120). */
  correccionDeudaInicial?: { anteriorCentavos: number; nuevaCentavos: number } | null
  /** En el cobro anulado y en el AJUSTE que lo anula (ADR 0126). */
  anulacion?: AnulacionCobroCC | null
  /** Código de por qué ese cobro todavía no se puede anular; null si se puede. */
  bloqueoAnulacion?: string | null
  /** El turno de ese cobro ya cerró: al anularlo, el descuento va al de hoy. */
  turnoCerrado?: boolean
}

/** Cuándo, quién y por qué se anuló un cobro de cuenta. */
export interface AnulacionCobroCC {
  pagoId: number
  montoCentavos: number
  motivo: string
  usuarioNombre: string
  autorizoNombre: string
  fechaHora: string
  cobroFechaHora: string
}

export interface PedidoAnulacionCC {
  motivo: string
  claveSolicitud: string
  /** PIN del Dueño; vacío = Dueño verificado. */
  pin: string
}

export interface ResultadoAnulacionCC {
  cliente: Cliente
  montoCentavos: number
  saldoActualCentavos: number
  otroTurno: boolean
  /** true si el backend respondió 200: ya estaba anulado con esa clave. */
  yaRegistrado?: boolean
}

/** T-NUE-43: la factura de un cobro de cuenta. */
export interface FacturaCobroCC {
  estado: 'en_tramite' | 'emitida' | 'rechazada'
  comprobanteId: number | null
  puntoVenta: number | null
  numero: number | null
  cae: string | null
  montoCentavos: number
  /** Monto menos las notas de crédito con CAE (RF-38); ausente si no vino. */
  saldoCentavos?: number
}

/** T-NUE-41: «Qué se paga» antes de cobrar. */
export interface PreviaCobroCC {
  /** A nombre de quién saldría la factura con los datos de la ficha; sin la clave, Consumidor Final. */
  receptor?: { nombre: string; docNro: string }
  debeCentavos: number
  pagaCentavos: number
  vaADeberCentavos: number
  aFavorCentavos: number
  filas: Array<{
    movimientoId: number
    fechaHora: string
    tipo: string
    ventaNumeroTicket: number | null
    debiaCentavos: number
    pagaCentavos: number
    quedaCentavos: number
  }>
  facturableCentavos: number
  exigeReceptor: boolean
  topeCentavos: number
}

/** T-NUE-45: la espera de una transferencia en el cobro de cuenta. */
export interface EsperaCC {
  id: number
  estado: 'EsperandoPago' | 'Aprobado' | 'Cancelado'
  cuentaCobroId: number
  montoCentavos: number
  desde: string
  venceEn: string
  buscando: boolean
  aviso: 'sin_conexion' | 'limite' | null
  pagoId: number | null
  candidatas: Array<{ id: number; montoCentavos: number; creado: string; e2eFin: string }>
}

/** Una espera sin confirmar, como la listan la caja y el Cierre Z. Nunca dice quién pagó. */
export interface EsperaCuenta {
  esperaId: number
  clienteId: number
  clienteNombre: string
  montoCentavos: number
  /** Hay una transferencia para confirmar. */
  llego: boolean
}

export interface PedidoEsperaCC {
  claveSolicitud: string
  montoCentavos: number
  cuentaCobroId: number
  nota?: string | null
  receptor?: ReceptorCobro
  aFavor?: boolean
  imprimir?: boolean
}

export type FiltroDeudores = 'todos' | 'vencidos' | 'limite'

export interface PagoCC {
  id: number
  ventaId: number | null
  movimientoCcId: number | null
  devolucionId: number | null
  turnoId: number
  medio: string
  montoCentavos: number
  vueltoCentavos: number
  estado: string
  createdAt: string
}

export interface Deudor {
  cliente: Cliente
  ultimoMovimiento: string
  diasDeuda: number
}

export interface FeaturesCaja {
  fiadoEnabled: boolean
  /** Pedir lote y cupón en la tarjeta a mano (RF-53, ADR 0132). */
  controlarLotes: boolean
  impresionModo: ImpresionModo
  impresionDefault: ImpresionDefault
}

export interface ResultadoMovimientosCliente {
  cliente: Cliente
  movimientos: MovimientoCC[]
  ultimoPago?: { montoCentavos: number; fechaHora: string } | null
  /** Cuánto de la deuda inicial vigente ya se pagó. */
  deudaInicialPagadaCentavos?: number
}

export interface ResultadoCobroCC {
  cliente: Cliente
  movimiento: MovimientoCC
  pago: PagoCC
  efectivoRecibidoCentavos: number
  saldoAnteriorCentavos: number
  saldoActualCentavos: number
  /** T-NUE-43: null si el cobro no se factura. */
  factura?: FacturaCobroCC | null
  /** T-PC6-15: true si el backend respondió 200 (la clave ya estaba con los mismos datos); false con 201. */
  yaRegistrado: boolean
  /** El cobro no lleva factura porque no había qué facturar. */
  sinFacturaMotivo?: 'nada_para_facturar'
}

export interface PedidoCrearCliente {
  nombre: string
  telefono?: string | null
  docNro?: string | null
  /** Sin él, el backend pone el límite de fiado por defecto (ADR 0087). */
  limiteCentavos?: number
  saldoInicialCentavos?: number
  /** Ausente no se manda; null = plazo general; 1 a 365. */
  plazoDias?: number | null
  /** PIN del Dueño: un Cajero que fija el límite de fiado lo necesita (RN-21, 409 `pin_requerido`). */
  pin?: string
}

export interface PedidoActualizarCliente {
  nombre: string
  telefono?: string | null
  docNro?: string | null
  limiteCentavos: number
  plazoDias?: number | null
  /** PIN del Dueño: un Cajero que cambia el límite de fiado lo necesita (RN-21, 409 `pin_requerido`). */
  pin?: string
}

/** Corregir la deuda inicial (RF-21, RN-21, ADR 0120). */
export interface PedidoCorreccionDeuda {
  /** La que mostraba la ventana: si cambió mientras tanto, 409 `deuda_inicial_cambio`. */
  anteriorCentavos: number
  nuevaCentavos: number
  motivo: string
  claveSolicitud: string
  /** PIN del Dueño; vacío = Dueño verificado. */
  pin: string
}

export interface PedidoCobroCC {
  /** T-PC6-15: clave del cobro (UUID); obligatoria. 1 a 100 ASCII visibles sin espacios; viaja como `clave_solicitud`. */
  claveSolicitud: string
  montoCentavos: number
  efectivoRecibidoCentavos?: number | null
  nota?: string | null
  /** T-PC3-04 (Alt+W digital en modo Manual, RF-77): por defecto EFECTIVO. */
  medio?: 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA'
  cuentaCobroId?: number | null
  marcaTarjeta?: string | null
  cuotas?: number | null
  lote?: string | null
  cupon?: string | null
  /** T-PC4-02 (RN-21): PIN del Dueño para el cobro digital a mano con un Cajero; vacío = Dueño verificado. */
  pin?: string
  /** T-PC3-12 (RN-09, RN-11): receptor de la factura; con medio digital o con `facturar`. */
  receptor?: ReceptorCobro
  /** T-NUE-42: «Hacer factura por este pago» (efectivo). */
  facturar?: boolean
  cuitFactura?: string | null
  /** T-NUE-43: comprobante del cobro por la impresora. */
  imprimir?: boolean
  /** T-NUE-44: el importe supera la deuda y el cajero vio que lo que sobra queda a favor. */
  aFavor?: boolean
  /** Los cobros iguales de los que se dijo «es otra» (RN-03). */
  transferenciasVistas?: readonly string[]
}

/** GET /api/clientes/{id}/aptitud-cobro-cc (T-PC3-12): si el facturable del cobro exige receptor. */
export interface AptitudCobroCC {
  exigeReceptor: boolean
  facturableCentavos: number
  topeCentavos: number
}

export interface ClienteClientesApi {
  aptitudCobroCC(id: number, medio: string, montoCentavos: number): Promise<AptitudCobroCC>
  obtenerFeatures(): Promise<FeaturesCaja>
  listar(op?: { q?: string; incluirBajas?: boolean }): Promise<Cliente[]>
  obtener(id: number): Promise<Cliente>
  crear(p: PedidoCrearCliente): Promise<Cliente>
  actualizar(id: number, p: PedidoActualizarCliente): Promise<Cliente>
  darDeBaja(id: number): Promise<void>
  reactivar(id: number): Promise<void>
  listarMovimientos(id: number): Promise<ResultadoMovimientosCliente>
  corregirDeudaInicial(id: number, p: PedidoCorreccionDeuda): Promise<Cliente & { yaRegistrado?: boolean }>
  listarDeudores(minDias?: number, orden?: 'saldo' | 'antiguedad'): Promise<Deudor[]>
  registrarPago(id: number, p: PedidoCobroCC): Promise<ResultadoCobroCC>
  previaCobroCC(id: number, montoCentavos: number, medio: string, facturar?: boolean): Promise<PreviaCobroCC>
  detallePago(id: number, pagoId: number): Promise<ResultadoCobroCC>
  anularCobroCC(id: number, pagoId: number, p: PedidoAnulacionCC): Promise<ResultadoAnulacionCC>
  imprimirPago(id: number, pagoId: number): Promise<void>
  imprimirDeudores(filtro: FiltroDeudores): Promise<void>
  listarEsperasCC(): Promise<EsperaCuenta[]>
  verEsperaCC(id: number): Promise<EsperaCC | null>
  iniciarEsperaCC(id: number, p: PedidoEsperaCC): Promise<EsperaCC>
  /** `vistas`: los cobros iguales de los que se dijo «es otra» (RN-03). `pin`: si la transferencia puede ser de otro pago (RN-23). */
  confirmarEsperaCC(id: number, esperaId: number, pagoMpId: number, vistas?: readonly string[], pin?: string): Promise<ResultadoCobroCC>
  cancelarEsperaCC(id: number, esperaId: number): Promise<EsperaCC>
  revisarEsperaCC(id: number, esperaId: number): Promise<EsperaCC>
}

interface ClienteJSON {
  id: number
  nombre: string
  telefono: string | null
  doc_nro: string | null
  limite_centavos: number
  saldo_centavos: number
  estado_deuda: EstadoDeuda
  activo: boolean
  created_at: string
  updated_at: string
  deleted_at: string | null
  plazo_dias?: number | null
  plazo_efectivo_dias?: number | null
  antiguedad?: Record<string, unknown> | null
  deuda_inicial_centavos?: number
}

interface MovimientoCCJSON {
  id: number
  cliente_id: number
  venta_id: number | null
  turno_id: number | null
  usuario_id: number
  tipo: TipoMovimientoCC
  monto_centavos: number
  facturado: boolean
  nota: string | null
  fecha_hora: string
  created_at: string
  venta_numero_ticket?: number | null
  saldo_despues_centavos?: number
  pago_id?: number | null
  medio?: string | null
  factura?: FacturaCobroJSON | null
  correccion_deuda_inicial?: { anterior_centavos: number; nueva_centavos: number } | null
  anulacion?: AnulacionJSON | null
  bloqueo_anulacion?: string | null
  turno_cerrado?: boolean
}

interface AnulacionJSON {
  pago_id: number
  monto_centavos: number
  motivo: string
  usuario_nombre: string
  autorizo_nombre: string
  fecha_hora: string
  cobro_fecha_hora: string
}

interface FacturaCobroJSON {
  estado: FacturaCobroCC['estado']
  comprobante_id: number | null
  punto_venta: number | null
  numero: number | null
  cae: string | null
  monto_centavos: number
  saldo_centavos?: number | null
}

interface EsperaCCJSON {
  id: number
  estado: EsperaCC['estado']
  cuenta_cobro_id: number
  monto_centavos: number
  desde: string
  vence_en: string
  buscando: boolean
  aviso?: 'sin_conexion' | 'limite'
  pago_id?: number
  candidatas: Array<{ id: number; monto_centavos: number; creado: string; e2e_fin: string }>
}

export interface EsperaCuentaJSON {
  espera_id: number
  cliente_id: number
  cliente_nombre: string
  monto_centavos: number
  llego: boolean
}

interface PagoCCJSON {
  id: number
  venta_id: number | null
  movimiento_cc_id: number | null
  devolucion_id: number | null
  turno_id: number
  medio: string
  monto_centavos: number
  vuelto_centavos: number
  estado: string
  created_at: string
}

interface DeudorJSON {
  cliente: ClienteJSON
  ultimo_movimiento: string
  dias_deuda: number
}

export interface CobroCCJSON {
  sin_factura_motivo?: string
  cliente: ClienteJSON
  movimiento: MovimientoCCJSON
  pago: PagoCCJSON
  efectivo_recibido_centavos: number
  saldo_anterior_centavos: number
  saldo_actual_centavos: number
  factura?: FacturaCobroJSON | null
}

const MSG_PLAZO = 'El plazo de pago tiene que estar entre 1 y 365 días.'

function entero(v: unknown): v is number {
  return typeof v === 'number' && Number.isSafeInteger(v)
}

/** Antigüedad coherente con el saldo; si no, null (nunca «al día» con ceros inventados). */
function mapearAntiguedad(a: Record<string, unknown> | null | undefined, saldo: number): Antiguedad | null {
  if (a === null || a === undefined || typeof a !== 'object') return null
  const t0 = a.tramo_0_30_centavos
  const t31 = a.tramo_31_60_centavos
  const t61 = a.tramo_mas_60_centavos
  const venc = a.vencido_centavos
  const dias = a.dias_deuda_mas_vieja
  const desde = a.deuda_mas_vieja_desde
  if (!entero(t0) || !entero(t31) || !entero(t61) || !entero(venc) || !entero(dias)) return null
  if (typeof desde !== 'string' && desde !== null && desde !== undefined) return null
  if (saldo > 0 && (t0 + t31 + t61 !== saldo || venc < 0 || venc > saldo)) return null
  return {
    tramo0a30Centavos: t0,
    tramo31a60Centavos: t31,
    tramoMas60Centavos: t61,
    vencidoCentavos: venc,
    diasDeudaMasVieja: dias,
    deudaMasViejaDesde: typeof desde === 'string' ? desde : '',
    ...(typeof a.vencido_desde === 'string' ? { vencidoDesde: a.vencido_desde } : {}),
  }
}

function validarPlazo(p: number | null | undefined): void {
  if (p === undefined || p === null) return
  exigirEnteroEnRango(p, 1, 365, MSG_PLAZO)
}

function mapearCliente(c: ClienteJSON): Cliente {
  return {
    id: c.id,
    nombre: c.nombre,
    telefono: c.telefono,
    docNro: c.doc_nro,
    limiteCentavos: c.limite_centavos,
    saldoCentavos: c.saldo_centavos,
    estadoDeuda: c.estado_deuda,
    activo: c.activo,
    createdAt: c.created_at,
    updatedAt: c.updated_at,
    deletedAt: c.deleted_at,
    plazoDias: c.plazo_dias ?? null,
    plazoEfectivoDias: c.plazo_efectivo_dias ?? null,
    antiguedad: mapearAntiguedad(c.antiguedad, c.saldo_centavos),
    ...(c.deuda_inicial_centavos !== undefined ? { deudaInicialCentavos: c.deuda_inicial_centavos } : {}),
  }
}

function mapearMovimiento(m: MovimientoCCJSON): MovimientoCC {
  return {
    id: m.id,
    clienteId: m.cliente_id,
    ventaId: m.venta_id,
    turnoId: m.turno_id,
    usuarioId: m.usuario_id,
    tipo: m.tipo,
    montoCentavos: m.monto_centavos,
    facturado: m.facturado,
    nota: m.nota,
    fechaHora: m.fecha_hora,
    createdAt: m.created_at,
    ...(m.venta_numero_ticket !== undefined ? { ventaNumeroTicket: m.venta_numero_ticket } : {}),
    ...(m.saldo_despues_centavos !== undefined ? { saldoDespuesCentavos: m.saldo_despues_centavos } : {}),
    ...(m.pago_id !== undefined ? { pagoId: m.pago_id } : {}),
    ...(m.medio !== undefined ? { medio: m.medio } : {}),
    ...(m.factura !== undefined ? { factura: mapearFactura(m.factura) } : {}),
    ...(m.correccion_deuda_inicial !== undefined
      ? {
          correccionDeudaInicial:
            m.correccion_deuda_inicial === null
              ? null
              : { anteriorCentavos: m.correccion_deuda_inicial.anterior_centavos, nuevaCentavos: m.correccion_deuda_inicial.nueva_centavos },
        }
      : {}),
    ...(m.anulacion !== undefined ? { anulacion: mapearAnulacion(m.anulacion) } : {}),
    ...(m.bloqueo_anulacion !== undefined ? { bloqueoAnulacion: m.bloqueo_anulacion } : {}),
    ...(m.turno_cerrado !== undefined ? { turnoCerrado: m.turno_cerrado } : {}),
  }
}

function mapearAnulacion(a: AnulacionJSON | null): AnulacionCobroCC | null {
  if (a === null) return null
  return {
    pagoId: a.pago_id,
    montoCentavos: a.monto_centavos,
    motivo: a.motivo,
    usuarioNombre: a.usuario_nombre,
    autorizoNombre: a.autorizo_nombre,
    fechaHora: a.fecha_hora,
    cobroFechaHora: a.cobro_fecha_hora,
  }
}

function mapearFactura(f: FacturaCobroJSON | null): FacturaCobroCC | null {
  if (f === null) return null
  return { estado: f.estado, comprobanteId: f.comprobante_id, puntoVenta: f.punto_venta, numero: f.numero, cae: f.cae, montoCentavos: f.monto_centavos, ...(typeof f.saldo_centavos === 'number' ? { saldoCentavos: f.saldo_centavos } : {}) }
}

export function mapearCobro(r: CobroCCJSON, yaRegistrado: boolean): ResultadoCobroCC {
  return {
    yaRegistrado,
    cliente: mapearCliente(r.cliente),
    movimiento: mapearMovimiento(r.movimiento),
    pago: mapearPago(r.pago),
    efectivoRecibidoCentavos: r.efectivo_recibido_centavos,
    saldoAnteriorCentavos: r.saldo_anterior_centavos,
    saldoActualCentavos: r.saldo_actual_centavos,
    ...(r.factura !== undefined ? { factura: mapearFactura(r.factura) } : {}),
    ...(r.sin_factura_motivo === 'nada_para_facturar' ? { sinFacturaMotivo: 'nada_para_facturar' as const } : {}),
  }
}

function mapearEspera(e: EsperaCCJSON): EsperaCC {
  return {
    id: e.id,
    estado: e.estado,
    cuentaCobroId: e.cuenta_cobro_id,
    montoCentavos: e.monto_centavos,
    desde: e.desde,
    venceEn: e.vence_en,
    buscando: e.buscando,
    aviso: e.aviso ?? null,
    pagoId: e.pago_id ?? null,
    candidatas: e.candidatas.map((c) => ({ id: c.id, montoCentavos: c.monto_centavos, creado: c.creado, e2eFin: c.e2e_fin })),
  }
}

export function mapearEsperaCuenta(e: EsperaCuentaJSON): EsperaCuenta {
  return { esperaId: e.espera_id, clienteId: e.cliente_id, clienteNombre: e.cliente_nombre, montoCentavos: e.monto_centavos, llego: e.llego }
}

function exigirClave(clave: string): void {
  if (typeof clave !== 'string' || !/^[\x21-\x7e]{1,100}$/.test(clave)) {
    throw new ErrorApi('datos_invalidos', 'La clave de la solicitud no es válida.', 0)
  }
}

function mapearPago(p: PagoCCJSON): PagoCC {
  return {
    id: p.id,
    ventaId: p.venta_id,
    movimientoCcId: p.movimiento_cc_id,
    devolucionId: p.devolucion_id,
    turnoId: p.turno_id,
    medio: p.medio,
    montoCentavos: p.monto_centavos,
    vueltoCentavos: p.vuelto_centavos,
    estado: p.estado,
    createdAt: p.created_at,
  }
}

function exigirId(id: number, mensaje = 'Ese cliente no es válido.'): void {
  if (!Number.isSafeInteger(id) || id <= 0) {
    throw new ErrorApi('datos_invalidos', mensaje, 0)
  }
}

function exigirEnteroEnRango(n: number, min: number, max: number, mensaje: string): void {
  if (!Number.isSafeInteger(n) || n < min || n > max) {
    throw new ErrorApi('datos_invalidos', mensaje, 0)
  }
}

function normalizarOpcional(v: string | null | undefined, maxLen: number, mensajeLargo: string): string | null {
  if (v === undefined || v === null) return null
  const t = v.trim()
  if (t === '') return null
  if (t.length > maxLen) throw new ErrorApi('datos_invalidos', mensajeLargo, 0)
  return t
}

function validarDatosBase(p: PedidoActualizarCliente): {
  nombre: string
  telefono: string | null
  doc_nro: string | null
  limite_centavos: number
} {
  const nombre = p.nombre.trim()
  if (nombre === '' || nombre.length > 100) {
    throw new ErrorApi('datos_invalidos', 'Ingresá un nombre válido (hasta 100 caracteres).', 0)
  }
  const telefono = normalizarOpcional(p.telefono, 40, 'El teléfono no puede superar 40 caracteres.')
  const docNro = normalizarOpcional(p.docNro, 11, 'Ingresá un DNI o CUIT de 7, 8 u 11 dígitos.')
  if (docNro !== null && (!/^[0-9]+$/.test(docNro) || ![7, 8, 11].includes(docNro.length))) {
    throw new ErrorApi('datos_invalidos', 'Ingresá un DNI o CUIT de 7, 8 u 11 dígitos.', 0)
  }
  exigirEnteroEnRango(p.limiteCentavos, 0, MAX_IMPORTE_CENTAVOS, 'Ingresá un límite de fiado válido.')
  return {
    nombre,
    telefono,
    doc_nro: docNro,
    limite_centavos: p.limiteCentavos,
  }
}

export function crearClienteClientesApi(api: Api): ClienteClientesApi {
  return {
    async obtenerFeatures() {
      const r = await api.pedir<{
        fiado_enabled?: unknown
        controlar_lotes?: unknown
        impresion_modo?: unknown
        impresion_default?: unknown
      }>('GET', '/api/caja/features')
      if (
        typeof r.fiado_enabled !== 'boolean' ||
        (r.impresion_modo !== 'siempre' && r.impresion_modo !== 'nunca' && r.impresion_modo !== 'preguntar') ||
        (r.impresion_default !== 'no_imprimir' && r.impresion_default !== 'imprimir')
      ) {
        throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
      }
      return {
        fiadoEnabled: r.fiado_enabled,
        // Si falta vale apagada, igual que en el backend (ADR 0132; auditoría 2026-12-26, N-04).
        controlarLotes: r.controlar_lotes === true,
        impresionModo: r.impresion_modo,
        impresionDefault: r.impresion_default,
      }
    },

    async listar(op) {
      const params = new URLSearchParams()
      if (op?.incluirBajas !== undefined) params.set('incluir_bajas', String(op.incluirBajas))
      const q = op?.q?.trim()
      if (q) params.set('q', q)
      const qs = params.toString()
      const ruta = qs === '' ? '/api/clientes' : `/api/clientes?${qs}`
      const r = await api.pedir<{ clientes: ClienteJSON[] }>('GET', ruta)
      return r.clientes.map(mapearCliente)
    },

    async obtener(id) {
      exigirId(id)
      const r = await api.pedir<{ cliente: ClienteJSON }>('GET', `/api/clientes/${id}`)
      return mapearCliente(r.cliente)
    },

    async crear(p) {
      const { limite_centavos, ...resto } = validarDatosBase({ ...p, limiteCentavos: p.limiteCentavos ?? 0 })
      const base = p.limiteCentavos === undefined ? resto : { ...resto, limite_centavos }
      const saldoInicial = p.saldoInicialCentavos ?? 0
      exigirEnteroEnRango(saldoInicial, 0, MAX_IMPORTE_CENTAVOS, 'Ingresá una deuda inicial válida.')
      validarPlazo(p.plazoDias)
      const r = await api.pedir<{ cliente: ClienteJSON }>('POST', '/api/clientes', {
        ...base,
        saldo_inicial_centavos: saldoInicial,
        ...(p.plazoDias !== undefined ? { plazo_dias: p.plazoDias } : {}),
        ...(p.pin !== undefined ? { pin: p.pin } : {}),
      })
      return mapearCliente(r.cliente)
    },

    async actualizar(id, p) {
      exigirId(id)
      const base = validarDatosBase(p)
      validarPlazo(p.plazoDias)
      const cuerpo = { ...base, ...(p.plazoDias !== undefined ? { plazo_dias: p.plazoDias } : {}), ...(p.pin !== undefined ? { pin: p.pin } : {}) }
      const r = await api.pedir<{ cliente: ClienteJSON }>('PUT', `/api/clientes/${id}`, cuerpo)
      return mapearCliente(r.cliente)
    },

    async darDeBaja(id) {
      exigirId(id)
      await api.pedir<void>('POST', `/api/clientes/${id}/baja`)
    },

    async reactivar(id) {
      exigirId(id)
      await api.pedir<void>('POST', `/api/clientes/${id}/reactivar`)
    },

    async listarMovimientos(id) {
      exigirId(id)
      const r = await api.pedir<{
        cliente: ClienteJSON
        movimientos: MovimientoCCJSON[]
        ultimo_pago?: { monto_centavos: number; fecha_hora: string } | null
        deuda_inicial_pagada_centavos?: number
      }>(
        'GET',
        `/api/clientes/${id}/movimientos`,
      )
      return {
        cliente: mapearCliente(r.cliente),
        movimientos: r.movimientos.map(mapearMovimiento),
        ...(r.ultimo_pago !== undefined
          ? { ultimoPago: r.ultimo_pago === null ? null : { montoCentavos: r.ultimo_pago.monto_centavos, fechaHora: r.ultimo_pago.fecha_hora } }
          : {}),
        ...(r.deuda_inicial_pagada_centavos !== undefined ? { deudaInicialPagadaCentavos: r.deuda_inicial_pagada_centavos } : {}),
      }
    },

    async corregirDeudaInicial(id, p) {
      exigirId(id)
      exigirClave(p.claveSolicitud)
      let estado = 0
      const r = await api.pedir<{ cliente: ClienteJSON }>(
        'POST',
        `/api/clientes/${id}/deuda-inicial`,
        { anterior_centavos: p.anteriorCentavos, nueva_centavos: p.nuevaCentavos, motivo: p.motivo, clave_solicitud: p.claveSolicitud, pin: p.pin },
        { alEstado: (e) => (estado = e) },
      )
      return { ...mapearCliente(r.cliente), ...(estado === 200 ? { yaRegistrado: true } : {}) }
    },

    async listarDeudores(minDias = 0, orden) {
      exigirEnteroEnRango(minDias, 0, 100_000, 'Los días mínimos no son válidos.')
      const params = new URLSearchParams()
      if (minDias > 0) params.set('min_dias', String(minDias))
      if (orden !== undefined) params.set('orden', orden)
      const qs = params.toString()
      const ruta = qs === '' ? '/api/clientes/deudores' : `/api/clientes/deudores?${qs}`
      const r = await api.pedir<{ deudores: DeudorJSON[] }>('GET', ruta)
      return r.deudores.map((d) => ({
        cliente: mapearCliente(d.cliente),
        ultimoMovimiento: d.ultimo_movimiento,
        diasDeuda: d.dias_deuda,
      }))
    },

    async aptitudCobroCC(id, medio, montoCentavos) {
      exigirId(id)
      exigirEnteroEnRango(montoCentavos, 1, MAX_IMPORTE_CENTAVOS, 'Ingresá un monto mayor a $0.')
      const r = await api.pedir<{ exige_receptor: boolean; facturable_centavos: number; tope_centavos: number }>(
        'GET',
        `/api/clientes/${id}/aptitud-cobro-cc?medio=${encodeURIComponent(medio)}&monto=${montoCentavos}`,
      )
      return { exigeReceptor: r.exige_receptor, facturableCentavos: r.facturable_centavos, topeCentavos: r.tope_centavos }
    },

    async registrarPago(id, p) {
      exigirId(id)
      exigirClave(p.claveSolicitud)
      exigirEnteroEnRango(p.montoCentavos, 1, MAX_IMPORTE_CENTAVOS, 'Ingresá un monto mayor a $0.')
      const recibido = p.efectivoRecibidoCentavos ?? null
      if (recibido !== null) {
        exigirEnteroEnRango(recibido, 1, MAX_IMPORTE_CENTAVOS, 'Ingresá un efectivo recibido válido.')
        if (recibido < p.montoCentavos) {
          throw new ErrorApi('datos_invalidos', 'El efectivo recibido tiene que cubrir el monto a cobrar.', 0)
        }
      }
      const nota = normalizarOpcional(p.nota, 500, 'La nota no puede superar 500 caracteres.')
      const medio = p.medio ?? 'EFECTIVO'
      const cuerpo: Record<string, unknown> = {
        clave_solicitud: p.claveSolicitud,
        monto_centavos: p.montoCentavos,
        efectivo_recibido_centavos: recibido,
        nota,
        medio,
        cuenta_cobro_id: p.cuentaCobroId ?? null,
      }
      if (medio === 'EFECTIVO') {
        if (p.cuentaCobroId !== undefined && p.cuentaCobroId !== null) {
          throw new ErrorApi('datos_invalidos', 'El efectivo no lleva cuenta de cobro.', 0)
        }
      } else {
        if (recibido !== null) throw new ErrorApi('datos_invalidos', 'Este medio no lleva efectivo recibido.', 0)
        exigirEnteroEnRango(p.cuentaCobroId ?? 0, 1, Number.MAX_SAFE_INTEGER, 'Elegí una cuenta de cobro.')
        if (medio === 'TARJETA') {
          const marca = p.marcaTarjeta?.trim() ?? ''
          const lote = p.lote?.trim() ?? ''
          const cupon = p.cupon?.trim() ?? ''
          if (marca === '') throw new ErrorApi('datos_invalidos', 'Ingresá la marca de la tarjeta.', 0)
          exigirEnteroEnRango(p.cuotas ?? 0, 1, 999, 'Indicá la cantidad de cuotas (1 o más).')
          // Los dos o ninguno: si hacen falta lo dice «Controlar lotes de tarjeta» (ADR 0132).
          if (lote === '' && cupon !== '') throw new ErrorApi('datos_invalidos', 'Ingresá el número de lote.', 0)
          if (cupon === '' && lote !== '') throw new ErrorApi('datos_invalidos', 'Ingresá el número de cupón.', 0)
          cuerpo.marca_tarjeta = marca
          cuerpo.cuotas = p.cuotas
          if (lote !== '') {
            cuerpo.lote = lote
            cuerpo.cupon = cupon
          }
        }
        if (p.receptor !== undefined) cuerpo.receptor = receptorAJSON(p.receptor)
      }
      if (medio === 'EFECTIVO' && p.facturar) {
        cuerpo.facturar = true
        if (p.cuitFactura) cuerpo.cuit_factura = p.cuitFactura
        if (p.receptor !== undefined) cuerpo.receptor = receptorAJSON(p.receptor)
      }
      if (p.imprimir) cuerpo.imprimir = true
      if (p.aFavor) cuerpo.a_favor = true
      if (p.transferenciasVistas?.length) cuerpo.transferencias_vistas = p.transferenciasVistas
      if (p.pin !== undefined) cuerpo.pin = p.pin
      let estado = 0
      const r = await api.pedir<CobroCCJSON>('POST', `/api/clientes/${id}/pagos`, cuerpo, {
        signal: AbortSignal.timeout(PLAZO_COBRO_CC_MS),
        alEstado: (e) => {
          estado = e
        },
      })
      return mapearCobro(r, estado === 200)
    },

    async previaCobroCC(id, montoCentavos, medio, facturar) {
      exigirId(id)
      exigirEnteroEnRango(montoCentavos, 1, MAX_IMPORTE_CENTAVOS, 'Ingresá un monto mayor a $0.')
      const r = await api.pedir<{
        debe_centavos: number
        paga_centavos: number
        va_a_deber_centavos: number
        a_favor_centavos: number
        filas: Array<{ movimiento_id: number; fecha_hora: string; tipo: string; venta_numero_ticket: number | null; debia_centavos: number; paga_centavos: number; queda_centavos: number }>
        facturable_centavos: number
        exige_receptor: boolean
        tope_centavos: number
        receptor?: { nombre: string; doc_nro: string | number } | null
      }>('GET', `/api/clientes/${id}/cobro-previa?monto=${montoCentavos}&medio=${encodeURIComponent(medio)}${facturar ? '&facturar=true' : ''}`)
      return {
        debeCentavos: r.debe_centavos,
        pagaCentavos: r.paga_centavos,
        vaADeberCentavos: r.va_a_deber_centavos,
        aFavorCentavos: r.a_favor_centavos,
        filas: r.filas.map((f) => ({
          movimientoId: f.movimiento_id,
          fechaHora: f.fecha_hora,
          tipo: f.tipo,
          ventaNumeroTicket: f.venta_numero_ticket,
          debiaCentavos: f.debia_centavos,
          pagaCentavos: f.paga_centavos,
          quedaCentavos: f.queda_centavos,
        })),
        facturableCentavos: r.facturable_centavos,
        exigeReceptor: r.exige_receptor,
        topeCentavos: r.tope_centavos,
        ...(r.receptor ? { receptor: { nombre: r.receptor.nombre, docNro: String(r.receptor.doc_nro) } } : {}),
      }
    },

    async detallePago(id, pagoId) {
      exigirId(id)
      return mapearCobro(await api.pedir<CobroCCJSON>('GET', `/api/clientes/${id}/pagos/${pagoId}`), false)
    },

    async anularCobroCC(id, pagoId, p) {
      exigirId(id)
      exigirId(pagoId, 'Ese cobro no es válido.')
      exigirClave(p.claveSolicitud)
      let estado = 0
      const r = await api.pedir<{ cliente: ClienteJSON; anulacion: AnulacionJSON; saldo_actual_centavos: number; otro_turno: boolean }>(
        'POST',
        `/api/clientes/${id}/pagos/${pagoId}/anular`,
        { motivo: p.motivo, clave_solicitud: p.claveSolicitud, pin: p.pin },
        { alEstado: (e) => (estado = e) },
      )
      return {
        cliente: mapearCliente(r.cliente),
        montoCentavos: r.anulacion.monto_centavos,
        saldoActualCentavos: r.saldo_actual_centavos,
        otroTurno: r.otro_turno,
        ...(estado === 200 ? { yaRegistrado: true } : {}),
      }
    },

    async imprimirPago(id, pagoId) {
      exigirId(id)
      await api.pedir('POST', `/api/clientes/${id}/pagos/${pagoId}/imprimir`, {})
    },

    async imprimirDeudores(filtro) {
      await api.pedir('POST', '/api/clientes/deudores/imprimir', { filtro })
    },

    async listarEsperasCC() {
      const r = await api.pedir<{ esperas: EsperaCuentaJSON[] }>('GET', '/api/clientes/transferencias')
      return r.esperas.map(mapearEsperaCuenta)
    },

    async verEsperaCC(id) {
      exigirId(id)
      const r = await api.pedir<{ espera: EsperaCCJSON | null }>('GET', `/api/clientes/${id}/transferencia`)
      return r.espera ? mapearEspera(r.espera) : null
    },

    async iniciarEsperaCC(id, p) {
      exigirId(id)
      exigirClave(p.claveSolicitud)
      exigirEnteroEnRango(p.montoCentavos, 1, MAX_IMPORTE_CENTAVOS, 'Ingresá un monto mayor a $0.')
      const r = await api.pedir<{ espera: EsperaCCJSON }>('POST', `/api/clientes/${id}/transferencia`, {
        clave_solicitud: p.claveSolicitud,
        monto_centavos: p.montoCentavos,
        cuenta_cobro_id: p.cuentaCobroId,
        ...(p.nota ? { nota: p.nota } : {}),
        ...(p.receptor !== undefined ? { receptor: receptorAJSON(p.receptor) } : {}),
        ...(p.aFavor ? { a_favor: true } : {}),
        ...(p.imprimir ? { imprimir: true } : {}),
      })
      return mapearEspera(r.espera)
    },

    async confirmarEsperaCC(id, esperaId, pagoMpId, vistas = [], pin) {
      exigirId(id)
      let estado = 0
      const r = await api.pedir<CobroCCJSON>('POST', `/api/clientes/${id}/transferencia/${esperaId}/confirmar`, {
        pago_mp_id: pagoMpId,
        ...(vistas.length === 0 ? {} : { transferencias_vistas: vistas }),
        ...(pin === undefined ? {} : { pin }),
      }, {
        signal: AbortSignal.timeout(PLAZO_COBRO_CC_MS),
        alEstado: (e) => {
          estado = e
        },
      })
      return mapearCobro(r, estado === 200)
    },

    async cancelarEsperaCC(id, esperaId) {
      exigirId(id)
      const r = await api.pedir<{ espera: EsperaCCJSON }>('POST', `/api/clientes/${id}/transferencia/${esperaId}/cancelar`, {})
      return mapearEspera(r.espera)
    },

    async revisarEsperaCC(id, esperaId) {
      exigirId(id)
      const r = await api.pedir<{ espera: EsperaCCJSON }>('POST', `/api/clientes/${id}/transferencia/${esperaId}/revisar`, {})
      return mapearEspera(r.espera)
    },
  }
}
