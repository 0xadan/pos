// Nota de Crédito sin repetir (RF-33, RN-21, ADR 0044; auditoría 2026-12-26, B-002/F-002). Puro salvo el almacenamiento,
// que se inyecta. Antes de pedir una Nota de Crédito se guarda el pedido exacto de esa factura, SIN PIN, con su clave.
// Si la respuesta se pierde (corte, recarga de la página, ventana cerrada), al volver a pedir lo mismo va la misma
// clave y el backend devuelve la primera en vez de hacer otra.
import { ErrorApi } from './api'
import { esErrorDePin } from './ventanaPin'

export const PREFIJO_NC_PENDIENTE = 'pos.nc_pendiente.'
/** Pasado un día la nota, si salió, ya se ve en la venta: el pendiente deja de valer. */
export const VIGENCIA_NC_PENDIENTE_MS = 24 * 60 * 60 * 1000

export interface AlmacenNc {
  getItem(k: string): string | null
  setItem(k: string, v: string): void
  removeItem(k: string): void
}

/** Lo que viajó en el pedido (sin PIN). `montoCentavos` null = «Todo lo que queda» sin importe. */
export interface DatosNc {
  montoCentavos: number | null
  motivo: string
}

export interface NcPendiente extends DatosNc {
  clave: string
  /** ISO 8601 UTC del primer envío con esta clave. */
  creadoEn: string
}

const RE_CLAVE = /^[\x21-\x7e]{1,100}$/

function almacenPorDefecto(): AlmacenNc | null {
  try {
    return globalThis.localStorage ?? null
  } catch {
    return null
  }
}

const llave = (facturaId: number): string => PREFIJO_NC_PENDIENTE + String(facturaId)

function valido(x: unknown): x is NcPendiente {
  if (typeof x !== 'object' || x === null || Array.isArray(x)) return false
  const p = x as Record<string, unknown>
  return (
    typeof p.clave === 'string' &&
    RE_CLAVE.test(p.clave) &&
    (p.montoCentavos === null || (typeof p.montoCentavos === 'number' && Number.isSafeInteger(p.montoCentavos) && p.montoCentavos > 0)) &&
    typeof p.motivo === 'string' &&
    typeof p.creadoEn === 'string' &&
    !Number.isNaN(Date.parse(p.creadoEn))
  )
}

/** El pedido guardado de esa factura que sigue sin respuesta; null si no hay, venció o está roto (y lo borra). */
export function leerNcPendiente(facturaId: number, ahora: Date, almacen: AlmacenNc | null = almacenPorDefecto()): NcPendiente | null {
  if (almacen === null) return null
  try {
    const crudo = almacen.getItem(llave(facturaId))
    if (crudo === null) return null
    let p: unknown = null
    try {
      p = JSON.parse(crudo)
    } catch {
      p = null
    }
    if (!valido(p) || ahora.getTime() - Date.parse(p.creadoEn) > VIGENCIA_NC_PENDIENTE_MS) {
      almacen.removeItem(llave(facturaId))
      return null
    }
    return { clave: p.clave, montoCentavos: p.montoCentavos, motivo: p.motivo, creadoEn: p.creadoEn }
  } catch {
    return null
  }
}

/** Guarda el pedido antes de enviarlo. Si no se puede guardar no frena: la clave sigue viva mientras la ventana esté abierta. */
export function guardarNcPendiente(
  facturaId: number,
  p: DatosNc & { clave: string },
  ahora: Date,
  almacen: AlmacenNc | null = almacenPorDefecto(),
): void {
  if (almacen === null) return
  try {
    const previa = leerNcPendiente(facturaId, ahora, almacen)
    const creadoEn = previa !== null && previa.clave === p.clave ? previa.creadoEn : ahora.toISOString()
    almacen.setItem(llave(facturaId), JSON.stringify({ clave: p.clave, montoCentavos: p.montoCentavos, motivo: p.motivo, creadoEn }))
  } catch {
    // sin almacenamiento: nada que hacer
  }
}

export function borrarNcPendiente(facturaId: number, almacen: AlmacenNc | null = almacenPorDefecto()): void {
  try {
    almacen?.removeItem(llave(facturaId))
  } catch {
    // sin almacenamiento: nada que hacer
  }
}

/** Vuelve a dejar un pedido como estaba (con su fecha), cuando otro pedido posterior no hizo nada. */
export function restaurarNcPendiente(facturaId: number, p: NcPendiente, almacen: AlmacenNc | null = almacenPorDefecto()): void {
  try {
    almacen?.setItem(llave(facturaId), JSON.stringify({ clave: p.clave, montoCentavos: p.montoCentavos, motivo: p.motivo, creadoEn: p.creadoEn }))
  } catch {
    // sin almacenamiento: nada que hacer
  }
}

/** ¿Se está pidiendo lo mismo que quedó sin respuesta? Entonces va la misma clave y el backend devuelve la primera. */
export function repiteElPendiente(guardada: NcPendiente | null, datos: DatosNc): boolean {
  return guardada !== null && guardada.montoCentavos === datos.montoCentavos && guardada.motivo.trim() === datos.motivo.trim()
}

/** La clave con la que va este envío: la guardada si se pide lo mismo; si no, la nueva. */
export function claveDelEnvio(guardada: NcPendiente | null, datos: DatosNc, nueva: string): string {
  return guardada !== null && repiteElPendiente(guardada, datos) ? guardada.clave : nueva
}

/**
 * Después de un error, ¿sigue sin saberse si la nota salió? Un rechazo claro del backend (4xx) dice que ese pedido no
 * hizo nada; pero un PIN malo o la falta de permiso no dicen nada de un intento anterior con la misma clave que quedó
 * sin respuesta (`habiaSinRespuesta`).
 */
export function quedaPendienteTras(e: unknown, habiaSinRespuesta: boolean): boolean {
  if (!(e instanceof ErrorApi)) return true
  if (e.estado < 400 || e.estado >= 500 || e.estado === 408) return true
  const dePermiso = esErrorDePin(e.codigo) || e.estado === 401 || e.estado === 403 || e.estado === 429
  return dePermiso && habiaSinRespuesta
}

/**
 * Lo que tiene que quedar guardado después de un error. `anterior` es lo que había antes de este envío (un pedido sin
 * respuesta) y `enviada` lo que se acaba de pedir.
 * - Sin respuesta: queda lo último que se pidió.
 * - PIN malo o sin permiso: este pedido no hizo nada; lo anterior sigue como estaba.
 * - Otro rechazo claro: si era el mismo pedido (misma clave), el backend dice que no salió y se borra; si era otro, del
 *   anterior no dice nada y sigue guardado.
 */
export function pendienteTras(anterior: NcPendiente | null, enviada: NcPendiente, e: unknown): NcPendiente | null {
  if (quedaPendienteTras(e, false)) return enviada
  const dePermiso = quedaPendienteTras(e, true)
  return dePermiso || (anterior !== null && anterior.clave !== enviada.clave) ? anterior : null
}
