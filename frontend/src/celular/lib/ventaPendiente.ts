// RF-23, riesgo R3: un cobro del que no se sabe el resultado. Antes de pedirlo se guardan venta_id, total y medio
// (nunca el PIN); mientras haya algo guardado no sale otro cobro, solo se consulta el estado de esa venta.
import { ErrorApi } from '../../lib/api'
import type { ApiCelular } from './apiCelular'

export const CLAVE_VENTA_PENDIENTE = 'pos.celular.venta_pendiente'
export const ESPERA_COBRAR_MS = 15_000
export const SIN_GUARDAR = 'Este celular no puede guardar el cobro. Cobralo en la PC.'

export type Medio = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'FIADO'

export interface DatosVenta {
  ventaId: number
  totalCentavos: number
  medio: Medio
}

export type Resultado =
  | { paso: 'respondio'; respuesta: unknown }
  | { paso: 'hecha'; ventaId: number; numeroTicket: number; totalCentavos: number; vueltoCentavos: number; medio: Medio }
  | { paso: 'esperando'; medio: Medio }
  | { paso: 'cobrar_de_nuevo'; ventaId: number; totalCentavos: number }
  | { paso: 'cancelada' }
  | { paso: 'no_encontrada' }
  | { paso: 'no_se_sabe' }

interface EstadoVenta {
  venta_id: number
  numero_ticket: number
  estado: string
  total_centavos: number
  vuelto_centavos: number
  medio: string
}

/** El servidor rechazó antes de cobrar: no hace falta consultar. */
const SIN_CONSULTAR = new Set(['pin_requerido', 'pin_incorrecto', 'pin_formato', 'pin_bloqueado'])
/** Una venta devuelta después también se cobró. */
export const COBRADA = new Set(['Confirmada', 'DevueltaParcial', 'Anulada'])

/** No se sabe si el pedido entró. */
const sinRespuesta = (e: unknown): boolean => !(e instanceof ErrorApi) || e.codigo === 'sin_conexion' || e.codigo === 'error_interno' || e.estado >= 500

type Almacen = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>

export function crearVentaPendiente(op: { api: Pick<ApiCelular, 'pedir'>; almacen: Almacen }) {
  // También en memoria: con el almacenamiento bloqueado no se puede olvidar lo pendiente mientras viva la app.
  let actual = leer()
  let enCurso: Promise<Resultado> | null = null

  function leer(): DatosVenta | null {
    try {
      const v = JSON.parse(op.almacen.getItem(CLAVE_VENTA_PENDIENTE) ?? 'null') as Partial<DatosVenta> | null
      if (v === null || !Number.isSafeInteger(v.ventaId) || !Number.isSafeInteger(v.totalCentavos)) return null
      return { ventaId: v.ventaId!, totalCentavos: v.totalCentavos!, medio: v.medio ?? 'EFECTIVO' }
    } catch {
      return null
    }
  }

  /** Antes de pedir un cobro: si no se puede guardar, falla y no queda nada en memoria. */
  function guardar(v: DatosVenta): void {
    const datos: DatosVenta = { ventaId: v.ventaId, totalCentavos: v.totalCentavos, medio: v.medio }
    op.almacen.setItem(CLAVE_VENTA_PENDIENTE, JSON.stringify(datos))
    actual = datos
  }

  /** Un cobro que ya está en la caja: aunque no se pueda guardar, se sigue. */
  function recordar(v: DatosVenta): void {
    try {
      guardar(v)
    } catch {
      actual = { ventaId: v.ventaId, totalCentavos: v.totalCentavos, medio: v.medio }
    }
  }

  function olvidar(): void {
    actual = null
    op.almacen.removeItem(CLAVE_VENTA_PENDIENTE)
  }

  async function consultar(v: DatosVenta): Promise<Resultado> {
    let r: EstadoVenta
    try {
      r = await op.api.pedir<EstadoVenta>('GET', `/api/celular/ventas/${v.ventaId}`)
    } catch (e) {
      // Un 404 sin el error de la venta (ruta que falta) no dice nada sobre la venta.
      if (e instanceof ErrorApi && e.estado === 404 && e.codigo !== 'error_interno') {
        olvidar()
        return { paso: 'no_encontrada' }
      }
      return { paso: 'no_se_sabe' }
    }
    if (r?.venta_id !== v.ventaId) return { paso: 'no_se_sabe' }
    if (COBRADA.has(r.estado)) {
      olvidar()
      return {
        paso: 'hecha',
        ventaId: r.venta_id,
        numeroTicket: r.numero_ticket,
        totalCentavos: r.total_centavos,
        vueltoCentavos: r.vuelto_centavos,
        medio: (r.medio || v.medio) as Medio,
      }
    }
    if (r.estado === 'EsperandoPago') return { paso: 'esperando', medio: v.medio }
    if (r.estado === 'EnCurso') {
      olvidar()
      return { paso: 'cobrar_de_nuevo', ventaId: v.ventaId, totalCentavos: v.totalCentavos }
    }
    if (r.estado === 'Cancelada') {
      olvidar()
      return { paso: 'cancelada' }
    }
    return { paso: 'no_se_sabe' }
  }

  async function enviar(venta: DatosVenta, pedido: { ruta: string; cuerpo: object }): Promise<Resultado> {
    // Si no se puede guardar, no sale nada.
    try {
      guardar(venta)
    } catch {
      throw new ErrorApi('sin_guardar', SIN_GUARDAR, 0)
    }
    let respuesta: unknown
    try {
      const cuerpo = { ...pedido.cuerpo, venta_id: venta.ventaId, total_centavos: venta.totalCentavos }
      respuesta = await op.api.pedir('POST', pedido.ruta, cuerpo, { esperaMs: ESPERA_COBRAR_MS })
    } catch (e) {
      if (e instanceof ErrorApi && SIN_CONSULTAR.has(e.codigo)) {
        olvidar()
        throw e
      }
      const r = await consultar(venta)
      // Un rechazo con motivo y la venta sin cobrar: se muestra el motivo.
      if (r.paso === 'cobrar_de_nuevo' && !sinRespuesta(e)) throw e
      return r
    }
    // Un cobro con QR o transferencia recién empieza: sigue pendiente.
    if (!(typeof respuesta === 'object' && respuesta !== null && 'cobro' in respuesta)) olvidar()
    return { paso: 'respondio', respuesta }
  }

  /** Uno a la vez: con un pedido en vuelo, consultar la venta podría dar por no cobrado lo que está por cobrarse. */
  function deAUno(hacer: () => Promise<Resultado>): Promise<Resultado> {
    enCurso ??= hacer().finally(() => (enCurso = null))
    return enCurso
  }

  return {
    cobrar(venta: DatosVenta, pedido: { ruta: string; cuerpo: object }): Promise<Resultado> {
      const pendiente = actual
      return deAUno(() => (pendiente === null ? enviar(venta, pedido) : consultar(pendiente)))
    },
    async comprobar(): Promise<Resultado | null> {
      if (enCurso !== null) return enCurso
      const pendiente = actual
      return pendiente === null ? null : deAUno(() => consultar(pendiente))
    },
    /** Un cobro en espera que este celular encontró abierto sin tenerlo anotado. */
    recordar,
    /** La venta se canceló o la pantalla ya supo cómo terminó. */
    olvidar,
    pendiente: (): DatosVenta | null => actual,
  }
}

export type VentaPendiente = ReturnType<typeof crearVentaPendiente>
