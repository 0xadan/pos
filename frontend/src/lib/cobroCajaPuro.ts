// Parte pura de los $effect de dedupe del cobro de la caja (RF-08, RF-06, RF-77, RN-03, CP-05; T-DIS-01).
// Sin runas ni DOM: la decisión es dato y el store (stores/cobroCaja.svelte.ts) aplica audio y llamadas.
import type { PedidoCobrar, TramoCobroPedido } from './ticket'
import { botonesDe, reaperturaParcial, ventaCerrada, type CobroQR, type PedidoPoint, type PedidoQR } from './cobroQR'
import type { PagoParcialCobro, ReceptorCobro } from './cobro'
import { facturaPedidaDe, mediosDeLaVenta, type DatosUltimaVenta } from './ultimaVenta'

export { reaperturaParcial }

export type AccionCobro =
  | 'reabrir-parcial'
  | 'recargar-ticket'
  | 'avisar-cobrada'
  | 'cancelado-aviso'
  | 'cancelado-mudo'
  | 'cancelado-sin-confirmar'
  | 'volver-error'
  | 'ninguna'

/** Marca de un cobro: vacía sin cobro; si no `ventaId-numero-estado`. */
export function marcaCobro(c: CobroQR | null): string {
  return c === null ? '' : `${c.ventaId}-${c.numero}-${c.estado}`
}

/** Cada cambio de marca se atiende una vez (viene de la API o de /ws). */
export function crearDedupeMarca(): { cambio(c: CobroQR | null): boolean } {
  let ultima = ''
  return {
    cambio(c) {
      const marca = marcaCobro(c)
      if (marca === ultima) return false
      ultima = marca
      return true
    },
  }
}

/** Qué hacer con un cobro cuya marca cambió (el caso «sin cobro» lo resuelve el store). */
export function accionCobro(c: CobroQR, cerradoPorCajero: string): AccionCobro {
  if (c.estado === 'Aprobado' && !ventaCerrada(c)) {
    return reaperturaParcial(c).reabrir ? 'reabrir-parcial' : 'recargar-ticket'
  }
  if (c.estado === 'Aprobado') return 'avisar-cobrada'
  if (c.estado === 'Cancelado') {
    // Pudo haberse pagado: nunca «No se cobró» (RF-08).
    if (c.sinConfirmar === true) return 'cancelado-sin-confirmar'
    return cerradoPorCajero !== `${c.ventaId}-${c.numero}` ? 'cancelado-aviso' : 'cancelado-mudo'
  }
  if (botonesDe(c).includes('volver')) return 'volver-error'
  return 'ninguna'
}

/** Aviso de «Después de cobrar» de un cobro confirmado por Mercado Pago (RF-55). `v`: el ticket que se cobró, si se conoce. */
export function avisoCobroDigital(
  c: CobroQR,
  v: { numeroTicket: number; totalCentavos: number; conParciales: boolean; parciales?: readonly PagoParcialCobro[] } | null,
  cuenta: string,
): DatosUltimaVenta & { imprimir: boolean | null } {
  const medio = c.medio === 'POINT' ? 'TARJETA' : c.medio
  return {
    numeroTicket: v?.numeroTicket ?? null,
    // En un cobro mixto el aviso lleva el total de la venta, no el del último tramo.
    totalCentavos: v?.conParciales ? v.totalCentavos + c.recargoCentavos : c.montoCentavos,
    vueltoCentavos: 0,
    tuvoEfectivo: false,
    imprimir: c.imprimir,
    // Lo cobrado antes en partes y este último pago: la tarjeta nombra cada medio (F-020).
    medios: mediosDeLaVenta(v?.parciales, [{ medio, montoCentavos: c.montoCentavos }]),
    ...(v?.conParciales
      ? facturaPedidaDe({ id: c.ventaId }, false, mediosDeLaVenta(v.parciales, [{ medio, montoCentavos: c.montoCentavos }]))
      : { digital: { ventaId: c.ventaId, medio, cuenta, automatico: true } }),
  }
}

/**
 * Suena cuando aparece una transferencia candidata nueva (RF-08). La primera vez que se ve un cobro
 * (p. ej. tras F5) las candidatas ya guardadas no suenan (RF-77). `true` = suena.
 */
export function crearCandidatasVistas(): { alVer(c: CobroQR | null): boolean } {
  let vistas: string[] = []
  let cobroVisto = ''
  return {
    alVer(c) {
      if (c === null || c.medio !== 'TRANSFERENCIA') {
        vistas = []
        cobroVisto = ''
        return false
      }
      const claves = c.candidatas.map((k) => `${c.ventaId}-${c.numero}-${k.id}`)
      if (cobroVisto !== `${c.ventaId}-${c.numero}`) {
        cobroVisto = `${c.ventaId}-${c.numero}`
        vistas = claves
        return false
      }
      const nuevas = claves.filter((k) => !vistas.includes(k))
      if (nuevas.length > 0) {
        vistas = [...vistas, ...nuevas]
        return true
      }
      return false
    },
  }
}

/** Suma de los tramos digitales (Transferencia, QR, Tarjeta): la cifra de «Cobro a mano de $X». */
export function montoCobroManual(pagos: readonly TramoCobroPedido[]): number {
  let t = 0
  for (const p of pagos) if (p.medio === 'TRANSFERENCIA' || p.medio === 'QR' || p.medio === 'TARJETA') t += p.montoCentavos
  return t
}

/** Copia del pedido con el PIN (no muta el original). */
export function pedidoConPin(p: PedidoCobrar, pin: string): PedidoCobrar {
  return { ...p, pin }
}

/**
 * «Ya pagó: cargar a mano» terminó sin pago: ¿se abre el cobro a mano con esa cuenta? Una cuenta «solo Point» cobra a
 * mano únicamente mientras Mercado Pago no cerró la orden (Timeout); con la orden cancelada o rechazada, no (RN-14).
 */
export function abreCobroAMano(
  c: Pick<CobroQR, 'medio' | 'estado'>,
  cuenta: { admiteTarjetaManual?: boolean } | undefined,
): boolean {
  return c.medio !== 'POINT' || c.estado === 'Timeout' || cuenta?.admiteTarjetaManual !== false
}

/** Lo que se confirmó en el último pedido de cobro que salió bien: se repite en «Cobrar de nuevo» (F-005). */
export interface UltimoPedidoCobro {
  ventaId: number
  cuentaCobroId: number
  receptor?: ReceptorCobro
  rubrosConfirmados?: number[]
}

/**
 * El pedido de «Cobrar de nuevo» para un cobro que no entró (venció, se rechazó, se canceló): mismo monto y cuenta y,
 * si el pedido anterior era de esa venta y esa cuenta, lo que el cajero ya confirmó (el rubro de «Cobrar igual» y el
 * documento del cliente). Es un intento nuevo: el backend le da clave y referencia nuevas.
 */
export function pedidoDeNuevo(c: CobroQR, ultimo: UltimoPedidoCobro | null): PedidoQR | PedidoPoint {
  const mismo = ultimo !== null && ultimo.ventaId === c.ventaId && ultimo.cuentaCobroId === c.cuentaCobroId
  const confirmado = {
    ...(mismo && ultimo.receptor !== undefined ? { receptor: ultimo.receptor } : {}),
    ...(mismo && ultimo.rubrosConfirmados !== undefined && ultimo.rubrosConfirmados.length > 0 ? { rubrosConfirmados: ultimo.rubrosConfirmados } : {}),
  }
  if (c.medio === 'POINT') {
    return { cuentaCobroId: c.cuentaCobroId, montoCentavos: c.montoCentavos - c.recargoCentavos, cuotas: c.cuotas || 1, recargoPb: c.recargoPb, imprimir: c.imprimir, ...confirmado }
  }
  return { cuentaCobroId: c.cuentaCobroId, montoCentavos: c.montoCentavos, imprimir: c.imprimir, ...confirmado }
}

/** Plazo para el segundo Esc en la espera de una transferencia (decisión D10). */
export const PLAZO_SEGUNDO_ESC_MS = 5000
/** Lo que dice la espera con el primer Esc. */
export const AVISO_SEGUNDO_ESC = 'Si el cliente ya transfirió, esa plata va a entrar sin venta. Apretá Esc otra vez para cancelar la búsqueda.'

export interface EscArmado {
  /** `venta-intento` de la búsqueda que se avisó. */
  clave: string
  /** Hasta cuándo vale el segundo Esc (ms). */
  hasta: number
}

/**
 * `Esc` en la espera de un cobro (U-063, decisión D10 a). En QR y Point cancela de una (ADR 0030, 0034): el backend
 * consulta la orden después de cancelar. La transferencia no tiene orden: si el cliente ya transfirió y se cancela, la
 * plata entra sin venta. Ahí el primer `Esc` avisa y el segundo, dentro del plazo y sobre la misma búsqueda, cancela.
 * El botón «Cancelar» sigue cancelando directo. Con la búsqueda terminada, `Esc` vuelve.
 */
export function escEnEspera(c: CobroQR, armado: EscArmado | null, ahora: number): { accion: 'volver' | 'cancelar' | 'avisar'; armado: EscArmado | null } {
  if (botonesDe(c)[0] !== 'cancelar') return { accion: 'volver', armado: null }
  if (c.medio !== 'TRANSFERENCIA') return { accion: 'cancelar', armado: null }
  const clave = `${c.ventaId}-${c.numero}`
  if (armado !== null && armado.clave === clave && ahora <= armado.hasta) return { accion: 'cancelar', armado: null }
  return { accion: 'avisar', armado: { clave, hasta: ahora + PLAZO_SEGUNDO_ESC_MS } }
}

const CLAVE_ULTIMO_PEDIDO = 'pos.cobro.ultimo'

/** Lo confirmado del último pedido, sin el receptor: el documento del cliente no sale de la memoria (N-36). */
export function guardarUltimoPedido({ ventaId, cuentaCobroId, rubrosConfirmados }: UltimoPedidoCobro): void {
  try {
    sessionStorage.setItem(CLAVE_ULTIMO_PEDIDO, JSON.stringify({ ventaId, cuentaCobroId, rubrosConfirmados }))
  } catch {
    // Sin almacenamiento queda lo de la memoria.
  }
}

export function leerUltimoPedido(): UltimoPedidoCobro | null {
  try {
    const v = JSON.parse(sessionStorage.getItem(CLAVE_ULTIMO_PEDIDO) ?? 'null') as Partial<UltimoPedidoCobro> | null
    if (v === null || !Number.isSafeInteger(v.ventaId) || !Number.isSafeInteger(v.cuentaCobroId)) return null
    const rubros = Array.isArray(v.rubrosConfirmados) && v.rubrosConfirmados.every((r) => Number.isSafeInteger(r)) ? v.rubrosConfirmados : undefined
    return { ventaId: v.ventaId as number, cuentaCobroId: v.cuentaCobroId as number, ...(rubros === undefined ? {} : { rubrosConfirmados: rubros }) }
  } catch {
    return null
  }
}
