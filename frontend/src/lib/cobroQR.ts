// Cobro con QR integrado: cliente HTTP y estado de la espera, sin DOM
// (RF-08, RN-03, RF-77, CP-05, CP-36; decisiones 6, D1 y D6). El backend es la
// fuente de verdad: acá solo se decide qué mostrar. T-PC2-03.
import type { Api } from './api'
import { receptorAJSON, type PagoParcialCobro, type ReceptorCobro } from './cobro'
import type { CuentaCobro } from './cuentasApi'
import { formatearPantalla, miles } from './dinero'
import type { VentaTicket } from './ticket'
import type { MensajeWS } from './ws'
import { fechaDM, horaAR, horaSegundosAR } from './fechaAR'

/** Pago de MP que podría ser la transferencia del cobro. Sin datos del pagador (RN-03). */
export interface CandidataTransferencia {
  id: number
  montoCentavos: number
  creado: string
  e2eFin: string
  /** Nombre corto de quien pagó (ADR 0100): solo en las respuestas HTTP, nunca en /ws. */
  nombrePagador?: string
  /** Ese cobro ya tiene factura: al confirmarlo no sale otra (ADR 0113). */
  facturada?: boolean
}

/** Transferencia del mismo monto que ya cerró otra venta (o un cobro de cuenta, sin número): se ve, no se elige. */
export interface TransferenciaUsada extends CandidataTransferencia {
  ventaNumeroTicket: number | null
}

export type MedioCobro = 'QR' | 'TRANSFERENCIA' | 'POINT'

export interface CobroQR {
  ventaId: number
  numero: number
  estado: string
  cuentaCobroId: number
  montoCentavos: number
  venceEn: string
  /** Cancelado sin saber si el cliente pagó: no es «No se cobró» (RF-08). */
  sinConfirmar?: boolean
  sinConexion: boolean
  mensaje: string
  imprimir: boolean
  /** Mercado Pago respondió, pero ese pago no sirve para este cobro. */
  revisarPago: boolean
  /** Mercado Pago pidió esperar (429): se vuelve a consultar solo en `reintentoEn`. */
  limitado: boolean
  reintentoEn: string | null
  medio: MedioCobro
  /** Solo transferencia: los pagos que coinciden. El cajero elige; nunca se elige solo. */
  candidatas: CandidataTransferencia[]
  usadas?: TransferenciaUsada[]
  /** Solo transferencia: fin de la ventana de búsqueda. */
  ventanaHasta: string | null
  // MP Point (T-PC2-06).
  cuotas: number
  recargoPb: number
  recargoCentavos: number
  requiereAccion: boolean
  cancelacionPendiente: boolean
  /** Rechazado porque Mercado Pago no tomó la orden en esas cuotas: nadie pasó la tarjeta (CU-05). */
  cuotasRechazadas?: boolean
  /** Tramo de un cobro mixto: aprobado, pero la venta sigue abierta por `restanteCentavos`. */
  parcial?: boolean
  restanteCentavos?: number
}

export interface PagoSinCobrar {
  ventaId: number
  numeroTicket: number
  cuentaCobroId: number
  montoCentavos: number
  mensaje: string
}

/** Queda guardado en el backend hasta el «Entendido». */
export interface PagoSinVenta extends PagoSinCobrar {
  intentoId: number
}

/** Cobro con Point pagado en otras cuotas que las elegidas (RF-53, CP-85). Guardado en el backend hasta cerrarlo. */
export interface AvisoCuotas {
  intentoId: number
  ventaId: number
  mensaje: string
  detalle: string
}

export interface PedidoQR {
  cuentaCobroId: number
  montoCentavos: number
  imprimir: boolean | null
  receptor?: ReceptorCobro
  rubrosConfirmados?: number[]
  /** La venta que está en pantalla (N-39): si ya no es la de la caja, el servidor responde `ticket_modificado`. */
  ventaId?: number
  /** El total del ticket que se veía (M6): si ya es otro, también `ticket_modificado`. */
  totalCentavos?: number
}

export interface PedidoPoint {
  cuentaCobroId: number
  montoCentavos: number
  cuotas: number
  recargoPb: number
  imprimir: boolean | null
  receptor?: ReceptorCobro
  rubrosConfirmados?: number[]
  /** La venta que está en pantalla (N-39): si ya no es la de la caja, el servidor responde `ticket_modificado`. */
  ventaId?: number
  /** El total del ticket que se veía (M6): si ya es otro, también `ticket_modificado`. */
  totalCentavos?: number
}

export interface LecturaQR {
  cobro: CobroQR | null
  pagosSinCobrar: PagoSinCobrar[]
  pagosSinVenta: PagoSinVenta[]
  ultimoFallido: CobroQR | null
  avisosCuotas?: AvisoCuotas[]
}

export type BotonQR = 'cancelar' | 'verificar' | 'manual' | 'otro' | 'volver'

export interface EstadoQR {
  cobro: CobroQR | null
  pagados: PagoSinCobrar[]
  sinVenta: PagoSinVenta[]
  avisosCuotas: AvisoCuotas[]
}

/** Lo común de los tres inicios: la venta (N-39), el total que se veía (M6) y lo fiscal. */
function camposFiscales(p: { receptor?: ReceptorCobro; rubrosConfirmados?: number[]; ventaId?: number; totalCentavos?: number }): Objeto {
  return {
    ...(p.ventaId === undefined ? {} : { venta_id: p.ventaId }),
    ...(p.totalCentavos === undefined ? {} : { total_centavos: p.totalCentavos }),
    ...(p.receptor === undefined ? {} : { receptor: receptorAJSON(p.receptor) }),
    ...(p.rubrosConfirmados !== undefined && p.rubrosConfirmados.length > 0 ? { rubros_confirmados: p.rubrosConfirmados } : {}),
  }
}

const RUTA = '/api/caja/ticket/cobro-qr'
const RUTA_TRANSFERENCIA = '/api/caja/ticket/cobro-transferencia'
const RUTA_POINT = '/api/caja/ticket/cobro-point'

type Objeto = Record<string, unknown>

function candidataDeJSON(o: Objeto): CandidataTransferencia {
  return {
    id: Number(o.id),
    montoCentavos: Number(o.monto_centavos),
    creado: String(o.creado),
    e2eFin: String(o.e2e_fin ?? ''),
    ...(typeof o.nombre_pagador === 'string' && o.nombre_pagador !== '' ? { nombrePagador: o.nombre_pagador } : {}),
    ...(typeof o.facturada === 'boolean' ? { facturada: o.facturada } : {}),
  }
}

function usadaDeJSON(o: Objeto): TransferenciaUsada {
  return { ...candidataDeJSON(o), ventaNumeroTicket: typeof o.venta_numero_ticket === 'number' ? o.venta_numero_ticket : null }
}

function cobroDeJSON(o: Objeto): CobroQR {
  const medio: MedioCobro =
    o.medio === 'TRANSFERENCIA' ? 'TRANSFERENCIA' : o.medio === 'POINT' ? 'POINT' : 'QR'
  return {
    ventaId: Number(o.venta_id),
    numero: Number(o.numero),
    // Pasado el plazo, el servidor cancela la orden del Point y la informa «Cancelado» con `vencido`: en pantalla es
    // un vencido, con «Cobrar de nuevo con el Point» (lámina K-Espera-fallas), que arma un intento nuevo.
    estado: medio === 'POINT' && o.estado === 'Cancelado' && o.vencido === true ? 'Vencido' : String(o.estado),
    cuentaCobroId: Number(o.cuenta_cobro_id),
    montoCentavos: Number(o.monto_centavos),
    venceEn: String(o.vence_en),
    ...(o.sin_confirmar === true ? { sinConfirmar: true } : {}),
    sinConexion: o.sin_conexion === true,
    mensaje: String(o.mensaje ?? ''),
    imprimir: o.imprimir === true,
    revisarPago: o.revisar_pago === true,
    limitado: o.limitado === true,
    reintentoEn: typeof o.reintento_en === 'string' ? o.reintento_en : null,
    medio,
    candidatas: Array.isArray(o.candidatas) ? (o.candidatas as Objeto[]).map(candidataDeJSON) : [],
    ...(Array.isArray(o.usadas) && o.usadas.length > 0 ? { usadas: (o.usadas as Objeto[]).map(usadaDeJSON) } : {}),
    ventanaHasta: typeof o.ventana_hasta === 'string' ? o.ventana_hasta : null,
    cuotas: typeof o.cuotas === 'number' && Number.isFinite(o.cuotas) ? o.cuotas : 0,
    recargoPb: typeof o.recargo_pb === 'number' && Number.isFinite(o.recargo_pb) ? o.recargo_pb : 0,
    recargoCentavos:
      typeof o.recargo_centavos === 'number' && Number.isFinite(o.recargo_centavos) ? o.recargo_centavos : 0,
    requiereAccion: o.requiere_accion === true,
    cancelacionPendiente: o.cancelacion_pendiente === true,
    ...(o.cuotas_rechazadas === true ? { cuotasRechazadas: true } : {}),
    parcial: o.parcial === true,
    restanteCentavos:
      typeof o.restante_centavos === 'number' && Number.isSafeInteger(o.restante_centavos) ? o.restante_centavos : 0,
  }
}

function pagadoDeJSON(o: Objeto): PagoSinCobrar {
  return {
    ventaId: Number(o.venta_id),
    numeroTicket: Number(o.numero_ticket),
    cuentaCobroId: Number(o.cuenta_cobro_id),
    montoCentavos: Number(o.monto_centavos),
    mensaje: String(o.mensaje),
  }
}

function sinVentaDeJSON(o: Objeto): PagoSinVenta {
  return { ...pagadoDeJSON(o), intentoId: Number(o.intento_id) }
}

function cuotasDeJSON(o: Objeto): AvisoCuotas {
  return {
    intentoId: Number(o.intento_id),
    ventaId: Number(o.venta_id),
    mensaje: String(o.mensaje),
    detalle: String(o.detalle ?? ''),
  }
}

export function crearClienteCobroQR(api: Api) {
  async function operar(ruta: string, cuerpo?: unknown): Promise<CobroQR> {
    const r = await api.pedir<{ cobro: Objeto }>('POST', ruta, cuerpo)
    return cobroDeJSON(r.cobro)
  }
  return {
    async integrado(): Promise<boolean> {
      const r = await api.pedir<Objeto>('GET', '/api/caja/features')
      return r.mp_integracion_enabled === true
    },
    async pointIntegrado(): Promise<boolean> {
      const r = await api.pedir<Objeto>('GET', '/api/caja/features')
      return (
        r.mp_integracion_enabled === true &&
        Array.isArray(r.terminales) &&
        r.terminales.includes('mp_point')
      )
    },
    async ver(): Promise<LecturaQR> {
      const r = await api.pedir<{
        cobro: Objeto | null
        pagos_sin_cobrar?: Objeto[]
        pagos_sin_venta?: Objeto[]
        ultimo_fallido?: Objeto | null
        avisos_cuotas?: Objeto[]
      }>('GET', RUTA)
      return {
        pagosSinVenta: (r.pagos_sin_venta ?? []).map(sinVentaDeJSON),
        ultimoFallido: r.ultimo_fallido ? cobroDeJSON(r.ultimo_fallido) : null,
        cobro: r.cobro ? cobroDeJSON(r.cobro) : null,
        pagosSinCobrar: (r.pagos_sin_cobrar ?? []).map(pagadoDeJSON),
        avisosCuotas: r.avisos_cuotas?.map(cuotasDeJSON),
      }
    },
    iniciar(p: PedidoQR): Promise<CobroQR> {
      return operar(RUTA, {
        cuenta_cobro_id: p.cuentaCobroId,
        monto_centavos: p.montoCentavos,
        ...(p.imprimir === null ? {} : { imprimir: p.imprimir }),
        ...camposFiscales(p),
      })
    },
    iniciarTransferencia(p: PedidoQR): Promise<CobroQR> {
      return operar(RUTA_TRANSFERENCIA, {
        cuenta_cobro_id: p.cuentaCobroId,
        monto_centavos: p.montoCentavos,
        ...(p.imprimir === null ? {} : { imprimir: p.imprimir }),
        ...camposFiscales(p),
      })
    },
    iniciarCobroPoint(p: PedidoPoint): Promise<CobroQR> {
      return operar(RUTA_POINT, {
        cuenta_cobro_id: p.cuentaCobroId,
        monto_centavos: p.montoCentavos,
        cuotas: p.cuotas,
        recargo_pb: p.recargoPb,
        ...(p.imprimir === null ? {} : { imprimir: p.imprimir }),
        ...camposFiscales(p),
      })
    },
    /** `vistas`: los cobros iguales de los que se dijo «es otra» (RN-03). `pin`: si la transferencia puede ser de otro pago (RN-23). */
    confirmarTransferencia: (pagoId: number, vistas: readonly string[] = [], pin?: string) =>
      operar(`${RUTA_TRANSFERENCIA}/confirmar`, {
        pago_id: pagoId,
        ...(vistas.length === 0 ? {} : { transferencias_vistas: vistas }),
        ...(pin === undefined ? {} : { pin }),
      }),
    verificar: () => operar(`${RUTA}/verificar`),
    cancelar: () => operar(`${RUTA}/cancelar`),
    manual: () => operar(`${RUTA}/manual`),
    async entendido(intentoId: number): Promise<PagoSinVenta[]> {
      const r = await api.pedir<{ pagos_sin_venta?: Objeto[] }>('POST', `${RUTA}/entendido`, { intento_id: intentoId })
      return (r.pagos_sin_venta ?? []).map(sinVentaDeJSON)
    },
  }
}

/** Decisión 6: integrado solo con el flag y una cuenta de MP con caja. */
export function usaQRIntegrado(flag: boolean, c: CuentaCobro): boolean {
  return flag && c.tipo === 'MP' && c.tieneToken === true && c.admiteQr && !!c.mpExternalPosId
}

/** Transferencia integrada: flag y cuenta MP con token que admite transferencia (sin caja). */
export function usaTransferenciaIntegrada(flag: boolean, c: CuentaCobro): boolean {
  return flag && c.tipo === 'MP' && c.tieneToken === true && c.admiteTransferencia === true
}

/** Point integrado: flags MP + mp_point y cuenta MP con token que admite tarjeta y terminal asociada. */
export function usaPointIntegrado(flagMP: boolean, flagPoint: boolean, c: CuentaCobro): boolean {
  return (
    flagMP &&
    flagPoint &&
    c.tipo === 'MP' &&
    c.tieneToken === true &&
    c.admiteTarjeta === true &&
    c.admitePoint !== false &&
    typeof c.terminalId === 'string' &&
    c.terminalId.trim() !== ''
  )
}

/**
 * Lo que falta prender para que la caja cobre sola con una cuenta ya conectada (ADR 0029: conectar no lo prende);
 * null si no falta nada. `cambios` va a la sección `flags` de la configuración.
 */
export function llavesPorPrender(
  valores: Record<string, unknown>,
  c: CuentaCobro,
): { falta: 'todo' | 'point'; cambios: Record<string, unknown> } | null {
  const integracion = valores.mp_integracion_enabled === true
  const terminales = Array.isArray(valores.terminales) ? (valores.terminales as string[]) : ['manual']
  const conPoint = usaPointIntegrado(true, true, c)
  const faltaPoint = conPoint && !terminales.includes('mp_point')
  const faltaTodo = !integracion && (conPoint || usaQRIntegrado(true, c) || usaTransferenciaIntegrada(true, c))
  if (!faltaTodo && !faltaPoint) return null
  return {
    falta: faltaTodo ? 'todo' : 'point',
    cambios: {
      ...(faltaTodo ? { mp_integracion_enabled: true } : {}),
      ...(faltaPoint ? { terminales: [...terminales, 'mp_point'] } : {}),
    },
  }
}

export interface TarjetaCandidata {
  id: number
  monto: string
  hora: string
  coelsa: string
  operacion: string
}


/** Lo que se muestra de cada candidata: nunca el pagador (RN-03). */
/** «11:20» si es de hoy; «23/12 22:10» si es de antes (la ventana llega hasta 12 h atrás, ADR 0113). */
export function diaHoraCandidata(creado: string, ahora: Date = new Date()): string {
  const d = new Date(creado)
  const hora = horaAR(d)
  return fechaDM(d) === fechaDM(ahora) ? hora : `${fechaDM(d)} ${hora}`
}

export function tarjetaDeCandidata(c: CandidataTransferencia): TarjetaCandidata {
  return {
    id: c.id,
    monto: formatearPantalla(c.montoCentavos),
    hora: horaSegundosAR(new Date(c.creado)),
    coelsa: c.e2eFin,
    operacion: String(c.id),
  }
}

/** Fin de la ventana como `HH:MM` de Buenos Aires. */
export function horaVentana(hasta: string): string {
  return horaAR(new Date(hasta))
}

/** ↑/↓ de la espera: acotado a las tarjetas que hay. */
export function moverCandidata(indice: number, tecla: 'ArrowUp' | 'ArrowDown', total: number): number {
  const n = tecla === 'ArrowDown' ? indice + 1 : indice - 1
  return Math.max(0, Math.min(total - 1, n))
}

/** Elegida efectiva: con una sola candidata queda preseleccionada; con 2+ solo la que eligió el cajero. */
export function candidataElegida(ids: number[], elegidaId: number | null): number | null {
  if (elegidaId !== null && ids.includes(elegidaId)) return elegidaId
  return ids.length === 1 ? ids[0] : null
}

export interface TeclaEspera {
  key: string
  repeat: boolean
  alt: boolean
  ctrl: boolean
  meta: boolean
  /** La tecla viene de una ráfaga del lector (RN-15): se ignora. */
  rafaga: boolean
  enviando: boolean
}

export type AccionEspera = { tipo: 'nada' } | { tipo: 'elegir'; id: number } | { tipo: 'confirmar'; id: number }

/** ↑/↓ eligen y Enter confirma la elegida; nunca cierra sola (RN-03, CP-06). */
export function teclaEspera(t: TeclaEspera, ids: number[], elegidaId: number | null): AccionEspera {
  const nada: AccionEspera = { tipo: 'nada' }
  if (t.enviando || t.rafaga || t.repeat || t.alt || t.ctrl || t.meta || ids.length === 0) return nada
  const elegida = candidataElegida(ids, elegidaId)
  if (t.key === 'ArrowUp' || t.key === 'ArrowDown') {
    const idx = elegida === null ? -1 : ids.indexOf(elegida)
    const desde = idx === -1 ? (t.key === 'ArrowDown' ? -1 : ids.length) : idx
    return { tipo: 'elegir', id: ids[moverCandidata(desde, t.key, ids.length)] }
  }
  if (t.key === 'Enter' && elegida !== null) return { tipo: 'confirmar', id: elegida }
  return nada
}

export function ventanaTerminada(c: CobroQR, ahoraMs: number): boolean {
  return c.medio === 'TRANSFERENCIA' && c.ventanaHasta !== null && Date.parse(c.ventanaHasta) <= ahoraMs
}

export function segundosRestantes(venceEn: string, ahoraMs: number): number {
  return Math.max(0, Math.ceil((Date.parse(venceEn) - ahoraMs) / 1000))
}

export function formatoCuenta(segundos: number): string {
  return `${Math.floor(segundos / 60)}:${String(segundos % 60).padStart(2, '0')}`
}

const PENDIENTES: ReadonlySet<string> = new Set(['Creado', 'EsperandoPago', 'Timeout'])

export function botonesDe(c: CobroQR): BotonQR[] {
  if (PENDIENTES.has(c.estado)) {
    if (c.medio === 'TRANSFERENCIA') return ['cancelar', 'verificar', 'manual']
    if (c.medio === 'POINT') {
      return c.sinConexion || c.requiereAccion ? ['cancelar', 'verificar', 'manual'] : ['cancelar', 'verificar']
    }
    if (c.sinConexion) return ['cancelar', 'verificar', 'manual']
    // Con Mercado Pago pidiendo esperar (429) no hay qué revisar: se vuelve a consultar solo (lámina K-Espera-fallas).
    return c.limitado ? ['cancelar'] : ['cancelar', 'verificar']
  }
  return c.estado === 'Vencido' || c.estado === 'Rechazado' ? ['otro', 'volver'] : []
}

/**
 * «Atender a otro mientras llega» (RF-08, propuesta 0128): solo la transferencia por el total del ticket que todavía no
 * apareció. Con una parte cobrada el ticket no va a espera, y con una parte pendiente el aviso no lo reconocería.
 */
export function puedeAtenderAOtro(c: CobroQR | null, restoCentavos: number, pagados: readonly PagoParcialCobro[]): boolean {
  if (c === null || c.medio !== 'TRANSFERENCIA' || !PENDIENTES.has(c.estado)) return false
  return c.candidatas.length === 0 && restoCentavos === 0 && !pagados.some((p) => p.pasadoManual !== true)
}

/**
 * «Retomar y cobrar» (RF-80) va derecho a buscar la transferencia si el ticket sigue valiendo lo que llegó y la cuenta
 * busca sola; si no, se abre el cobro de siempre.
 */
export function buscaDirecto(v: VentaTicket | null, montoCentavos: number, integrado: boolean, cuenta: CuentaCobro | undefined): boolean {
  if (v === null || cuenta === undefined || !usaTransferenciaIntegrada(integrado, cuenta)) return false
  return v.totalFinalCentavos === montoCentavos && !(v.pagosParciales ?? []).some((p) => p.pasadoManual !== true)
}

export function estadoInicialQR(): EstadoQR {
  return { cobro: null, pagados: [], sinVenta: [], avisosCuotas: [] }
}

/** Una respuesta atrasada no pisa un intento más nuevo ni un resultado final. */
function atrasado(actual: CobroQR | null, nuevo: CobroQR): boolean {
  if (actual === null || actual.ventaId !== nuevo.ventaId) return false
  if (nuevo.numero !== actual.numero) return nuevo.numero < actual.numero
  return !PENDIENTES.has(actual.estado) && (PENDIENTES.has(nuevo.estado) || actual.estado === nuevo.estado)
}

export function alRespuesta(e: EstadoQR, cobro: CobroQR): EstadoQR {
  return atrasado(e.cobro, cobro) ? e : { ...e, cobro }
}

export function alLeer(e: EstadoQR, r: LecturaQR): EstadoQR {
  const base = { ...e, pagados: r.pagosSinCobrar, sinVenta: r.pagosSinVenta, avisosCuotas: r.avisosCuotas ?? [] }
  if (r.cobro !== null) return alRespuesta(base, r.cobro)
  const c = e.cobro
  if (c === null) return base
  // El cobro que se veía falló sin que llegara el aviso por /ws.
  const f = r.ultimoFallido
  if (PENDIENTES.has(c.estado) && f !== null && f.ventaId === c.ventaId && f.numero === c.numero) {
    return { ...base, cobro: f }
  }
  return { ...base, cobro: botonesDe(c).includes('volver') ? c : null }
}

/** El aviso de /ws no trae el nombre ni «facturada»: se conservan los de la última respuesta del servidor. */
function conDatosPrevios(nuevo: CobroQR, previo: CobroQR | null): CobroQR {
  if (previo === null || previo.ventaId !== nuevo.ventaId || previo.numero !== nuevo.numero) return nuevo
  return {
    ...nuevo,
    candidatas: nuevo.candidatas.map((c) => {
      const p = previo.candidatas.find((x) => x.id === c.id)
      if (p === undefined) return c
      const nombre = c.nombrePagador ?? p.nombrePagador
      const facturada = c.facturada ?? p.facturada
      return { ...c, ...(nombre === undefined ? {} : { nombrePagador: nombre }), ...(facturada === undefined ? {} : { facturada }) }
    }),
  }
}

export function alMensajeQR(e: EstadoQR, m: MensajeWS): { estado: EstadoQR; aprobado: boolean } {
  const datos = (m.datos ?? {}) as Objeto
  const sin = { estado: e, aprobado: false }
  if (m.tipo === 'cobro_qr') {
    const c = conDatosPrevios(cobroDeJSON(datos), e.cobro)
    const resuelto = c.estado === 'Aprobado' || c.estado === 'Cancelado'
    const pagados = resuelto ? e.pagados.filter((p) => p.ventaId !== c.ventaId) : e.pagados
    const propio = e.cobro !== null && e.cobro.ventaId === c.ventaId && !atrasado(e.cobro, c)
    return {
      estado: { ...e, pagados, cobro: propio ? c : e.cobro },
      aprobado: propio && c.estado === 'Aprobado',
    }
  }
  if (m.tipo === 'cobro_qr_pagado') {
    const p = pagadoDeJSON(datos)
    return { estado: { ...e, pagados: [...e.pagados.filter((x) => x.ventaId !== p.ventaId), p] }, aprobado: false }
  }
  if (m.tipo === 'cobro_qr_sin_venta') {
    const p = sinVentaDeJSON(datos)
    return {
      estado: {
        ...e,
        pagados: e.pagados.filter((x) => x.ventaId !== p.ventaId),
        sinVenta: [...e.sinVenta.filter((x) => x.intentoId !== p.intentoId), p],
      },
      aprobado: false,
    }
  }
  if (m.tipo === 'cobro_point_cuotas') {
    const a = cuotasDeJSON(datos)
    return { estado: { ...e, avisosCuotas: [...e.avisosCuotas.filter((x) => x.intentoId !== a.intentoId), a] }, aprobado: false }
  }
  return sin
}

/** Se cerró el aviso de `intentoId`: `sinVenta` es lo que queda en el servidor. */
export function alEntendido(e: EstadoQR, sinVenta: PagoSinVenta[], intentoId?: number): EstadoQR {
  return { ...e, sinVenta, avisosCuotas: e.avisosCuotas.filter((a) => a.intentoId !== intentoId) }
}

/** Anota en `vistos` los avisos y dice si había alguno sin anotar (para el sonido). */
export function avisosNuevos(e: EstadoQR, vistos: Set<string>): boolean {
  const claves = [
    ...e.pagados.map((p) => `pagado:${p.ventaId}:${p.montoCentavos}`),
    ...e.sinVenta.map((p) => `sinVenta:${p.intentoId}`),
  ]
  const antes = vistos.size
  for (const c of claves) vistos.add(c)
  return vistos.size > antes
}

export function mensajeEspera(c: CobroQR, ahoraMs: number = Date.now()): string {
  if (c.limitado && !c.sinConexion) {
    // El título de la espera ya dice «Mercado Pago pide esperar un momento» (lienzo K-Espera-fallas).
    if (c.reintentoEn === null) return 'Volvemos a revisar enseguida.'
    const s = segundosRestantes(c.reintentoEn, ahoraMs)
    return `Volvemos a revisar en ${s} ${s === 1 ? 'segundo' : 'segundos'}.`
  }
  return c.mensaje || (c.sinConexion && !c.revisarPago ? 'Mercado Pago no responde.' : '')
}

/** En la espera del Point, qué tiene que marcar la terminal (CU-05). */
export function textoCuotasPoint(cuotas: number): string {
  return `Tiene que ser en ${cuotas} ${cuotas === 1 ? 'cuota' : 'cuotas'}`
}

export function textoVentaCobrada(numeroTicket: number | null): string {
  // Como en las láminas: «Venta 1.284 cobrada», sin «#».
  return numeroTicket === null ? 'Venta cobrada' : `Venta ${miles(numeroTicket)} cobrada`
}

/** Un tramo aprobado que deja resto: se vuelve al modal de cobro por el restante (RF-06). */
export function reaperturaParcial(c: CobroQR): { reabrir: boolean; restanteCentavos: number } {
  const resto = c.restanteCentavos ?? 0
  const reabrir = c.estado === 'Aprobado' && c.parcial === true && resto > 0
  return { reabrir, restanteCentavos: reabrir ? resto : 0 }
}

/** Solo un aprobado que no es parcial cierra la venta. */
export function ventaCerrada(c: CobroQR): boolean {
  return c.estado === 'Aprobado' && c.parcial !== true
}

interface TramoLista {
  medio: string
  cuentaCobroId?: number | null
}

/** Índice del primer tramo que va por Mercado Pago (los demás se cierran después), o -1. */
export function primerTramoIntegrado<T extends TramoLista>(tramos: readonly T[], esIntegrado: (t: T) => boolean): number {
  return tramos.findIndex((t) => esIntegrado(t))
}

/** Cabe otro tramo y el medio se puede repetir (efectivo y fiado una sola vez). */
export function puedeSumarMedio(
  medio: string,
  tramos: readonly TramoLista[],
  parciales: readonly { medio?: string; cuentaCobroId?: number | null; montoCentavos?: number; pasadoManual?: boolean }[],
): boolean {
  const ocupados = parciales.filter((p) => p.pasadoManual !== true).length
  if (tramos.length + ocupados >= 5) return false
  if (medio === 'EFECTIVO' || medio === 'FIADO') return !tramos.some((t) => t.medio === medio)
  return true
}
