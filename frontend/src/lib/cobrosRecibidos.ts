// Lógica pura y cliente HTTP de cobros recibidos sin venta (RF-80, RN-23,
// RNF-03, RNF-04, CP-51). Nunca lee ni expone datos personales del pagador.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { comprobanteCobroDeJSON, fiadosDeJSON, motivoARevisarDeJSON, type CobroConFactura, type ComprobanteCobro, type FiadoPosible, type MotivoARevisar } from './cobrosFacturacion'
import { cuentaDeJSON, type CuentaCobro, type CuentaCobroJSON } from './cuentasApi'

export type EstadoCobroRecibido = 'Recibido' | 'ARevisar' | 'AFacturar' | 'NoEsVenta'
export type TipoCobroRecibido = 'TRANSFERENCIA_CVU' | 'ENVIO_MP' | 'OTRO_INGRESO'
export type EstadoConsultaCobros = 'OK' | 'SIN_CONEXION' | 'TOKEN_RECHAZADO'

/** Ticket sin cobrar que coincide con el monto de un cobro (RN-23, ADR 0113). */
export interface TicketEsperando {
  ventaId: number
  numeroTicket: number
  /** Creación del ticket, RFC 3339 en UTC. */
  hora: string
  totalCentavos: number
  /** false: es el ticket abierto en la caja. */
  enEspera: boolean
  estado?: string
}

export interface CobroRecibido {
  id: number
  cuentaCobroId: number
  cuentaNombre: string
  operacionId: string
  montoCentavos: number
  fechaPago: string
  tipo: TipoCobroRecibido
  estado: EstadoCobroRecibido
  pagoId: number | null
  /** Número de ticket de la venta vinculada (si hay vínculo). */
  ventaNumeroTicket: number | null
  e2eFin: string | null
  comprobante?: ComprobanteCobro | null
  // Lo que dibuja I-Cobros-recibidos y el backend todavía no manda (BACKEND-PENDIENTE «Fidelidad al lienzo»).
  nombrePagador?: string
  medio?: 'qr' | 'point'
  ventaFacturada?: boolean
  marcadoPor?: string
  ventaSugeridaNumero?: number
  pagoAnotado?: { fechaHora: string; cliente: string; montoCentavos: number }
  motivoARevisar?: MotivoARevisar | null
  tickets?: TicketEsperando[]
  /** Clientes que deben justo ese monto, con un fiado ya facturado (motivo `fiado_facturado`). */
  fiados?: FiadoPosible[]
  /** Plata que Mercado Pago devolvió de este cobro (ADR 0114); se omite en 0. */
  montoDevueltoCentavos?: number
}

export interface EstadoCuentaCobros {
  cuentaCobroId: number
  cuentaNombre: string
  verCobros: boolean
  sonidoCobros: boolean
  ultimaConsultaEn: string | null
  ultimoIntentoEn: string
  estadoConsulta: EstadoConsultaCobros
  /** Rubro de facturación de la cuenta (RF-81); null si no tiene. */
  rubroId?: number | null
}

export interface FiltroCobrosRecibidos {
  cuentaCobroId?: number | null
  estado?: EstadoCobroRecibido | ''
  limite?: number
}

export interface ListadoCobrosRecibidos {
  cobros: CobroRecibido[]
  cuentas: EstadoCuentaCobros[]
}

export interface EvaluacionAvisoCobros {
  sonar: boolean
  resaltarIDs: number[]
}

type Objeto = Record<string, unknown>

function invalido(): never {
  throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function objeto(v: unknown): Objeto {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) invalido()
  return v as Objeto
}

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) invalido()
  return v
}

function texto(v: unknown): string {
  if (typeof v !== 'string') invalido()
  return v
}

function booleano(v: unknown): boolean {
  if (typeof v !== 'boolean') invalido()
  return v
}

function parsearTipo(v: unknown): TipoCobroRecibido {
  const t = texto(v)
  if (t === 'TRANSFERENCIA_CVU' || t === 'ENVIO_MP' || t === 'OTRO_INGRESO') return t
  return invalido()
}

function parsearEstado(v: unknown): EstadoCobroRecibido {
  const e = texto(v)
  if (e === 'Recibido' || e === 'ARevisar' || e === 'AFacturar' || e === 'NoEsVenta') return e
  return invalido()
}

function parsearEstadoConsulta(v: unknown): EstadoConsultaCobros {
  if (v === undefined || v === null || v === '') return 'OK'
  const e = texto(v)
  if (e === 'OK' || e === 'SIN_CONEXION' || e === 'TOKEN_RECHAZADO') return e
  return invalido()
}

/** Campos opcionales del contrato pendiente: solo se copian si vienen. */
function extrasDeJSON(o: Record<string, unknown>): Partial<CobroRecibido> {
  const x: Partial<CobroRecibido> = {}
  if (typeof o.nombre_pagador === 'string' && o.nombre_pagador !== '') x.nombrePagador = o.nombre_pagador
  if (o.medio === 'qr' || o.medio === 'point') x.medio = o.medio
  if (typeof o.venta_facturada === 'boolean') x.ventaFacturada = o.venta_facturada
  if (typeof o.marcado_por === 'string' && o.marcado_por !== '') x.marcadoPor = o.marcado_por
  if (o.venta_sugerida !== undefined && o.venta_sugerida !== null) x.ventaSugeridaNumero = entero(o.venta_sugerida)
  if (o.pago_anotado !== undefined && o.pago_anotado !== null) {
    const p = objeto(o.pago_anotado)
    x.pagoAnotado = { fechaHora: texto(p.fecha_hora), cliente: texto(p.cliente), montoCentavos: entero(p.monto_centavos) }
  }
  if (o.monto_devuelto_centavos !== undefined && o.monto_devuelto_centavos !== null) x.montoDevueltoCentavos = entero(o.monto_devuelto_centavos)
  if (Array.isArray(o.tickets) && o.tickets.length > 0) x.tickets = o.tickets.map(ticketDeJSON)
  const fiados = fiadosDeJSON(o.fiados)
  if (fiados.length > 0) x.fiados = fiados
  return x
}

function ticketDeJSON(v: unknown): TicketEsperando {
  const o = objeto(v)
  return {
    ventaId: entero(o.venta_id),
    numeroTicket: entero(o.numero_ticket),
    hora: texto(o.hora),
    totalCentavos: entero(o.total_centavos),
    enEspera: booleano(o.en_espera),
    ...(typeof o.estado === 'string' && o.estado !== '' ? { estado: o.estado } : {}),
  }
}

export function cobroRecibidoDeJSON(v: unknown): CobroRecibido {
  const o = objeto(v)
  return {
    ...extrasDeJSON(o),
    id: entero(o.id),
    cuentaCobroId: entero(o.cuenta_cobro_id),
    cuentaNombre: texto(o.cuenta_nombre),
    operacionId: texto(o.operacion_id),
    montoCentavos: entero(o.monto_centavos),
    fechaPago: texto(o.fecha_pago),
    tipo: parsearTipo(o.tipo),
    estado: parsearEstado(o.estado),
    pagoId: o.pago_id === undefined || o.pago_id === null ? null : entero(o.pago_id),
    ventaNumeroTicket:
      o.venta_numero_ticket === undefined || o.venta_numero_ticket === null ? null : entero(o.venta_numero_ticket),
    e2eFin: o.e2e_fin === undefined || o.e2e_fin === null || o.e2e_fin === '' ? null : texto(o.e2e_fin),
    ...(o.comprobante != null ? { comprobante: comprobanteCobroDeJSON(o.comprobante) } : {}),
    ...(motivoARevisarDeJSON(o.motivo_a_revisar) !== null ? { motivoARevisar: motivoARevisarDeJSON(o.motivo_a_revisar) } : {}),
  }
}

export function estadoCuentaCobrosDeJSON(v: unknown): EstadoCuentaCobros {
  const o = objeto(v)
  return {
    cuentaCobroId: entero(o.cuenta_cobro_id),
    cuentaNombre: texto(o.cuenta_nombre),
    verCobros: booleano(o.ver_cobros),
    sonidoCobros: booleano(o.sonido_cobros),
    ultimaConsultaEn:
      o.ultima_consulta_en === undefined || o.ultima_consulta_en === null || o.ultima_consulta_en === ''
        ? null
        : texto(o.ultima_consulta_en),
    ultimoIntentoEn: o.ultimo_intento_en === undefined || o.ultimo_intento_en === null ? '' : texto(o.ultimo_intento_en),
    estadoConsulta: parsearEstadoConsulta(o.estado_consulta),
    ...(typeof o.rubro_id === 'number' ? { rubroId: o.rubro_id } : {}),
  }
}

export function crearClienteCobrosRecibidos(api: Api) {
  return {
    async listar(filtros: FiltroCobrosRecibidos = {}): Promise<ListadoCobrosRecibidos> {
      const params = new URLSearchParams()
      if (filtros.cuentaCobroId !== undefined && filtros.cuentaCobroId !== null) {
        params.set('cuenta_cobro_id', String(filtros.cuentaCobroId))
      }
      if (filtros.estado) {
        params.set('estado', filtros.estado)
      }
      if (filtros.limite !== undefined) {
        params.set('limite', String(filtros.limite))
      }
      const q = params.toString()
      const ruta = q === '' ? '/api/cobros-recibidos' : `/api/cobros-recibidos?${q}`
      const r = await api.pedir<{ cobros?: unknown[] | null; cuentas?: unknown[] | null }>('GET', ruta)
      return {
        cobros: (r.cobros ?? []).map(cobroRecibidoDeJSON),
        cuentas: (r.cuentas ?? []).map(estadoCuentaCobrosDeJSON),
      }
    },
    async actualizar(): Promise<void> {
      await api.pedir('POST', '/api/cobros-recibidos/actualizar', {})
    },
    async configurarCuenta(
      id: number,
      d: { verCobros: boolean; sonidoCobros: boolean; pin: string },
    ): Promise<{ cuenta: CuentaCobro; sinCambios: boolean }> {
      const r = await api.pedir<{ cuenta: CuentaCobroJSON; sin_cambios: boolean }>('PUT', `/api/cuentas-cobro/${id}/cobros`, {
        ver_cobros: d.verCobros,
        sonido_cobros: d.sonidoCobros,
        pin: d.pin,
      })
      return {
        cuenta: cuentaDeJSON(r.cuenta),
        sinCambios: Boolean(r.sin_cambios),
      }
    },
  }
}

export type ClienteCobrosRecibidos = ReturnType<typeof crearClienteCobrosRecibidos>

function compararInstante(a: string, b: string): number {
  const ta = Date.parse(a)
  const tb = Date.parse(b)
  if (!Number.isNaN(ta) && !Number.isNaN(tb)) return tb - ta
  return b.localeCompare(a)
}

export function fusionarCobrosRecibidos(
  actuales: ReadonlyArray<CobroRecibido>,
  entrantes: ReadonlyArray<CobroRecibido>,
): CobroRecibido[] {
  const lista: CobroRecibido[] = []
  // Por índice y no recorriendo la lista: los pendientes vienen todos y se acumulan.
  const porId = new Map<number, number>()
  const porOperacion = new Map<string, number>()
  const agregar = (c: CobroRecibido) => {
    const claveOp = `${c.cuentaCobroId}:${c.operacionId}`
    const idx = porId.get(c.id) ?? porOperacion.get(claveOp) ?? lista.length
    lista[idx] = c
    porId.set(c.id, idx)
    porOperacion.set(claveOp, idx)
  }
  for (const c of actuales) agregar(c)
  for (const c of entrantes) agregar(c)
  lista.sort((a, b) => {
    const cmpFecha = compararInstante(a.fechaPago, b.fechaPago)
    if (cmpFecha !== 0) return cmpFecha
    return b.id - a.id
  })
  return lista
}

export function filtrarCobrosPanel(
  cobros: ReadonlyArray<CobroRecibido>,
  cuentaCobroId: number | null,
  limite = 10,
): CobroRecibido[] {
  const filtrados = cuentaCobroId === null ? cobros : cobros.filter((c) => c.cuentaCobroId === cuentaCobroId)
  return filtrados.slice(0, Math.max(0, limite))
}

export function etiquetaVinculoCobro(c: CobroRecibido, numeroVenta: number | null): string | null {
  if (c.pagoId === null) return null
  const venta = numeroVenta === null ? 'una venta' : `la venta ${numeroVenta}`
  // Un cobro unido a una venta ya está resuelto aunque siga «ARevisar» (ADR 0113).
  return `vinculado a ${venta}`
}

export function evaluarAvisoCobrosNuevos(op: {
  entrantes: ReadonlyArray<CobroRecibido>
  cuentas: ReadonlyArray<EstadoCuentaCobros>
  sonidoEvento?: boolean
  modalCobroAbierto: boolean
}): EvaluacionAvisoCobros {
  if (op.entrantes.length === 0) {
    return { sonar: false, resaltarIDs: [] }
  }
  const resaltarIDs = op.entrantes.map((c) => c.id)
  if (op.modalCobroAbierto) {
    return { sonar: false, resaltarIDs }
  }
  let sonar = false
  for (const c of op.entrantes) {
    if (c.pagoId !== null) continue
    const cta = op.cuentas.find((x) => x.cuentaCobroId === c.cuentaCobroId)
    if (op.sonidoEvento !== undefined) {
      if (op.sonidoEvento) {
        sonar = true
        break
      }
    } else if (cta?.sonidoCobros) {
      sonar = true
      break
    }
  }
  return { sonar, resaltarIDs }
}

export function hayCuentaSinConexion(
  cuentas: ReadonlyArray<EstadoCuentaCobros>,
  cuentaCobroId: number | null = null,
): boolean {
  return cuentas.some(
    (c) =>
      c.verCobros &&
      (cuentaCobroId === null || c.cuentaCobroId === cuentaCobroId) &&
      c.estadoConsulta === 'SIN_CONEXION',
  )
}

export function ultimaConsultaVisible(
  cuentas: ReadonlyArray<EstadoCuentaCobros>,
  cuentaCobroId: number | null = null,
): string | null {
  let masReciente: string | null = null
  for (const c of cuentas) {
    if (!c.verCobros) continue
    if (cuentaCobroId !== null && c.cuentaCobroId !== cuentaCobroId) continue
    if (c.ultimaConsultaEn === null) continue
    if (masReciente === null || compararInstante(masReciente, c.ultimaConsultaEn) > 0) {
      masReciente = c.ultimaConsultaEn
    }
  }
  return masReciente
}

export function etiquetaEstadoCobro(estado: EstadoCobroRecibido): string {
  switch (estado) {
    case 'Recibido':
      return 'Recibido'
    case 'ARevisar':
      return 'Para revisar'
    case 'AFacturar':
      return 'Para facturar'
    case 'NoEsVenta':
      return 'No es venta'
  }
}

export function etiquetaTipoCobro(tipo: TipoCobroRecibido): string {
  switch (tipo) {
    case 'TRANSFERENCIA_CVU':
      return 'Transferencia CVU'
    case 'ENVIO_MP':
      return 'Envío MP'
    case 'OTRO_INGRESO':
      return 'Otro ingreso'
  }
}

/**
 * Cobros que piden una decisión de las cuentas con `ver_cobros`: el contador del botón de la caja y del menú. Son los «A revisar» y los
 * «Recibido» sin venta; uno atado a una venta de la caja ya está resuelto, sea cual sea su estado (ADR 0113).
 */
export function contarCobrosPendientes(
  cobros: ReadonlyArray<CobroRecibido>,
  cuentas: ReadonlyArray<EstadoCuentaCobros>,
): number {
  const monitoreadas = new Set(cuentas.filter((c) => c.verCobros).map((c) => c.cuentaCobroId))
  return cobros.filter((c) => monitoreadas.has(c.cuentaCobroId) && c.pagoId === null && (c.estado === 'ARevisar' || c.estado === 'Recibido')).length
}

/**
 * «Nuevos» de la caja (lienzo C-Cobros-recibidos): los que piden una decisión, sin venta, y que todavía no se vieron
 * en la columna de cobros. Son los que llevan la marca «Nuevo» y el número del botón.
 */
export function idsCobrosNuevos(
  cobros: ReadonlyArray<CobroRecibido>,
  cuentas: ReadonlyArray<EstadoCuentaCobros>,
  vistos: ReadonlyArray<number>,
): number[] {
  const monitoreadas = new Set(cuentas.filter((c) => c.verCobros).map((c) => c.cuentaCobroId))
  const ya = new Set(vistos)
  return cobros
    .filter((c) => monitoreadas.has(c.cuentaCobroId) && c.pagoId === null && (c.estado === 'Recibido' || c.estado === 'ARevisar') && !ya.has(c.id))
    .map((c) => c.id)
}

/** Píldora del botón de la caja (lienzo Main: «2 nuevos»). */
export function textoCobrosNuevos(n: number): string {
  return n === 1 ? '1 nuevo' : `${n} nuevos`
}

/**
 * Estado visual del botón «Pagos que no pasaron por la caja» (T-DIS-07, D11): iluminado mientras hay cobros
 * resaltados (los 15 s de RESALTE_MS); después, reposo con la píldora «N nuevos» si quedan pendientes.
 */
export function estadoBotonCobros(_pendientes: number, resaltados: number): 'reposo' | 'iluminado' {
  return resaltados > 0 ? 'iluminado' : 'reposo'
}

/** La parte fiscal de un cobro recibido, como la leen `accionesCobro` y `etiquetaFiscalCobro` (la ventana de la caja y la pantalla). */
export function cobroComoFactura(c: CobroRecibido): CobroConFactura {
  return {
    id: c.id,
    estado: c.estado,
    pagoId: c.pagoId,
    comprobante: c.comprobante ?? null,
    motivoARevisar: c.motivoARevisar ?? null,
    montoCentavos: c.montoCentavos,
  }
}
