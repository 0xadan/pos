// Facturación de cobros recibidos sin venta (RF-81, RN-23, RN-21, CP-48 a CP-50).
// Lógica pura y cliente HTTP. El backend decide; acá solo se habilitan botones y textos.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { exigeReceptor } from './cobro'
import type { EstadoComprobante } from './comprobantesApi'
import { formatearPantalla } from './dinero'
import { fallarRespuesta as invalido, validadores } from './respuesta'

const { entero } = validadores()

export type EstadoCobro = 'Recibido' | 'ARevisar' | 'AFacturar' | 'NoEsVenta'
export const MOTIVOS_A_REVISAR = [
  'tope',
  'vencido',
  'tipo',
  'cuenta_apagada',
  'antes_de_activar',
  'vinculado',
  'rubro_no_habilitado',
  'pago_anotado',
  'monto_distinto_venta',
  'cobro_abierto',
  'fiado_facturado',
  'ticket_en_espera',
  'devuelto',
  'no_figura',
  'restaurado',
  'venta_sin_sistema',
] as const
export type MotivoARevisar = (typeof MOTIVOS_A_REVISAR)[number]

/** Cliente al que le falta pagar justo el monto del cobro, con un fiado ya facturado (RN-23.3 f, ADR 0122). */
export interface FiadoPosible {
  clienteId: number
  cliente: string
  montoCentavos: number
  /** true: es todo lo que debe; false: lo que falta de un fiado facturado. */
  saldoCompleto: boolean
}

export interface ComprobanteCobro {
  id: number
  estado: EstadoComprobante
  numero: number | null
  montoCentavos: number
  cobroRecibidoId: number | null
  puntoVenta?: number
}

export interface CobroConFactura {
  id: number
  estado: EstadoCobro
  pagoId: number | null
  comprobante: ComprobanteCobro | null
  motivoARevisar: MotivoARevisar | null
  montoCentavos?: number
  /** Solo con devolución: por cuánto sale la factura. Es lo que se compara con el tope, como en el servidor (ADR 0114). */
  montoAFacturarCentavos?: number
}

export interface CuentaFacturacion {
  facturarAutomatico: boolean
  facturarDesde: string | null
  rubroId: number | null
  pausada: boolean
}

export interface AccionesCobro {
  facturar: boolean
  noEsVenta: boolean
  volverARevisar: boolean
  notaCredito: boolean
  /** Lo que frena a este cobro. Lo que frena a toda la cuenta (sin rubro, sin tope leído) va una vez arriba: `freno`. */
  aviso: string | null
  freno: 'sin_rubro' | 'sin_tope' | null
}

const ESTADOS: readonly EstadoComprobante[] = [
  'PendienteCAE',
  'FacturadaCAE',
  'RechazadaARCA',
  'ConNCParcial',
  'AnuladaConNC',
  'Descartado',
]

export function comprobanteCobroDeJSON(v: unknown): ComprobanteCobro | null {
  if (v === undefined || v === null) return null
  if (typeof v !== 'object' || Array.isArray(v)) invalido()
  const o = v as Record<string, unknown>
  const estado = ESTADOS.find((e) => e === o.estado)
  if (estado === undefined) invalido()
  return {
    ...(typeof o.punto_venta === 'number' ? { puntoVenta: o.punto_venta } : {}),
    id: entero(o.id),
    estado,
    numero: o.numero === undefined || o.numero === null ? null : entero(o.numero),
    montoCentavos: entero(o.monto_centavos),
    cobroRecibidoId: o.cobro_recibido_id === undefined || o.cobro_recibido_id === null ? null : entero(o.cobro_recibido_id),
  }
}

export function motivoARevisarDeJSON(v: unknown): MotivoARevisar | null {
  return MOTIVOS_A_REVISAR.find((m) => m === v) ?? null
}

export function fiadosDeJSON(v: unknown): FiadoPosible[] {
  if (!Array.isArray(v)) return []
  return (v as Array<Record<string, unknown>>).map((f) => ({
    clienteId: entero(f.cliente_id),
    cliente: String(f.cliente ?? ''),
    montoCentavos: entero(f.monto_centavos),
    saldoCompleto: f.saldo_completo === true,
  }))
}

const ETIQUETAS_MOTIVO: Record<MotivoARevisar, string> = {
  tope: 'El monto llega al tope: se factura a mano',
  vencido: 'Pasaron más de 5 días desde el cobro',
  tipo: 'No es una transferencia: se revisa a mano',
  cuenta_apagada: 'La facturación de la cuenta estaba apagada',
  antes_de_activar: 'Llegó antes de activar la facturación',
  vinculado: 'Está vinculado a una venta o a un cobro de deuda',
  rubro_no_habilitado: 'El rubro no está habilitado para este CUIT',
  pago_anotado: 'Puede ser un pago que ya anotaste',
  monto_distinto_venta: 'El monto no es el de la venta',
  cobro_abierto: 'Hay un cobro esperando ese monto en la caja o en la cuenta',
  fiado_facturado: 'Puede ser el pago de un fiado ya facturado',
  ticket_en_espera: 'Coincide con un ticket sin cobrar',
  devuelto: 'Tiene plata devuelta',
  no_figura: 'Mercado Pago no lo muestra: revisalo en la app',
  restaurado: 'Puede haberse facturado antes de recuperar la copia',
  venta_sin_sistema: 'Puede ser de una venta hecha sin sistema',
}

// Un código que el frontend no conoce igual explica algo (RN-23).
export function etiquetaMotivoARevisar(m: MotivoARevisar | string, devueltoCentavos = 0, fiados: readonly FiadoPosible[] = []): string {
  if (m === 'devuelto' && devueltoCentavos > 0) return `Tiene plata devuelta: ${formatearPantalla(devueltoCentavos)}`
  if (m === 'fiado_facturado' && fiados.length > 0) {
    return `${ETIQUETAS_MOTIVO.fiado_facturado} de ${fiados.length === 1 ? fiados[0]?.cliente : `${fiados.length} clientes`}`
  }
  return (ETIQUETAS_MOTIVO as Record<string, string>)[m] ?? 'Hay que revisarlo a mano'
}

export function etiquetaFiscalCobro(cobro: CobroConFactura): string | null {
  const c = cobro.comprobante
  if (c === null) return null
  const fact = c.numero === null ? 'Factura C' : `Factura C N° ${c.numero}`
  switch (c.estado) {
    case 'PendienteCAE':
      return 'Factura en trámite'
    case 'RechazadaARCA':
      return 'Factura rechazada por ARCA'
    case 'Descartado':
      return 'Factura descartada: revisar a mano'
    case 'FacturadaCAE':
      return fact
    case 'ConNCParcial':
      return `${fact} · con nota de crédito parcial`
    case 'AnuladaConNC':
      return `${fact} · anulada con nota de crédito`
  }
}

/** Factura rechazada por ARCA de este cobro: se corrige o se descarta en Facturas pendientes («Resolver»). */
export function hrefResolverFactura(cobro: Pick<CobroConFactura, 'comprobante'>): string | null {
  const c = cobro.comprobante
  return c !== null && c.estado === 'RechazadaARCA' ? `#/facturacion-pendiente/${c.id}` : null
}

/** Un pago ya anotado a mano que puede ser el mismo cobro (409 `pago_anotado`, ADR 0111). Sin datos de quien pagó. */
export interface PagoPosible {
  pagoId: number
  fechaHora: string
  medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA'
  montoCentavos: number
  cuenta: string
  ventaNumeroTicket: number | null
  cobroDeCuenta: boolean
  cliente: string
  factura: { estado: string; numero: number | null; puntoVenta: number } | null
}

/** Un motivo del 409 de «Facturar», con los datos que trae (ADR 0114). */
export interface DudaFacturar {
  motivo: string
  mensaje: string
  devueltoCentavos: number
  /** Por cuánto sale la factura con esa devolución: lo que quedó (lo calcula el backend). */
  aFacturarCentavos: number
  ventaNumeroTicket: number | null
  tickets: { numeroTicket: number; hora: string; totalCentavos: number; enEspera: boolean }[]
  fiados: FiadoPosible[]
}

/** Lo que hay que mirar antes de facturar: lo leído del cobro o lo que trajo el 409. */
export interface DudasCobro {
  dudas: DudaFacturar[]
  candidatos: PagoPosible[]
}

export const dudasDe = (e: unknown): DudaFacturar[] => (e instanceof ErrorApi ? motivosDeJSON(e.detalle.motivos) : [])
export const pagosPosiblesDe = (e: unknown): PagoPosible[] => (e instanceof ErrorApi ? candidatosDeJSON(e.detalle.candidatos) : [])

/**
 * «Facturar igual» con las dudas leídas antes del PIN (U-141). El backend recién ahora le pregunta a Mercado Pago por la
 * devolución: se pide sin confirmar y solo se confirma si no volvió nada que no se haya mostrado. Si no, sale el 409.
 */
export async function facturarConDudasVistas(facturar: (pin: string, confirmar: boolean) => Promise<void>, pin: string, vistas: DudasCobro): Promise<void> {
  try {
    await facturar(pin, false)
  } catch (e) {
    if (!(e instanceof ErrorApi) || e.codigo !== 'pago_anotado' || !nadaNuevo({ dudas: dudasDe(e), candidatos: pagosPosiblesDe(e) }, vistas)) throw e
    await facturar(pin, true)
  }
}

function nadaNuevo(ahora: DudasCobro, vistas: DudasCobro): boolean {
  const incluidas = (a: readonly unknown[], b: readonly unknown[]): boolean => {
    const ya = new Set(b.map((x) => JSON.stringify(x)))
    return a.every((x) => ya.has(JSON.stringify(x)))
  }
  // Un aviso que no dice sus motivos no se da por visto.
  return ahora.dudas.length > 0 && incluidas(ahora.dudas, vistas.dudas) && incluidas(ahora.candidatos, vistas.candidatos)
}

function motivosDeJSON(v: unknown): DudaFacturar[] {
  if (!Array.isArray(v)) return []
  return (v as Array<Record<string, unknown>>).map((m) => ({
    motivo: String(m.motivo ?? ''),
    mensaje: String(m.mensaje ?? ''),
    devueltoCentavos: m.monto_devuelto_centavos === undefined ? 0 : entero(m.monto_devuelto_centavos),
    aFacturarCentavos: m.monto_a_facturar_centavos === undefined ? 0 : entero(m.monto_a_facturar_centavos),
    ventaNumeroTicket: typeof m.venta_numero_ticket === 'number' ? m.venta_numero_ticket : null,
    tickets: (Array.isArray(m.tickets) ? (m.tickets as Array<Record<string, unknown>>) : []).map((t) => ({
      numeroTicket: entero(t.numero_ticket),
      hora: String(t.hora),
      totalCentavos: entero(t.total_centavos),
      enEspera: t.en_espera === true,
    })),
    fiados: fiadosDeJSON(m.fiados),
  }))
}

function candidatosDeJSON(v: unknown): PagoPosible[] {
  if (!Array.isArray(v)) return []
  return (v as Array<Record<string, unknown>>).map((c) => {
    const f = c.factura as Record<string, unknown> | null | undefined
    return {
      pagoId: entero(c.pago_id),
      fechaHora: String(c.fecha_hora),
      medio: c.medio === 'QR' ? 'QR' : c.medio === 'TARJETA' ? 'TARJETA' : 'TRANSFERENCIA',
      montoCentavos: entero(c.monto_centavos),
      cuenta: String(c.cuenta ?? ''),
      ventaNumeroTicket: typeof c.venta_numero_ticket === 'number' ? c.venta_numero_ticket : null,
      cobroDeCuenta: c.cobro_de_cuenta === true,
      cliente: String(c.cliente ?? ''),
      factura: f ? { estado: String(f.estado), numero: typeof f.numero === 'number' ? f.numero : null, puntoVenta: entero(f.punto_venta) } : null,
    }
  })
}

/** Por cuánto sale la factura de un cobro: con plata devuelta, lo que quedó (ADR 0114, D20). */
export const importeAFacturar = (c: { montoCentavos: number; montoAFacturarCentavos?: number }): number => c.montoAFacturarCentavos ?? c.montoCentavos

/** Textos de «¿Facturar $X?»: facturar pide el PIN del Dueño y deshacerlo exige una nota de crédito (RN-21). */
export function confirmacionFacturar(cobro: { montoCentavos: number; montoAFacturarCentavos?: number; cuentaNombre: string }): { titulo: string; texto: string; resto: string; detalle: string; verbo: string } {
  return {
    titulo: `¿Facturar ${formatearPantalla(importeAFacturar(cobro))}?`,
    texto: 'Sale una Factura C a Consumidor Final',
    resto: cobro.montoAFacturarCentavos === undefined ? `por lo que entró en ${cobro.cuentaNombre}.` : `por lo que quedó en ${cobro.cuentaNombre} después de la devolución.`,
    detalle: 'Si te equivocás, para deshacerla hay que hacer una nota de crédito con el PIN del Dueño.',
    verbo: 'Facturar',
  }
}

// Tope de RN-09 (centavos): null = no se conoce; 0 = sin tope.
export function accionesCobro(
  cobro: CobroConFactura,
  cuenta: Pick<CuentaFacturacion, 'rubroId'>,
  topeCentavos: number | null = null,
): AccionesCobro {
  const libre = (cobro.estado === 'Recibido' || cobro.estado === 'ARevisar') && cobro.pagoId === null && cobro.comprobante === null
  const c = cobro.comprobante
  const autorizada = c !== null && (c.estado === 'FacturadaCAE' || c.estado === 'ConNCParcial')
  const delCobro = c !== null && c.cobroRecibidoId === cobro.id
  let aviso: string | null = null
  const aFacturar = cobro.montoAFacturarCentavos ?? cobro.montoCentavos ?? 0
  const sobreTope = topeCentavos !== null && exigeReceptor(aFacturar, topeCentavos)
  const freno = !libre ? null : cuenta.rubroId === null ? 'sin_rubro' : topeCentavos === null ? 'sin_tope' : null
  if (libre && cuenta.rubroId !== null && sobreTope) aviso = 'El monto llega al tope de consumidor final: no se factura desde acá.'
  if (autorizada && !delCobro) aviso = 'La factura es de la venta: la nota de crédito sale por la devolución.'
  return {
    facturar: libre && cuenta.rubroId !== null && topeCentavos !== null && !sobreTope,
    noEsVenta: libre,
    volverARevisar: cobro.estado === 'NoEsVenta',
    notaCredito: autorizada && delCobro,
    aviso,
    freno,
  }
}

export function estadoFacturacionCuenta(c: CuentaFacturacion): 'APAGADA' | 'ACTIVA' | 'PAUSADA' {
  // El backend marca «pausada» a una cuenta con rubro y facturación apagada (rutas.go).
  if (c.pausada) return 'PAUSADA'
  return c.facturarAutomatico ? 'ACTIVA' : 'APAGADA'
}

/** Las llaves «Ver los cobros…» y «Facturarlos solos» de una cuenta. */
export interface LlavesCobros {
  verCobros: boolean
  facturar: boolean
}

/** «Facturarlos solos» exige «Ver los cobros»: sin verlos no se leen (ADR 0047). El backend lo valida igual. */
export const llavesAlVer = (l: LlavesCobros, prender: boolean): LlavesCobros => ({ verCobros: prender, facturar: prender && l.facturar })
export const llavesAlFacturar = (l: LlavesCobros, prender: boolean): LlavesCobros => ({ verCobros: prender || l.verCobros, facturar: prender })

/** Lo que se manda al guardar la facturación de una cuenta. El rubro va aunque la automática esté apagada. */
export const datosFacturacion = (facturar: boolean, rubroId: string): { activo: boolean; rubroId: number | null } => ({
  activo: facturar,
  rubroId: rubroId === '' ? null : Number(rubroId),
})

/** Qué cambia al guardar, comparando con lo guardado: solo se factura lo que entra desde que se prende (RN-23.2). */
export function avisoFacturarSolos(antes: LlavesCobros, ahora: LlavesCobros): { titulo: string; texto: string } | null {
  if (ahora.facturar && !ahora.verCobros) return { titulo: 'Esta cuenta no factura los cobros nuevos.', texto: 'Prendé «Ver los cobros que entran sin venta» o apagá «Facturarlos solos».' }
  if (ahora.facturar === antes.facturar) return null
  if (ahora.facturar) return { titulo: 'Se factura solo lo que entre desde que guardes.', texto: 'Lo anterior lo facturás a mano desde Cobros.' }
  return {
    titulo: 'Esta cuenta deja de facturar sola.',
    texto: `${ahora.verCobros ? '' : 'Sin ver los cobros tampoco se pueden facturar. '}Si la volvés a prender, solo se factura lo que entre desde ese momento; lo anterior, a mano desde Cobros.`,
  }
}

export async function leerTopeConsumidorFinal(api: Api): Promise<number | null> {
  try {
    const r = await api.pedir<{ flags?: { valores?: Record<string, unknown> } }>('GET', '/api/configuracion')
    const t = r?.flags?.valores?.arca_tope_consumidor_final_centavos
    return typeof t === 'number' && Number.isSafeInteger(t) && t >= 0 ? t : null
  } catch {
    return null
  }
}

/** La frase del backend si hace falta el PIN del Dueño; null con cualquier otro error. */
export function pideElPin(e: unknown): string | null {
  return e instanceof ErrorApi && e.codigo === 'pin_requerido' ? e.message : null
}

export function crearClienteCobrosFacturacion(api: Api) {
  return {
    async configurarFacturacion(id: number, d: { activo: boolean; rubroId: number | null; pin: string }): Promise<void> {
      await api.pedir('PUT', `/api/cuentas-cobro/${id}/facturacion`, { activo: d.activo, rubro_id: d.rubroId, pin: d.pin })
    },
    /** Las dudas de un cobro antes de «Facturar»: solo lee, sin PIN (solo el Dueño). */
    async leerDudas(id: number): Promise<DudasCobro> {
      const r = await api.pedir<{ motivos?: unknown; candidatos?: unknown }>('GET', `/api/cobros-recibidos/${id}/dudas`)
      return { dudas: motivosDeJSON(r?.motivos), candidatos: candidatosDeJSON(r?.candidatos) }
    },
    /** PIN del Dueño (`''` si ya está verificado). `confirmar`: «Facturar igual» tras el 409 `pago_anotado`. */
    async facturar(id: number, pin: string, confirmar = false): Promise<void> {
      await api.pedir('POST', `/api/cobros-recibidos/${id}/facturar`, confirmar ? { pin, confirmar: true } : { pin })
    },
    /** El PIN del Dueño solo si el backend lo pidió (`pideElPin`); sin él no lleva cuerpo. */
    async noEsVenta(id: number, pin = ''): Promise<void> {
      await api.pedir('POST', `/api/cobros-recibidos/${id}/no-es-venta`, pin === '' ? undefined : { pin })
    },
    async volverARevisar(id: number): Promise<void> {
      await api.pedir('POST', `/api/cobros-recibidos/${id}/volver-a-revisar`)
    },
    async notaCredito(id: number, d: { montoCentavos?: number; pin: string; motivo?: string }): Promise<void> {
      if (d.montoCentavos !== undefined && !Number.isSafeInteger(d.montoCentavos)) {
        throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      }
      const cuerpo: Record<string, unknown> = { pin: d.pin }
      if (d.montoCentavos !== undefined) cuerpo.monto_centavos = d.montoCentavos
      if (d.motivo?.trim()) cuerpo.motivo = d.motivo.trim()
      await api.pedir('POST', `/api/fiscal/cobros-recibidos/${id}/nota-credito`, cuerpo)
    },
  }
}

export type ClienteCobrosFacturacion = ReturnType<typeof crearClienteCobrosFacturacion>

/** Lo que impide guardar el rubro de la factura de una cuenta: prender la automática sin rubro, o vaciar uno ya guardado. */
export function errorRubroFactura(facturar: boolean, rubroId: string, rubroAntes: string): string | null {
  if (facturar && rubroId === '') return 'Elegí el rubro de facturación antes de activar.'
  if (rubroId === '' && rubroAntes !== '') return 'El rubro de la factura no se puede dejar vacío: elegí uno.'
  return null
}
