// Cliente HTTP de movimientos y cierres de caja (RF-20, RF-50, RF-69, RN-22,
// RNF-12; ADR 0019). Importes en centavos enteros; respuestas en camelCase.
// El Cierre X no expone esperado, contado ni diferencia (arqueo ciego). Sin
// reintentos en los POST. Plan T-PC1-18, tanda 3.
import { ErrorApi, type Api } from './api'
import { mapearEsperaCuenta, type EsperaCuenta, type EsperaCuentaJSON } from './clientesApi'
import type { RenglonConteo } from './conteoBilletes'
import { validadores } from './respuesta'

const { invalido, objeto, enteroDesde: entero, texto, textoONulo, lista } = validadores({ estado: 0, sinTextoVacio: true })

export type TipoMovimientoCaja = 'RETIRO' | 'INGRESO' | 'PAGO_PROVEEDOR' | 'GASTO'

export interface PedidoMovimiento {
  tipo: 'RETIRO' | 'INGRESO' | 'PAGO_PROVEEDOR'
  montoCentavos: number
  concepto: string | null
  proveedorId: number | null
  /** Clave por envío: repetirla devuelve el primer movimiento (ADR 0019). La pone lib/movimientoPendiente. */
  claveSolicitud: string
}

export interface MovimientoCaja {
  id: number
  tipo: TipoMovimientoCaja
  montoCentavos: number
  concepto: string | null
  proveedorId: number | null
  proveedorNombre: string | null
  fechaHora: string
  /** La clave ya estaba (200): es el primer movimiento y no se registró otro. */
  yaRegistrado?: true
}

export interface VentaPorMedio {
  medio: string
  montoCentavos: number
}

export interface VentaPorCuenta {
  cuentaCobroId: number
  cuentaNombre: string
  montoCentavos: number
}

/** Ventas por medio y cuenta, con cuántas fueron (T-NUE-19). */
export interface VentaDetalle {
  medio: string
  cuentaNombre: string | null
  cantidadVentas: number
  montoCentavos: number
  lotes: string[]
}

export interface LoteTarjetaEsperado {
  cuentaCobroId: number
  cuentaNombre: string
  lote: string
  cantidadPagos: number
  esperadoCentavos: number
}

export interface DeclaracionLote {
  cuentaCobroId: number
  lote: string
  declaradoCentavos: number | null
  conciliado: boolean
}

export interface ConciliacionLote {
  cuentaCobroId: number
  cuentaNombre: string
  lote: string
  cantidadPagos: number
  esperadoCentavos: number
  declaradoCentavos: number | null
  diferenciaCentavos: number | null
  conciliado: boolean
}

/** Cobros de cuenta de un medio y una cuenta anulados en el turno; el monto, en positivo. */
export interface CobrosAnulados {
  medio: string
  /** null: efectivo. */
  cuentaNombre: string | null
  cantidad: number
  montoCentavos: number
}

/** Deudas cobradas en el turno sin efectivo, de un medio y una cuenta. No descuenta las anuladas. */
export interface CobrosDigitales {
  medio: string
  cuentaNombre: string | null
  montoCentavos: number
}

export interface VentasSinSistema {
  cantidad: number
  montoCentavos: number
  porMedio: VentaPorMedio[]
  /** De ventas anteriores al último cierre: esa plata ya se contó (RN-28.9). */
  efectivoYaContadoCentavos: number
}

export interface ResumenTurnoCaja {
  turnoId: number
  apertura: string
  hasta: string
  operador: string
  cantidadVentas: number
  fondoFijoCentavos: number
  ventasPorMedio: VentaPorMedio[]
  ventasPorCuenta?: VentaPorCuenta[]
  lotesTarjeta?: LoteTarjetaEsperado[]
  ventasDetalle?: VentaDetalle[]
  cobrosCcEfectivoCentavos: number
  /** Cobros de cuenta en efectivo anulados en el turno, en positivo: restan (RN-22, ADR 0126). */
  cobrosCcAnuladosEfectivoCentavos?: number
  cobrosCcAnulados?: CobrosAnulados[]
  cobrosCcDigitales?: CobrosDigitales[]
  /** Las ventas hechas en un celular sin sistema que entraron en este turno, ya sumadas en lo demás (RN-28.1). */
  sinSistema?: VentasSinSistema
  ingresosCentavos: number
  retirosCentavos: number
  pagosProveedorCentavos: number
  gastosCentavos: number
  devolucionesEfectivoCentavos: number
  movimientos: MovimientoCaja[]
}

export interface CierreX {
  turnoId: number
  hasta: string
  resumen: ResumenTurnoCaja
}

export interface PreviaZ {
  resumen: ResumenTurnoCaja
  esperadoEfectivoCentavos: number
  contadoEfectivoCentavos: number
  diferenciaCentavos: number
  /** En la previa del Z: los que se van a cancelar al cerrar (T-NUE-20). */
  ticketsEnEspera?: number
  /** Cobros de cuenta que esperan una transferencia, sin confirmar (ADR 0102). */
  esperasCuenta?: EsperaCuenta[]
}

/** Backup de ese Z (T-PC6-14): `estado` LOCAL, PENDIENTE, SUBIDO, NO_SUBIDO, NO_CREADO, SIN_FRASE o SIN_DATO. `frase_ignorada` no se mapea. */
export interface ResultadoBackupZ {
  estado: string
  texto: string
}

export interface ResultadoCierreZ extends PreviaZ {
  backup?: ResultadoBackupZ
  turnoId: number
  cierre: string
  ticketsEnEspera: number
  lotesPendientes?: number
  lotesConDiferencia?: number
  conciliacionesLote?: ConciliacionLote[]
  /** Facturas de cobros recibidos que pidió este cierre (ADR 0114); `aRevisar`: los que apartó. */
  facturasDeCobros?: { pedidas: number; montoCentavos: number; aRevisar: number }
}

export interface CierreListado {
  turnoId: number
  apertura: string
  cierre: string
  diferenciaCentavos: number
  /** T-NUE-18. */
  abiertoPor?: string
  cerradoPor?: string
  contadoEfectivoCentavos?: number
  vendidoCentavos?: number
  cantidadVentas?: number
}

/** Lo que se ve al abrir un turno. `diferenciaCentavos` es null cuando el Cajero mira el cierre de otro (RN-21). */
export interface UltimoCierre {
  cierre: string
  cerradoPor: string
  contadoEfectivoCentavos: number
  diferenciaCentavos: number | null
}

export interface ClienteCaja {
  registrarMovimiento(p: PedidoMovimiento): Promise<MovimientoCaja>
  cierreX(op: { imprimir: boolean; hasta?: string | null }): Promise<CierreX>
  /** `detalle` (N6): billete por billete; tiene que sumar lo contado. */
  /** `anotar` (T-NUE-24): «Declarar», deja auditado lo contado sin cerrar. */
  previaZ(contadoCentavos: number, detalle?: RenglonConteo[], anotar?: boolean): Promise<PreviaZ>
  cerrarZ(
    contadoCentavos: number,
    esperadoVistoCentavos: number,
    conciliacionesLote?: DeclaracionLote[],
    detalle?: RenglonConteo[],
    nota?: string,
    /** Los cobros que la vista previa dijo que se facturaban: solo se piden esas facturas (ADR 0114). */
    cobrosVistos?: number[],
  ): Promise<ResultadoCierreZ>
  /** Efectivo que tendría que haber ahora (T-NUE-21): solo Dueño; cada consulta queda auditada. */
  efectivoEnCajon(pin: string): Promise<number>
  /** Solo sí o no, sin cifras, y solo con el Dueño verificado (RF-20, propuesta 0135). */
  convieneRetiro(): Promise<boolean>
  /** Con un Cajero, solo los que abrió o cerró él. */
  listarCierres(limite?: number): Promise<CierreListado[]>
  /** El último de la caja, sea de quien sea; null si todavía no hubo. */
  ultimoCierre(): Promise<UltimoCierre | null>
  reimprimirCierre(turnoId: number): Promise<void>
}

function idONulo(v: unknown): number | null {
  return v === null ? null : entero(v, 1)
}

const TIPOS: readonly TipoMovimientoCaja[] = ['RETIRO', 'INGRESO', 'PAGO_PROVEEDOR', 'GASTO']

function mapearMovimiento(v: unknown): MovimientoCaja {
  const m = objeto(v)
  if (!TIPOS.includes(m.tipo as TipoMovimientoCaja)) throw invalido()
  return {
    id: entero(m.id, 1),
    tipo: m.tipo as TipoMovimientoCaja,
    montoCentavos: entero(m.monto_centavos, 0),
    concepto: textoONulo(m.concepto),
    proveedorId: idONulo(m.proveedor_id),
    proveedorNombre: textoONulo(m.proveedor_nombre),
    fechaHora: texto(m.fecha_hora),
  }
}

function mapearResumen(v: unknown): ResumenTurnoCaja {
  const r = objeto(v)
  const out: ResumenTurnoCaja = {
    turnoId: entero(r.turno_id, 1),
    apertura: texto(r.apertura),
    hasta: texto(r.hasta),
    operador: texto(r.operador),
    cantidadVentas: entero(r.cantidad_ventas, 0),
    fondoFijoCentavos: entero(r.fondo_fijo_centavos),
    ventasPorMedio: lista(r.ventas_por_medio).map((x) => {
      const o = objeto(x)
      return { medio: texto(o.medio), montoCentavos: entero(o.monto_centavos) }
    }),
    cobrosCcEfectivoCentavos: entero(r.cobros_cc_efectivo_centavos),
    ingresosCentavos: entero(r.ingresos_centavos),
    retirosCentavos: entero(r.retiros_centavos),
    pagosProveedorCentavos: entero(r.pagos_proveedor_centavos),
    gastosCentavos: entero(r.gastos_centavos),
    devolucionesEfectivoCentavos: entero(r.devoluciones_efectivo_centavos),
    movimientos: lista(r.movimientos).map(mapearMovimiento),
  }
  if (r.cobros_cc_anulados_efectivo_centavos !== undefined) out.cobrosCcAnuladosEfectivoCentavos = entero(r.cobros_cc_anulados_efectivo_centavos, 0)
  if (r.cobros_cc_anulados !== undefined) {
    out.cobrosCcAnulados = lista(r.cobros_cc_anulados).map((x) => {
      const o = objeto(x)
      return {
        medio: texto(o.medio),
        cuentaNombre: textoONulo(o.cuenta_nombre ?? null),
        cantidad: entero(o.cantidad, 1),
        montoCentavos: entero(o.monto_centavos, 0),
      }
    })
  }
  if (r.cobros_cc_digitales !== undefined) {
    out.cobrosCcDigitales = lista(r.cobros_cc_digitales).map((x) => {
      const o = objeto(x)
      return { medio: texto(o.medio), cuentaNombre: textoONulo(o.cuenta_nombre ?? null), montoCentavos: entero(o.monto_centavos, 0) }
    })
  }
  if (r.sin_sistema !== undefined && r.sin_sistema !== null) {
    const s = objeto(r.sin_sistema)
    out.sinSistema = {
      cantidad: entero(s.cantidad, 1),
      montoCentavos: entero(s.monto_centavos),
      porMedio: lista(s.por_medio).map((x) => {
        const o = objeto(x)
        return { medio: texto(o.medio), montoCentavos: entero(o.monto_centavos) }
      }),
      efectivoYaContadoCentavos: entero(s.efectivo_ya_contado_centavos, 0),
    }
  }
  if (r.ventas_por_cuenta !== undefined) {
    out.ventasPorCuenta = lista(r.ventas_por_cuenta).map((x) => {
      const o = objeto(x)
      return {
        cuentaCobroId: entero(o.cuenta_cobro_id, 1),
        cuentaNombre: texto(o.cuenta_nombre),
        montoCentavos: entero(o.monto_centavos),
      }
    })
  }
  if (r.lotes_tarjeta !== undefined) {
    out.lotesTarjeta = lista(r.lotes_tarjeta).map((x) => {
      const o = objeto(x)
      return {
        cuentaCobroId: entero(o.cuenta_cobro_id, 1),
        cuentaNombre: texto(o.cuenta_nombre),
        lote: texto(o.lote),
        cantidadPagos: entero(o.cantidad_pagos, 1),
        esperadoCentavos: entero(o.esperado_centavos),
      }
    })
  }
  if (r.ventas_detalle !== undefined) {
    out.ventasDetalle = lista(r.ventas_detalle).map((x) => {
      const o = objeto(x)
      return {
        medio: texto(o.medio),
        cuentaNombre: textoONulo(o.cuenta_nombre ?? null),
        cantidadVentas: entero(o.cantidad_ventas, 0),
        montoCentavos: entero(o.monto_centavos),
        lotes: lista(o.lotes ?? []).map(texto),
      }
    })
  }
  return out
}

function mapearPrevia(v: unknown): PreviaZ {
  const p = objeto(v)
  const out: PreviaZ = {
    resumen: mapearResumen(p.resumen),
    esperadoEfectivoCentavos: entero(p.esperado_efectivo_centavos),
    contadoEfectivoCentavos: entero(p.contado_efectivo_centavos, 0),
    diferenciaCentavos: entero(p.diferencia_centavos),
  }
  if (p.tickets_en_espera !== undefined) out.ticketsEnEspera = entero(p.tickets_en_espera, 0)
  if (p.esperas_cuenta !== undefined) out.esperasCuenta = (lista(p.esperas_cuenta) as EsperaCuentaJSON[]).map(mapearEsperaCuenta)
  return out
}

export function crearClienteCaja(api: Api): ClienteCaja {
  return {
    async registrarMovimiento(p) {
      const concepto = p.concepto === null ? null : p.concepto.trim()
      let estado = 0
      const cuerpo = {
        tipo: p.tipo,
        monto_centavos: p.montoCentavos,
        concepto: concepto === '' ? null : concepto,
        proveedor_id: p.proveedorId,
        clave_solicitud: p.claveSolicitud,
      }
      const r = await api.pedir<unknown>('POST', '/api/caja/movimientos', cuerpo, { alEstado: (e) => (estado = e) })
      const m = mapearMovimiento(r)
      return estado === 200 ? { ...m, yaRegistrado: true } : m
    },

    async cierreX(op) {
      const r = objeto(await api.pedir<unknown>('POST', '/api/caja/turno/cierre-x', { imprimir: op.imprimir, hasta: op.hasta ?? null }))
      // Solo los campos conocidos: aunque el backend mandara un esperado, no se expone.
      return { turnoId: entero(r.turno_id, 1), hasta: texto(r.hasta), resumen: mapearResumen(r.resumen) }
    },

    async previaZ(contadoCentavos, detalle, anotar) {
      const r = await api.pedir<unknown>('POST', '/api/caja/turno/cierre-z/previa', {
        contado_efectivo_centavos: contadoCentavos,
        ...(detalle && detalle.length > 0 ? { detalle } : {}),
        ...(anotar ? { anotar: true } : {}),
      })
      return mapearPrevia(r)
    },

    async cerrarZ(contadoCentavos, esperadoVistoCentavos, conciliacionesLote, detalle, nota, cobrosVistos) {
      const cuerpo: {
        contado_efectivo_centavos: number
        esperado_visto_centavos: number
        conciliaciones_lote?: Array<{
          cuenta_cobro_id: number
          lote: string
          declarado_centavos: number | null
          conciliado: boolean
        }>
        detalle?: RenglonConteo[]
        nota?: string
        cobros_vistos?: number[]
      } = {
        contado_efectivo_centavos: contadoCentavos,
        esperado_visto_centavos: esperadoVistoCentavos,
      }
      if (detalle && detalle.length > 0) cuerpo.detalle = detalle
      if (nota !== undefined && nota.trim() !== '') cuerpo.nota = nota.trim()
      if (cobrosVistos !== undefined) cuerpo.cobros_vistos = cobrosVistos
      if (conciliacionesLote !== undefined) {
        cuerpo.conciliaciones_lote = conciliacionesLote.map((c) => ({
          cuenta_cobro_id: c.cuentaCobroId,
          lote: c.lote,
          declarado_centavos: c.declaradoCentavos,
          conciliado: c.conciliado,
        }))
      }
      const r = objeto(await api.pedir<unknown>('POST', '/api/caja/turno/cierre-z', cuerpo))
      const out: ResultadoCierreZ = {
        turnoId: entero(r.turno_id, 1),
        ...mapearPrevia(r),
        cierre: texto(r.cierre),
        ticketsEnEspera: entero(r.tickets_en_espera, 0),
      }
      if (r.backup !== undefined && r.backup !== null) {
        const b = objeto(r.backup)
        out.backup = { estado: texto(b.estado), texto: texto(b.texto) }
      }
      if (r.facturas_de_cobros !== undefined && r.facturas_de_cobros !== null) {
        const f = objeto(r.facturas_de_cobros)
        out.facturasDeCobros = { pedidas: entero(f.pedidas, 0), montoCentavos: entero(f.monto_centavos, 0), aRevisar: entero(f.a_revisar, 0) }
      }
      if (r.lotes_pendientes !== undefined) out.lotesPendientes = entero(r.lotes_pendientes, 0)
      if (r.lotes_con_diferencia !== undefined) out.lotesConDiferencia = entero(r.lotes_con_diferencia, 0)
      if (r.conciliaciones_lote !== undefined) {
        out.conciliacionesLote = lista(r.conciliaciones_lote).map((x) => {
          const o = objeto(x)
          if (typeof o.conciliado !== 'boolean') throw invalido()
          return {
            cuentaCobroId: entero(o.cuenta_cobro_id, 1),
            cuentaNombre: texto(o.cuenta_nombre),
            lote: texto(o.lote),
            cantidadPagos: entero(o.cantidad_pagos, 1),
            esperadoCentavos: entero(o.esperado_centavos),
            declaradoCentavos: o.declarado_centavos === null ? null : entero(o.declarado_centavos, 0),
            diferenciaCentavos: o.diferencia_centavos === null ? null : entero(o.diferencia_centavos),
            conciliado: o.conciliado,
          }
        })
      }
      return out
    },

    async listarCierres(limite = 10) {
      const r = await api.pedir<unknown>('GET', `/api/caja/cierres?limite=${limite}`)
      return lista(r).map((x) => {
        const c = objeto(x)
        const out: CierreListado = {
          turnoId: entero(c.turno_id, 1),
          apertura: texto(c.apertura),
          cierre: texto(c.cierre),
          diferenciaCentavos: entero(c.diferencia_centavos),
        }
        if (typeof c.abierto_por === 'string' && c.abierto_por !== '') out.abiertoPor = c.abierto_por
        if (typeof c.cerrado_por === 'string' && c.cerrado_por !== '') out.cerradoPor = c.cerrado_por
        if (c.contado_efectivo_centavos !== undefined && c.contado_efectivo_centavos !== null) out.contadoEfectivoCentavos = entero(c.contado_efectivo_centavos)
        if (c.vendido_centavos !== undefined && c.vendido_centavos !== null) out.vendidoCentavos = entero(c.vendido_centavos)
        if (c.cantidad_ventas !== undefined && c.cantidad_ventas !== null) out.cantidadVentas = entero(c.cantidad_ventas, 0)
        return out
      })
    },

    async ultimoCierre() {
      const u = objeto(await api.pedir<unknown>('GET', '/api/caja/ultimo-cierre')).ultimo
      if (u === null || u === undefined) return null
      const c = objeto(u)
      return {
        cierre: texto(c.cierre),
        cerradoPor: texto(c.cerrado_por),
        contadoEfectivoCentavos: entero(c.contado_efectivo_centavos),
        diferenciaCentavos: c.diferencia_centavos === null ? null : entero(c.diferencia_centavos),
      }
    },

    async efectivoEnCajon(pin) {
      const r = objeto(await api.pedir<unknown>('POST', '/api/caja/turno/efectivo-en-cajon', { pin }))
      return entero(r.esperado_efectivo_centavos)
    },

    async convieneRetiro() {
      return objeto(await api.pedir<unknown>('GET', '/api/caja/turno/aviso-retiro')).avisar === true
    },

    async reimprimirCierre(turnoId) {
      if (!Number.isSafeInteger(turnoId) || turnoId <= 0) {
        throw new ErrorApi('datos_invalidos', 'Ese cierre no existe.', 0)
      }
      await api.pedir<unknown>('POST', `/api/caja/cierres/${turnoId}/reimprimir`)
    },
  }
}
