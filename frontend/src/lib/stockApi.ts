// Cliente del stock de un producto (RF-19, RN-05). Movimientos (T-NUE-137): GET /api/productos/{id}/stock/movimientos, solo
// Dueño. Ajuste manual (T-PC6-04): POST /api/productos/{id}/stock/ajuste.
// Solo Dueño verificado, sin PIN. `clave_solicitud` (UUID) hace idempotente el pedido: repetirla devuelve el
// primer resultado (200) y con otros datos da 409. Nunca reintenta solo. Respuesta con enteros estrictos.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION, type Api } from './api'
import { MAX_LARGO_MOTIVO, MAX_STOCK_MILESIMAS, TXT_MOTIVO_FALTA, TXT_MOTIVO_LARGO, TXT_STOCK_IGUAL, TXT_STOCK_INVALIDO } from './stock'

export interface PedidoAjusteStock {
  claveSolicitud: string
  stockAnteriorMilesimas: number
  stockNuevoMilesimas: number
  motivo: string
}

export interface AjusteStock {
  movimientoId: number
  productoId: number
  stockAnteriorMilesimas: number
  stockNuevoMilesimas: number
  deltaMilesimas: number
  motivo: string
  createdAt: string
  /** 200 (la clave ya estaba usada con los mismos datos) en vez de 201. */
  repetido: boolean
}

export interface MovimientoStock {
  id: number
  fechaHora: string
  /** VENTA, DEVOLUCION, COMPRA, COMPRA_ANULADA, MERMA, CONSUMO_INTERNO, AJUSTE o STOCK_INICIAL. */
  tipo: string
  /** Con signo: lo que entró o salió. */
  deltaMilesimas: number
  stockNuevoMilesimas: number
  usuario: string
  numeroTicket: number | null
  /** Número de factura del proveedor; null si la compra se cargó sin él. */
  compraNumero: string | null
  proveedor: string | null
  motivo: string | null
}

export interface FiltroMovimientos {
  sinVentas: boolean
  /** Los anteriores a este id («Ver más»). */
  antesDeId?: number
}

export interface PaginaMovimientos {
  nombre: string
  pesable: boolean
  /** El de la ficha; null si hoy no controla stock. */
  stockMilesimas: number | null
  /** Del más nuevo al más viejo. */
  movimientos: MovimientoStock[]
  /** null = no hay más. */
  siguienteAntesDeId: number | null
}

export interface ClienteStock {
  ajustar(productoId: number, p: PedidoAjusteStock): Promise<AjusteStock>
  movimientos(productoId: number, f: FiltroMovimientos): Promise<PaginaMovimientos>
}

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

/** Clave nueva por intento: al repetir tras un `stock_cambio` hay que usar otra. */
export function nuevaClaveSolicitud(): string {
  return crypto.randomUUID()
}

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) throw invalido()
  return v
}

function texto(v: unknown): string {
  if (typeof v !== 'string') throw invalido()
  return v
}

function objeto(v: unknown): Record<string, unknown> {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) throw invalido()
  return v as Record<string, unknown>
}

function mapearMovimiento(v: unknown): MovimientoStock {
  const o = objeto(v)
  const r: MovimientoStock = {
    id: entero(o.id),
    fechaHora: texto(o.fecha_hora),
    tipo: texto(o.tipo),
    deltaMilesimas: entero(o.delta_milesimas),
    stockNuevoMilesimas: entero(o.stock_nuevo_milesimas),
    usuario: texto(o.usuario),
    numeroTicket: o.numero_ticket == null ? null : entero(o.numero_ticket),
    compraNumero: textoONada(o.compra_numero),
    proveedor: textoONada(o.proveedor),
    motivo: textoONada(o.motivo),
  }
  if (r.stockNuevoMilesimas - entero(o.stock_anterior_milesimas) !== r.deltaMilesimas) throw invalido()
  return r
}

function mapear(v: unknown, repetido: boolean): AjusteStock {
  const o = objeto(v)
  const r: AjusteStock = {
    movimientoId: entero(o.movimiento_id),
    productoId: entero(o.producto_id),
    stockAnteriorMilesimas: entero(o.stock_anterior_milesimas),
    stockNuevoMilesimas: entero(o.stock_nuevo_milesimas),
    deltaMilesimas: entero(o.delta_milesimas),
    motivo: texto(o.motivo),
    createdAt: texto(o.created_at),
    repetido,
  }
  if (r.stockNuevoMilesimas - r.stockAnteriorMilesimas !== r.deltaMilesimas) throw invalido()
  return r
}

function textoONada(v: unknown): string | null {
  return v == null || v === '' ? null : texto(v)
}

function exigirPedido(id: number, p: PedidoAjusteStock): void {
  const datos = (): ErrorApi => new ErrorApi('datos_invalidos', TXT_STOCK_INVALIDO, 0)
  if (!Number.isSafeInteger(id) || id <= 0) throw datos()
  if (!UUID.test(p.claveSolicitud)) throw new ErrorApi('datos_invalidos', 'Falta la clave de la solicitud.', 0)
  if (!Number.isSafeInteger(p.stockAnteriorMilesimas) || Math.abs(p.stockAnteriorMilesimas) > MAX_STOCK_MILESIMAS) throw datos()
  if (!Number.isSafeInteger(p.stockNuevoMilesimas) || p.stockNuevoMilesimas < 0 || p.stockNuevoMilesimas > MAX_STOCK_MILESIMAS) throw datos()
  if (p.stockNuevoMilesimas === p.stockAnteriorMilesimas) throw new ErrorApi('datos_invalidos', TXT_STOCK_IGUAL, 0)
  const m = p.motivo.trim()
  if (m === '') throw new ErrorApi('datos_invalidos', TXT_MOTIVO_FALTA, 0)
  if ([...m].length > MAX_LARGO_MOTIVO) throw new ErrorApi('datos_invalidos', TXT_MOTIVO_LARGO, 0)
}

export function crearClienteStock(api: Api): ClienteStock {
  return {
    async ajustar(productoId, p) {
      exigirPedido(productoId, p)
      let estado = 0
      const r = await api.pedir<unknown>(
        'POST',
        `/api/productos/${productoId}/stock/ajuste`,
        {
          clave_solicitud: p.claveSolicitud,
          stock_anterior_milesimas: p.stockAnteriorMilesimas,
          stock_nuevo_milesimas: p.stockNuevoMilesimas,
          motivo: p.motivo.trim(),
        },
        { alEstado: (e) => (estado = e) },
      )
      return mapear(r, estado === 200)
    },
    async movimientos(productoId, f) {
      const q = new URLSearchParams()
      if (f.sinVentas) q.set('sin_ventas', 'true')
      if (f.antesDeId !== undefined) q.set('antes_de_id', String(f.antesDeId))
      const o = objeto(await api.pedir<unknown>('GET', `/api/productos/${productoId}/stock/movimientos${q.size > 0 ? `?${q}` : ''}`))
      if (!Array.isArray(o.movimientos)) throw invalido()
      return {
        nombre: texto(o.nombre),
        pesable: o.tipo === 'PESABLE',
        stockMilesimas: o.stock_milesimas == null ? null : entero(o.stock_milesimas),
        movimientos: o.movimientos.map(mapearMovimiento),
        siguienteAntesDeId: o.siguiente_antes_de_id == null ? null : entero(o.siguiente_antes_de_id),
      }
    },
  }
}

// --- errores por código (textos del contrato de T-PC6-04) ---------------------------------------------------

export type DondeError = 'stock' | 'motivo' | 'aviso'

export interface ErrorAjuste {
  /** Bajo qué campo se muestra; `aviso` = recuadro rojo. */
  donde: DondeError
  texto: string
  /** `stock_cambio`: hay que releer el producto y no reintentar solo; el próximo intento lleva clave nueva. */
  releer: boolean
}

const TXT_DATOS = 'Los datos enviados no son válidos.'
const TEXTOS: Record<string, string> = {
  sin_permiso: 'Esto lo puede hacer solo el Dueño.',
  dueno_sin_verificar: 'Entrá como Dueño con tu PIN para ajustar el stock.',
  no_existe: 'Eso no existe.',
  padre_inactivo: 'El producto está dado de baja.',
  stock_no_controlado: 'Este producto no controla stock. Activá el control primero.',
  stock_cambio: 'El stock cambió mientras lo editabas. Revisalo y probá de nuevo.',
  solicitud_repetida: 'Esa carga ya se hizo con otros datos. Actualizá la pantalla.',
}
const DATOS_STOCK = new Set([TXT_STOCK_INVALIDO, TXT_STOCK_IGUAL])
const DATOS_MOTIVO = new Set([TXT_MOTIVO_FALTA, TXT_MOTIVO_LARGO])

/** Del error del backend al texto y lugar donde se muestra (un caso por código). Nunca tira. */
export function errorAjuste(e: unknown): ErrorAjuste {
  if (!(e instanceof ErrorApi)) return { donde: 'aviso', texto: MENSAJE_GENERICO, releer: false }
  if (e.codigo === 'sin_conexion') return { donde: 'aviso', texto: MENSAJE_SIN_CONEXION, releer: false }
  if (e.codigo === 'datos_invalidos') {
    if (DATOS_STOCK.has(e.message)) return { donde: 'stock', texto: e.message, releer: false }
    if (DATOS_MOTIVO.has(e.message)) return { donde: 'motivo', texto: e.message, releer: false }
    return { donde: 'aviso', texto: e.message === 'Falta la clave de la solicitud.' ? e.message : TXT_DATOS, releer: false }
  }
  const t = Object.prototype.hasOwnProperty.call(TEXTOS, e.codigo) ? TEXTOS[e.codigo] : undefined
  if (t === undefined) return { donde: 'aviso', texto: MENSAJE_GENERICO, releer: false }
  return { donde: 'aviso', texto: t, releer: e.codigo === 'stock_cambio' }
}
