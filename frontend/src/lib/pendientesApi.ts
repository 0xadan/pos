// Cliente HTTP de la facturación pendiente (contingencia fiscal): listado, receptor, reenviar, descartar y
// destrabar. T-PC3-08. 7.4, RN-19, RN-21. El backend valida todo; el PIN va solo en el cuerpo y nunca se guarda.
// Sin texto de ARCA ni documento fuera de lo que manda el backend para la pantalla del Dueño.
import { ErrorApi, type Api } from './api'
import type { EstadoComprobante } from './comprobantesApi'

export type MotivoComprobante = 'MAS_DE_24H' | 'RECHAZADO' | 'SERIE_TRABADA' | 'ESPERA_ANTERIOR' | 'DETENIDA' | 'VENCIDO' | 'EN_TRAMITE'
export type MotivoEvento = 'SIN_PUNTO_VENTA' | 'ELEGIR_TRANSFERENCIA' | 'ERROR' | 'EN_ESPERA'
export type AccionPendiente = 'reenviar' | 'descartar' | 'destrabar'
export type ResultadoReintento = 'ADELANTADO' | 'EN_CURSO'
export type ResultadoDestrabeTipo = 'FACTURADO' | 'REENCOLADO' | 'LIBERADO'

export interface ReceptorEnmascarado {
  docTipo: number
  docNroEnmascarado: string
  condicionIva: number
}

export interface ReceptorCompleto {
  docTipo: number
  docNro: string
  condicionIva: number
}

export interface RechazoARCA {
  codigo: string
  mensaje: string
}

export interface ComprobantePendiente {
  id: number
  ventaId: number | null
  pagoId: number | null
  cuit: string
  puntoVenta: number
  tipoCbte: number
  numero: number | null
  fechaCbte: string | null
  limiteFecha: string | null
  montoCentavos: number
  estado: EstadoComprobante
  intentos: number
  creado: string
  motivo: MotivoComprobante
  codigo: string | null
  receptor: ReceptorEnmascarado
  rechazo: RechazoARCA[]
  acciones: AccionPendiente[]
  alerta: boolean
  /** T-DIS-06: «Reintentar ahora» disponible (PendienteCAE no vencido con su reintento automático en marcha). */
  reintentable?: boolean
}

/** Cobro de una venta sin factura (BACKEND-PENDIENTE «Fidelidad al lienzo»; hoy el backend no lo manda). */
export interface CobroSinFactura {
  medio?: string
  cuentaNombre?: string
  montoCentavos?: number
}

/** Factura descartada (BACKEND-PENDIENTE «Fidelidad al lienzo»; hoy el backend no la lista). */
export interface DescartadoPendiente extends CobroSinFactura {
  comprobanteId: number
  ventaId: number | null
  creado: string
  descartado: string
  motivo: string
}

export interface EventoPendiente extends CobroSinFactura {
  id: number
  evento: string
  estado: 'PENDIENTE' | 'ERROR'
  motivo: MotivoEvento
  codigo: string | null
  ventaId: number | null
  pagoId: number | null
  intentos: number
  creado: string
  alerta: boolean
}

export interface OmitidoPendiente extends CobroSinFactura {
  eventoId: number
  ventaId: number | null
  pagoId: number | null
  creado: string
  alerta: boolean
}

export interface Pendientes {
  alertas: number
  comprobantes: ComprobantePendiente[]
  eventos: EventoPendiente[]
  omitidos: OmitidoPendiente[]
  descartados?: DescartadoPendiente[]
}

export interface LadoComprobante {
  numero: number
  fechaCbte: string
  montoCentavos: number
  docTipo: number
  docNroEnmascarado: string
}

export interface ConflictoArca {
  arca: LadoComprobante
  propio: LadoComprobante
}

export interface ResultadoDestrabe {
  resultado: ResultadoDestrabeTipo
  comprobante: ComprobantePendiente | null
}

/** 409 conflicto_arca: ARCA tiene otro contenido con ese número; trae los dos lados para compararlos. */
export class ErrorConflictoArca extends ErrorApi {
  readonly conflicto: ConflictoArca
  constructor(base: ErrorApi, conflicto: ConflictoArca) {
    super(base.codigo, base.message, base.estado, { ...base.detalle })
    this.name = 'ErrorConflictoArca'
    this.conflicto = conflicto
  }
}

export interface ClientePendientes {
  listar(): Promise<Pendientes>
  leerReceptor(id: number, pin: string): Promise<ReceptorCompleto>
  /** `motivo`: `guardado: false` si el backend todavía no lo recibe (se reenvía igual). */
  reenviar(id: number, pin: string, receptor: ReceptorCompleto | null, motivo?: string): Promise<{ guardado: boolean }>
  descartar(id: number, pin: string, motivo: string): Promise<void>
  /** `numeroArca`: solo en una `DETENIDA` que ya estaba en ARCA (queda facturada con ese número). */
  destrabar(id: number, pin: string, motivo: string, confirmarConflicto?: boolean, numeroArca?: number): Promise<ResultadoDestrabe>
  /** T-DIS-06: adelanta el reintento automático (sin PIN). EN_CURSO = ya se estaba probando. */
  reintentar?(id: number): Promise<ResultadoReintento>
}

interface LadoJSON {
  numero: number
  fecha_cbte: string
  monto_centavos: number
  doc_tipo: number
  doc_nro_enmascarado: string
}

interface ComprobanteJSON {
  id: number
  venta_id?: number | null
  pago_id?: number | null
  cuit: string
  punto_venta: number
  tipo_cbte: number
  numero?: number | null
  fecha_cbte?: string | null
  limite_fecha?: string | null
  monto_centavos: number
  estado: EstadoComprobante
  intentos: number
  creado: string
  motivo: MotivoComprobante
  codigo?: string | null
  receptor: { doc_tipo: number; doc_nro_enmascarado: string; condicion_iva: number }
  rechazo?: RechazoARCA[] | null
  acciones?: AccionPendiente[] | null
  alerta: boolean
  reintentable?: boolean
}

interface CobroJSON {
  medio?: string
  cuenta_nombre?: string
  monto_centavos?: number
}

interface ListadoJSON {
  alertas: number
  comprobantes?: ComprobanteJSON[] | null
  eventos?: Array<CobroJSON & {
    id: number
    evento: string
    estado: 'PENDIENTE' | 'ERROR'
    motivo: MotivoEvento
    codigo?: string | null
    venta_id?: number | null
    pago_id?: number | null
    intentos: number
    creado: string
    alerta: boolean
  }> | null
  omitidos?: Array<CobroJSON & { evento_id: number; venta_id?: number | null; pago_id?: number | null; creado: string; alerta: boolean }> | null
  descartados?: Array<CobroJSON & { comprobante_id: number; venta_id?: number | null; creado: string; descartado: string; motivo: string }> | null
}

function comprobante(c: ComprobanteJSON): ComprobantePendiente {
  return {
    id: c.id,
    ventaId: c.venta_id ?? null,
    pagoId: c.pago_id ?? null,
    cuit: c.cuit,
    puntoVenta: c.punto_venta,
    tipoCbte: c.tipo_cbte,
    numero: c.numero ?? null,
    fechaCbte: c.fecha_cbte ?? null,
    limiteFecha: c.limite_fecha ?? null,
    montoCentavos: c.monto_centavos,
    estado: c.estado,
    intentos: c.intentos,
    creado: c.creado,
    motivo: c.motivo,
    codigo: c.codigo ?? null,
    receptor: { docTipo: c.receptor.doc_tipo, docNroEnmascarado: c.receptor.doc_nro_enmascarado, condicionIva: c.receptor.condicion_iva },
    rechazo: (c.rechazo ?? []).map((r) => ({ codigo: r.codigo, mensaje: r.mensaje })),
    acciones: c.acciones ?? [],
    alerta: c.alerta,
    ...(c.reintentable !== undefined ? { reintentable: c.reintentable } : {}),
  }
}

function cobro(c: CobroJSON): CobroSinFactura {
  return {
    ...(c.medio !== undefined ? { medio: c.medio } : {}),
    ...(c.cuenta_nombre !== undefined ? { cuentaNombre: c.cuenta_nombre } : {}),
    ...(c.monto_centavos !== undefined ? { montoCentavos: c.monto_centavos } : {}),
  }
}

function lado(l: LadoJSON): LadoComprobante {
  return { numero: l.numero, fechaCbte: l.fecha_cbte, montoCentavos: l.monto_centavos, docTipo: l.doc_tipo, docNroEnmascarado: l.doc_nro_enmascarado }
}

function exigirId(n: number): void {
  if (!Number.isSafeInteger(n) || n <= 0) throw new ErrorApi('datos_invalidos', 'Ese comprobante no es válido.', 0)
}

function conflictoDe(e: ErrorApi): ConflictoArca | null {
  const d = e.detalle
  if (typeof d.arca === 'object' && d.arca !== null && typeof d.propio === 'object' && d.propio !== null) {
    return { arca: lado(d.arca as LadoJSON), propio: lado(d.propio as LadoJSON) }
  }
  return null
}

export function crearClientePendientes(api: Api): ClientePendientes {
  const base = (id: number) => `/api/fiscal/comprobantes/${id}`
  return {
    async listar() {
      const r = await api.pedir<ListadoJSON>('GET', '/api/fiscal/pendientes')
      return {
        alertas: r.alertas,
        comprobantes: (r.comprobantes ?? []).map(comprobante),
        eventos: (r.eventos ?? []).map((e) => ({
          ...cobro(e),
          id: e.id,
          evento: e.evento,
          estado: e.estado,
          motivo: e.motivo,
          codigo: e.codigo ?? null,
          ventaId: e.venta_id ?? null,
          pagoId: e.pago_id ?? null,
          intentos: e.intentos,
          creado: e.creado,
          alerta: e.alerta,
        })),
        omitidos: (r.omitidos ?? []).map((o) => ({
          ...cobro(o),
          eventoId: o.evento_id,
          ventaId: o.venta_id ?? null,
          pagoId: o.pago_id ?? null,
          creado: o.creado,
          alerta: o.alerta,
        })),
        ...(r.descartados
          ? {
              descartados: r.descartados.map((d) => ({
                ...cobro(d),
                comprobanteId: d.comprobante_id,
                ventaId: d.venta_id ?? null,
                creado: d.creado,
                descartado: d.descartado,
                motivo: d.motivo,
              })),
            }
          : {}),
      }
    },
    async leerReceptor(id, pin) {
      exigirId(id)
      const r = await api.pedir<{ doc_tipo: number; doc_nro: string; condicion_iva: number }>('POST', `${base(id)}/receptor`, { pin })
      return { docTipo: r.doc_tipo, docNro: r.doc_nro, condicionIva: r.condicion_iva }
    },
    async reenviar(id, pin, receptor, motivo) {
      exigirId(id)
      const cuerpo = {
        pin,
        receptor: receptor === null ? null : { doc_tipo: receptor.docTipo, doc_nro: receptor.docNro, condicion_iva: receptor.condicionIva },
      }
      const ruta = `${base(id)}/reenviar`
      const texto = motivo?.trim() ?? ''
      if (texto === '') {
        await api.pedir('POST', ruta, cuerpo)
        return { guardado: true }
      }
      try {
        await api.pedir('POST', ruta, { ...cuerpo, motivo: texto })
        return { guardado: true }
      } catch (e) {
        // El backend rechaza campos que no conoce antes de hacer nada: se reenvía sin el motivo.
        if (!(e instanceof ErrorApi && e.codigo === 'datos_invalidos')) throw e
        await api.pedir('POST', ruta, cuerpo)
        return { guardado: false }
      }
    },
    async descartar(id, pin, motivo) {
      exigirId(id)
      await api.pedir('POST', `${base(id)}/descartar`, { pin, motivo: motivo.trim() })
    },
    async reintentar(id) {
      exigirId(id)
      const r = await api.pedir<{ resultado: ResultadoReintento }>('POST', `/api/fiscal/pendientes/${id}/reintentar`, {})
      return r.resultado
    },

    async destrabar(id, pin, motivo, confirmarConflicto, numeroArca) {
      exigirId(id)
      const cuerpo: { pin: string; motivo: string; confirmar_conflicto?: boolean; numero_arca?: number } = { pin, motivo: motivo.trim() }
      if (confirmarConflicto === true) cuerpo.confirmar_conflicto = true
      if (numeroArca !== undefined) cuerpo.numero_arca = numeroArca
      try {
        const r = await api.pedir<{ resultado: ResultadoDestrabeTipo; comprobante?: ComprobanteJSON | null }>('POST', `${base(id)}/destrabar`, cuerpo)
        return { resultado: r.resultado, comprobante: r.comprobante ? comprobante(r.comprobante) : null }
      } catch (e) {
        if (e instanceof ErrorApi && e.codigo === 'conflicto_arca') {
          const c = conflictoDe(e)
          if (c !== null) throw new ErrorConflictoArca(e, c)
        }
        throw e
      }
    },
  }
}
