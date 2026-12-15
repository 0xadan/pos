// T-DIS-01 Tanda 3. RF-06 RF-40 RF-53 RN-04 RN-15 CP-29 CP-31 CP-34.
// Tramos del modal de cobro como funciones puras: todo en centavos int64 (sin float);
// el recargo va en puntos básicos con el redondeo de `dinero`. Los errores se devuelven
// (mensaje + selector a enfocar); quien llama decide el sonido y el foco.
import {
  calcularVueltoEfectivo,
  preseleccionarCuenta,
  type AptitudCobro,
  type CuentaCobro,
  type MedioPago,
  type PagoParcialCobro,
  type TramoCobroInput,
} from './cobro'
import { puedeSumarMedio, usaPointIntegrado, usaQRIntegrado, usaTransferenciaIntegrada } from './cobroQR'
import { calcularRecargoCuotas, formatearPantalla, parsearCentavos, parsearPuntosBasicosNoNegativo } from './dinero'
import type { TramoCobroPedido } from './ticket'

/** Un tramo del cobro tal como se edita: todo texto, sin float. */
export interface TramoEd {
  id: number
  medio: MedioPago
  monto: string
  recibido: string
  cuentaId: number | null
  marca: string
  cuotas: string
  recargoPct: string
  lote: string
  cupon: string
  ultimos4: string
  forzarManual: boolean
  /** El cajero eligió la cuenta (o viene de «Pasar a Manual»): la aptitud no la pisa. */
  cuentaManual: boolean
}

export type CampoTramo = 'monto' | 'recibido' | 'marca' | 'cuotas' | 'recargoPct' | 'lote' | 'cupon' | 'ultimos4'

/** Copia del estado editable que guarda la ráfaga del lector para poder deshacerla. */
export interface EstadoEdicion {
  tramos: TramoEd[]
  textoPin: string
  errorLocal: string | null
}
export type ClaveCampo = 'textoPin' | { id: number; campo: CampoTramo }

export function valorPrevio(s: EstadoEdicion, clave: ClaveCampo): string | null {
  if (clave === 'textoPin') return s.textoPin
  return s.tramos.find((t) => t.id === clave.id)?.[clave.campo] ?? null
}

export type PasoDeMedio = 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado'
export const pasoDeMedio = (m: MedioPago): PasoDeMedio => (m === 'FIADO' ? 'fiado' : (m.toLowerCase() as PasoDeMedio))

export interface ErrorCobro {
  mensaje: string
  selector: string | null
}
const error = (mensaje: string, selector: string | null = null): { ok: false; error: ErrorCobro } => ({ ok: false, error: { mensaje, selector } })

/** Mensajes de la validación de Point que el modal limpia (`onLimpiarError`) antes de mostrar. */
export const ERRORES_POINT = [
  'Indicá la cantidad de cuotas (1 o más).',
  'Ingresá un porcentaje de recargo válido (0 o más).',
  'El total con recargo de tarjeta supera el tope permitido.',
]

export function nuevoTramo(id: number, medio: MedioPago, cuentaId: number | null = null): TramoEd {
  return {
    id, medio, monto: '', recibido: '', cuentaId, marca: '', cuotas: '1', recargoPct: '0',
    lote: '', cupon: '', ultimos4: '', forzarManual: false, cuentaManual: false,
  }
}

const esDigital = (m: MedioPago): m is 'TRANSFERENCIA' | 'QR' | 'TARJETA' => m === 'TRANSFERENCIA' || m === 'QR' || m === 'TARJETA'

/** Cuenta por defecto: la única que queda sin usar o, si hay varias, la integrada (RF-54, CP-28 con aptitud). */
export function cuentaInicial(
  medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA',
  tramos: TramoEd[],
  cuentasDelMedio: CuentaCobro[],
  aptitud: AptitudCobro | null,
  qrIntegrado: boolean,
  pointIntegrado: boolean,
): number | null {
  const usadas = new Set(tramos.filter((t) => t.medio === medio).map((t) => t.cuentaId))
  const libres = cuentasDelMedio.filter((c) => !usadas.has(c.id))
  const integrada = (c: CuentaCobro): boolean =>
    medio === 'QR' ? usaQRIntegrado(qrIntegrado, c) : medio === 'TARJETA' ? usaPointIntegrado(qrIntegrado, pointIntegrado, c) : false
  if (aptitud !== null) {
    return preseleccionarCuenta(libres.map((c) => ({ id: c.id, integrada: integrada(c) })), aptitud.cuentas, aptitud.cuitSugerido, null)
  }
  if (libres.length === 1) return libres[0].id
  return libres.find(integrada)?.id ?? null
}

/** Va por Mercado Pago (sin «Pasar a Manual» previo ni «Confirmar a mano»). */
export function esIntegradoTramo(
  t: TramoEd,
  cuenta: CuentaCobro | null,
  f: { qrIntegrado: boolean; pointIntegrado: boolean; manualQR: boolean; manualTransferencia: boolean; manualPoint: boolean },
): boolean {
  if (cuenta === null) return false
  if (t.medio === 'QR') return !f.manualQR && usaQRIntegrado(f.qrIntegrado, cuenta)
  if (t.medio === 'TRANSFERENCIA') return !f.manualTransferencia && usaTransferenciaIntegrada(f.qrIntegrado, cuenta)
  if (t.medio === 'TARJETA') return !f.manualPoint && !t.forzarManual && usaPointIntegrado(f.qrIntegrado, f.pointIntegrado, cuenta)
  return false
}

/** Rótulo de la cuenta en tarjeta: «Terminal» solo si alguna cobra con Point (lienzo CobroTarjeta). */
export function rotuloCuentaTarjeta(
  cuentas: readonly CuentaCobro[],
  f: { qrIntegrado: boolean; pointIntegrado: boolean; manualPoint: boolean },
): 'Terminal' | 'Cuenta que cobra' {
  const conPoint = !f.manualPoint && cuentas.some((c) => usaPointIntegrado(f.qrIntegrado, f.pointIntegrado, c))
  return conPoint ? 'Terminal' : 'Cuenta que cobra'
}

export function montoDe(t: TramoEd, enMixto: boolean, aCobrarCentavos: number): number | null {
  return enMixto ? parsearCentavos(t.monto) : aCobrarCentavos
}

export function recibidoDe(t: TramoEd): number | null {
  // La coma final ("1250,") existe solo mientras se escribe (lib/montoEntrada): vale lo que vale sin ella.
  return t.recibido.trim() === '' ? null : parsearCentavos(t.recibido.replace(/,$/, ''))
}

/** Mensaje para un «efectivo recibido» que no se pudo leer (vacío o con formato que no se entiende). */
export function mensajeRecibidoInvalido(texto: string): string {
  return texto.trim() === '' ? 'Ingresá el efectivo recibido.' : 'No entendí el importe. Escribilo sin puntos: 13000 o 13000,50.'
}

export function pbDe(t: TramoEd): number | null {
  const limpio = t.recargoPct.trim()
  return limpio === '' ? 0 : parsearPuntosBasicosNoNegativo(limpio)
}

export function recargoDe(t: TramoEd, montoCentavos: number | null): number | null {
  const pb = pbDe(t)
  if (montoCentavos === null || montoCentavos <= 0 || pb === null) return null
  try {
    return calcularRecargoCuotas(montoCentavos, pb)
  } catch {
    return null
  }
}

export function vueltoTextoDe(t: TramoEd, montoCentavos: number | null): string {
  const rec = recibidoDe(t)
  if (rec === null || montoCentavos === null || montoCentavos <= 0) return '—'
  const res = calcularVueltoEfectivo(montoCentavos, rec)
  return res.cubre ? formatearPantalla(res.vueltoCentavos) : 'Falta efectivo'
}

/** Recargo de cuotas de todos los tramos de tarjeta; null si alguno no es válido. */
export function recargoTotal(tramos: TramoEd[], aCobrarCentavos: number): number | null {
  let suma = 0
  for (const t of tramos) {
    if (t.medio !== 'TARJETA') continue
    const r = recargoDe(t, montoDe(t, tramos.length > 1, aCobrarCentavos))
    if (r === null) return null
    suma += r
  }
  return suma
}

export function parsearCuotas(raw: string): number | null {
  const limpio = raw.trim()
  if (!/^[0-9]+$/.test(limpio)) return null
  const n = Number(limpio)
  return Number.isSafeInteger(n) && n >= 1 && n <= 999 ? n : null
}

/** Arma y valida un tramo a mano. */
export function armarTramo(t: TramoEd, monto: number | null): { ok: true; tramo: TramoCobroInput } | { ok: false; error: ErrorCobro } {
  const base = `[data-tramo="${t.id}"] `
  const sinMonto = monto === null || monto <= 0
  if (t.medio === 'EFECTIVO') {
    if (monto === null || sinMonto) return error('Ingresá un monto en efectivo válido.')
    const rec = recibidoDe(t)
    if (rec === null) return error(mensajeRecibidoInvalido(t.recibido), `${base}[data-campo="recibido"]`)
    if (rec < monto) return error('El efectivo recibido tiene que cubrir el monto en efectivo.', `${base}[data-campo="recibido"]`)
    return { ok: true, tramo: { medio: 'EFECTIVO', montoCentavos: monto, efectivoRecibidoCentavos: rec } }
  }
  if (t.medio === 'FIADO') {
    if (monto === null || sinMonto) return error('Ingresá un monto fiado válido.')
    return { ok: true, tramo: { medio: 'FIADO', montoCentavos: monto } }
  }
  const nombre = t.medio === 'QR' ? 'QR' : t.medio === 'TRANSFERENCIA' ? 'transferencia' : 'tarjeta'
  if (monto === null || sinMonto) return error(`Ingresá un monto de ${nombre} válido.`)
  if (t.cuentaId === null) return error(`Elegí una cuenta de cobro para ${nombre}.`, `${base}[data-campo="cuenta"]`)
  if (t.medio !== 'TARJETA') return { ok: true, tramo: { medio: t.medio, montoCentavos: monto, cuentaCobroId: t.cuentaId } }
  const cuotas = parsearCuotas(t.cuotas)
  if (cuotas === null) return error('Indicá la cantidad de cuotas (1 o más).')
  const pb = pbDe(t)
  if (pb === null) return error('Ingresá un porcentaje de recargo válido (0 o más).')
  const u4 = t.ultimos4.trim()
  return {
    ok: true,
    tramo: {
      medio: 'TARJETA', montoCentavos: monto, cuentaCobroId: t.cuentaId, marcaTarjeta: t.marca, cuotas,
      recargoPb: pb, lote: t.lote, cupon: t.cupon, ultimos4: u4 === '' ? null : u4,
    },
  }
}

/** Valida el pedido por Mercado Pago / Point del tramo integrado `t` (los demás se cobran después). */
export function validarIntegrado(
  t: TramoEd,
  tramos: TramoEd[],
  aCobrarCentavos: number,
):
  | { ok: true; montoCentavos: number; cuentaCobroId: number; cuotas: number | null; recargoPb: number | null }
  | { ok: false; error: ErrorCobro } {
  const enMixto = tramos.length > 1
  let suma = 0
  for (const x of tramos) {
    const m = montoDe(x, enMixto, aCobrarCentavos)
    if (m === null || m <= 0) return error('Ingresá un monto válido en cada pago.', `[data-tramo="${t.id}"] [data-campo="monto"]`)
    if (x.medio !== 'EFECTIVO' && x.medio !== 'FIADO' && x.cuentaId === null) {
      return error('Elegí una cuenta de cobro en cada pago.', `[data-tramo="${x.id}"] [data-campo="cuenta"]`)
    }
    suma += m
  }
  if (suma !== aCobrarCentavos) return error(`Los pagos tienen que sumar ${formatearPantalla(aCobrarCentavos)}.`)
  const montoCentavos = montoDe(t, enMixto, aCobrarCentavos) ?? 0
  const cuentaCobroId = t.cuentaId as number
  if (t.medio !== 'TARJETA') return { ok: true, montoCentavos, cuentaCobroId, cuotas: null, recargoPb: null }
  const cuotas = parsearCuotas(t.cuotas)
  if (cuotas === null) return error('Indicá la cantidad de cuotas (1 o más).', `[data-tramo="${t.id}"] [data-campo="cuotas"]`)
  const pb = pbDe(t)
  if (pb === null) return error('Ingresá un porcentaje de recargo válido (0 o más).')
  if (recargoDe(t, montoCentavos) === null) return error('El total con recargo de tarjeta supera el tope permitido.')
  return { ok: true, montoCentavos, cuentaCobroId, cuotas, recargoPb: pb }
}

export function aPedidoPago(t: TramoCobroInput): TramoCobroPedido {
  if (t.medio === 'EFECTIVO') return { medio: 'EFECTIVO', montoCentavos: t.montoCentavos, efectivoRecibidoCentavos: t.efectivoRecibidoCentavos }
  if (t.medio === 'FIADO') return { medio: 'FIADO', montoCentavos: t.montoCentavos }
  if (t.medio === 'TRANSFERENCIA' || t.medio === 'QR') return { medio: t.medio, montoCentavos: t.montoCentavos, cuentaCobroId: t.cuentaCobroId }
  return {
    medio: 'TARJETA', montoCentavos: t.montoCentavos, cuentaCobroId: t.cuentaCobroId, marcaTarjeta: t.marcaTarjeta,
    ultimos4: t.ultimos4 ?? null, cuotas: t.cuotas, recargoPb: t.recargoPb ?? 0, lote: t.lote, cupon: t.cupon,
  }
}

export function mediosParaSumar(
  tramos: TramoEd[],
  parciales: PagoParcialCobro[],
  cuentasPorMedio: { TRANSFERENCIA: number; QR: number; TARJETA: number },
): MedioPago[] {
  const lista: MedioPago[] = []
  for (const m of ['EFECTIVO', 'TRANSFERENCIA', 'QR', 'TARJETA', 'FIADO'] as const) {
    if (!puedeSumarMedio(m, tramos, parciales)) continue
    if (esDigital(m) && cuentasPorMedio[m] === 0) continue
    lista.push(m)
  }
  return lista
}

const ETIQUETAS_SUMAR: Record<MedioPago, string> = {
  EFECTIVO: 'Combinar con Efectivo', FIADO: 'Combinar con Fiado', TRANSFERENCIA: '+ Transferencia', QR: '+ QR', TARJETA: '+ Tarjeta',
}
export const etiquetaSumar = (m: MedioPago): string => ETIQUETAS_SUMAR[m]
export const testidSumar = (m: MedioPago): string => `sumar-medio-${m.toLowerCase()}`

export function etiquetaPrincipal(medioIntegrado: MedioPago | null): string {
  if (medioIntegrado === 'QR') return 'Cobrar con QR'
  if (medioIntegrado === 'TRANSFERENCIA') return 'Esperar transferencia'
  if (medioIntegrado === 'TARJETA') return 'Cobrar con Point'
  return 'Confirmar'
}
