// Retiro, ingreso y pago a proveedor sin movimientos dobles (RF-50, RF-69, RN-22, ADR 0019). La clave del envío y lo
// cargado se guardan antes de mandar y quedan hasta saber el resultado, aunque la ventana se cierre: el próximo envío
// del mismo tipo usa esa clave. Si el anterior había entrado, el backend devuelve ese o avisa que era con otros datos.
import { ErrorApi } from './api'
import type { ClienteCaja, MovimientoCaja, PedidoMovimiento } from './cajaApi'
import { claveNueva, clasificarError, ErrorNoGuardado, type AlmacenPendiente } from './cobroCuentaPendiente'
import { formatearPantalla } from './dinero'
import { fechaHoraAR } from './fecha'

export const PREFIJO_MOVIMIENTO = 'pos.movimiento_pendiente.'

type Tipo = PedidoMovimiento['tipo']

export interface MovimientoPendiente<F> {
  clave: string
  montoCentavos: number
  /** Lo escrito en la ventana, para volver a mostrarlo. */
  formulario: F
}

/** Se mandó y no se supo si se registró: la clave queda guardada. */
export class ErrorMovimientoIncierto extends Error {
  constructor() {
    super('No sabemos si se registró.')
    this.name = 'ErrorMovimientoIncierto'
  }
}

function almacenPorDefecto(): AlmacenPendiente | null {
  try {
    return globalThis.localStorage ?? null
  } catch {
    return null
  }
}

/** El envío de ese tipo que quedó sin resultado; ilegible = no hay. */
export function movimientoPendiente<F>(tipo: Tipo, almacen: AlmacenPendiente | null = almacenPorDefecto()): MovimientoPendiente<F> | null {
  try {
    const p = JSON.parse(almacen?.getItem(PREFIJO_MOVIMIENTO + tipo) ?? 'null') as MovimientoPendiente<F> | null
    if (p === null || typeof p !== 'object') return null
    if (typeof p.clave !== 'string' || !/^[\x21-\x7e]{1,100}$/.test(p.clave)) return null
    if (!Number.isSafeInteger(p.montoCentavos) || typeof p.formulario !== 'object' || p.formulario === null) return null
    return p
  } catch {
    return null
  }
}

/**
 * Manda el movimiento con la clave pendiente de ese tipo o, si no hay, con una nueva. Con respuesta (también un rechazo
 * del backend) la clave se suelta; sin respuesta queda y tira ErrorMovimientoIncierto.
 */
export async function enviarMovimiento<F>(
  caja: Pick<ClienteCaja, 'registrarMovimiento'>,
  pedido: Omit<PedidoMovimiento, 'claveSolicitud'>,
  formulario: F,
  almacen: AlmacenPendiente | null = almacenPorDefecto(),
): Promise<MovimientoCaja> {
  const llave = PREFIJO_MOVIMIENTO + pedido.tipo
  const previo = movimientoPendiente<F>(pedido.tipo, almacen)
  const clave = previo?.clave ?? claveNueva()
  if (almacen === null) throw new ErrorNoGuardado('No se pudo guardar el movimiento. Probá de nuevo.')
  try {
    almacen.setItem(llave, JSON.stringify({ clave, montoCentavos: pedido.montoCentavos, formulario }))
  } catch {
    throw new ErrorNoGuardado('No se pudo guardar el movimiento. Probá de nuevo.')
  }
  try {
    const m = await caja.registrarMovimiento({ ...pedido, claveSolicitud: clave })
    almacen.removeItem(llave)
    return m
  } catch (e) {
    // Sin sesión o sin permiso el pedido no llegó a la caja: del envío anterior, si lo hubo, no dice nada.
    const sinEntrar = e instanceof ErrorApi && (e.estado === 401 || e.estado === 403 || e.estado === 429)
    if (sinEntrar) {
      if (previo === null) almacen.removeItem(llave)
      else almacen.setItem(llave, JSON.stringify(previo))
      throw e
    }
    if (clasificarError(e, previo === null) === 'incierto') throw new ErrorMovimientoIncierto()
    almacen.removeItem(llave)
    throw e
  }
}

const NOMBRES: Record<Tipo, string> = { RETIRO: 'el retiro', INGRESO: 'el ingreso', PAGO_PROVEEDOR: 'el pago' }

/** «No sabemos si se registró el retiro de $50.000. Reintentá: no se registra dos veces.» */
export function textoIncierto(tipo: Tipo, montoCentavos: number): string {
  return `No sabemos si se registró ${NOMBRES[tipo]} de ${formatearPantalla(montoCentavos)}. Reintentá: no se registra dos veces.`
}

/** El pago sin respuesta es de otro proveedor que el elegido ahora: se lo nombra. */
export function textoInciertoDeOtro(proveedor: string, montoCentavos: number): string {
  return `No sabemos si se registró el pago de ${formatearPantalla(montoCentavos)} a ${proveedor}. Para saberlo, volvé a elegir ese proveedor y reintentá.`
}

/** El reintento encontró el movimiento ya registrado: no se anotó otro. */
export function textoYaRegistrado(m: MovimientoCaja): string {
  return `Ya se había registrado: ${formatearPantalla(m.montoCentavos)}, ${fechaHoraAR.format(new Date(m.fechaHora))}. No se registró otra vez.`
}

const ANOTADO: Partial<Record<MovimientoCaja['tipo'], string>> = { RETIRO: 'Retiro', INGRESO: 'Ingreso', PAGO_PROVEEDOR: 'Pago' }

/**
 * Lo que la caja dice al cerrar un retiro, un ingreso o un pago a proveedor (U-053): qué quedó anotado y por cuánto.
 * Sin esto la ventana se cerraba sin decir nada y, si el cajón no abría, no se sabía si había quedado.
 */
export function avisoMovimientoAnotado(m: MovimientoCaja): { titulo: string; texto: string; hecho: true } {
  const a = m.tipo === 'PAGO_PROVEEDOR' && m.proveedorNombre ? ` a ${m.proveedorNombre}` : ''
  return {
    titulo: `${ANOTADO[m.tipo] ?? 'Movimiento'} de ${formatearPantalla(m.montoCentavos)}${a} anotado.`,
    texto: m.yaRegistrado ? 'Ya estaba de antes: no se cargó dos veces.' : '',
    hecho: true,
  }
}
