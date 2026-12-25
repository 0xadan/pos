// Parte pura de los $effect de dedupe del cobro de la caja (RF-08, RF-06, RF-77, RN-03, CP-05; T-DIS-01).
// Sin runas ni DOM: la decisión es dato y el store (stores/cobroCaja.svelte.ts) aplica audio y llamadas.
import { ErrorApi } from './api'
import type { PedidoCobrar, TramoCobroPedido } from './ticket'
import { botonesDe, reaperturaParcial, ventaCerrada, type CobroQR } from './cobroQR'
import type { DatosUltimaVenta } from './ultimaVenta'

export { reaperturaParcial }

export type AccionCobro =
  | 'reabrir-parcial'
  | 'recargar-ticket'
  | 'avisar-cobrada'
  | 'cancelado-aviso'
  | 'cancelado-mudo'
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
    return cerradoPorCajero !== `${c.ventaId}-${c.numero}` ? 'cancelado-aviso' : 'cancelado-mudo'
  }
  if (botonesDe(c).includes('volver')) return 'volver-error'
  return 'ninguna'
}

/** Aviso de «Después de cobrar» de un cobro confirmado por Mercado Pago (RF-55). `v`: el ticket que se cobró, si se conoce. */
export function avisoCobroDigital(
  c: CobroQR,
  v: { numeroTicket: number; totalCentavos: number; conParciales: boolean } | null,
  cuenta: string,
): DatosUltimaVenta & { imprimir: boolean | null } {
  return {
    numeroTicket: v?.numeroTicket ?? null,
    // En un cobro mixto el aviso lleva el total de la venta, no el del último tramo.
    totalCentavos: v?.conParciales ? v.totalCentavos + c.recargoCentavos : c.montoCentavos,
    vueltoCentavos: 0,
    tuvoEfectivo: false,
    imprimir: c.imprimir,
    ...(v?.conParciales ? {} : { digital: { ventaId: c.ventaId, medio: c.medio === 'POINT' ? 'TARJETA' : c.medio, cuenta, automatico: true } }),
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

/** 409 `pin_requerido` del cobro: la caja abre la ventanita y reenvía el mismo pedido con `pin` (RF-77, RN-21). */
export function esCobroManualSinPin(e: unknown): boolean {
  return e instanceof ErrorApi && e.estado === 409 && e.codigo === 'pin_requerido'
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
