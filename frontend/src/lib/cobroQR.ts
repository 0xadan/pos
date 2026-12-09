// Cobro con QR integrado: cliente HTTP y estado de la espera, sin DOM
// (RF-08, RN-03, RF-77, CP-05, CP-36; decisiones 6, D1 y D6). El backend es la
// fuente de verdad: acá solo se decide qué mostrar. T-PC2-03.
import type { Api } from './api'
import type { CuentaCobro } from './cuentasApi'
import type { MensajeWS } from './ws'

export interface CobroQR {
  ventaId: number
  numero: number
  estado: string
  cuentaCobroId: number
  montoCentavos: number
  venceEn: string
  sinConexion: boolean
  mensaje: string
  imprimir: boolean
  /** Mercado Pago respondió, pero ese pago no sirve para este cobro. */
  revisarPago: boolean
  /** Mercado Pago pidió esperar (429): se vuelve a consultar solo en `reintentoEn`. */
  limitado: boolean
  reintentoEn: string | null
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

export interface PedidoQR {
  cuentaCobroId: number
  montoCentavos: number
  imprimir: boolean | null
}

export interface LecturaQR {
  cobro: CobroQR | null
  pagosSinCobrar: PagoSinCobrar[]
  pagosSinVenta: PagoSinVenta[]
  ultimoFallido: CobroQR | null
}

export type BotonQR = 'cancelar' | 'verificar' | 'manual' | 'otro' | 'volver'

export interface EstadoQR {
  cobro: CobroQR | null
  pagados: PagoSinCobrar[]
  sinVenta: PagoSinVenta[]
}

const RUTA = '/api/caja/ticket/cobro-qr'

type Objeto = Record<string, unknown>

function cobroDeJSON(o: Objeto): CobroQR {
  return {
    ventaId: Number(o.venta_id),
    numero: Number(o.numero),
    estado: String(o.estado),
    cuentaCobroId: Number(o.cuenta_cobro_id),
    montoCentavos: Number(o.monto_centavos),
    venceEn: String(o.vence_en),
    sinConexion: o.sin_conexion === true,
    mensaje: String(o.mensaje ?? ''),
    imprimir: o.imprimir === true,
    revisarPago: o.revisar_pago === true,
    limitado: o.limitado === true,
    reintentoEn: typeof o.reintento_en === 'string' ? o.reintento_en : null,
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
    async ver(): Promise<LecturaQR> {
      const r = await api.pedir<{
        cobro: Objeto | null
        pagos_sin_cobrar?: Objeto[]
        pagos_sin_venta?: Objeto[]
        ultimo_fallido?: Objeto | null
      }>('GET', RUTA)
      return {
        pagosSinVenta: (r.pagos_sin_venta ?? []).map(sinVentaDeJSON),
        ultimoFallido: r.ultimo_fallido ? cobroDeJSON(r.ultimo_fallido) : null,
        cobro: r.cobro ? cobroDeJSON(r.cobro) : null,
        pagosSinCobrar: (r.pagos_sin_cobrar ?? []).map(pagadoDeJSON),
      }
    },
    iniciar(p: PedidoQR): Promise<CobroQR> {
      return operar(RUTA, {
        cuenta_cobro_id: p.cuentaCobroId,
        monto_centavos: p.montoCentavos,
        ...(p.imprimir === null ? {} : { imprimir: p.imprimir }),
      })
    },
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

export function segundosRestantes(venceEn: string, ahoraMs: number): number {
  return Math.max(0, Math.ceil((Date.parse(venceEn) - ahoraMs) / 1000))
}

export function formatoCuenta(segundos: number): string {
  return `${Math.floor(segundos / 60)}:${String(segundos % 60).padStart(2, '0')}`
}

const PENDIENTES: ReadonlySet<string> = new Set(['Creado', 'EsperandoPago', 'Timeout'])

export function botonesDe(c: CobroQR): BotonQR[] {
  if (PENDIENTES.has(c.estado)) {
    return c.sinConexion ? ['cancelar', 'verificar', 'manual'] : ['cancelar', 'verificar']
  }
  return c.estado === 'Vencido' || c.estado === 'Rechazado' ? ['otro', 'volver'] : []
}

export function estadoInicialQR(): EstadoQR {
  return { cobro: null, pagados: [], sinVenta: [] }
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
  const base = { ...e, pagados: r.pagosSinCobrar, sinVenta: r.pagosSinVenta }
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

export function alMensajeQR(e: EstadoQR, m: MensajeWS): { estado: EstadoQR; aprobado: boolean } {
  const datos = (m.datos ?? {}) as Objeto
  const sin = { estado: e, aprobado: false }
  if (m.tipo === 'cobro_qr') {
    const c = cobroDeJSON(datos)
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
  return sin
}

export function alEntendido(e: EstadoQR, sinVenta: PagoSinVenta[]): EstadoQR {
  return { ...e, sinVenta }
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
    if (c.reintentoEn === null) return 'Mercado Pago pide esperar. Volvemos a consultar enseguida.'
    return `Mercado Pago pide esperar. Volvemos a consultar en ${segundosRestantes(c.reintentoEn, ahoraMs)} s.`
  }
  return c.mensaje || (c.sinConexion && !c.revisarPago ? 'Mercado Pago no responde.' : '')
}

export function textoVentaCobrada(numeroTicket: number | null): string {
  return numeroTicket === null ? 'Venta cobrada' : `Venta #${numeroTicket} cobrada`
}
