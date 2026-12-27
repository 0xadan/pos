// Lógica pura de cobro en efectivo, medios digitales en modo Manual y fiado en
// centavos enteros (RF-06, RF-40, RF-47, RF-53, RF-67, RF-71, RF-77, RN-04,
// CP-04, CP-29, CP-31, CP-34, CP-39, CP-43, HU-04, HU-07, HU-16, HU-18,
// RNF-09, RNF-12). Espejo exacto de pos/dominio/cobro.go; sin float ni DOM.
import type { ImpresionDefault, ImpresionModo } from './clientesApi'
import type { CuentaCobro } from './cuentasApi'
import type { NivelTope } from './topeVista'
import { MAX_IMPORTE_CENTAVOS, calcularRecargoCuotas } from './dinero'

export type { CuentaCobro } from './cuentasApi'

export type MedioPago = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA' | 'FIADO'

/** Segundos de «Registrando el cobro…» sin respuesta hasta ofrecer la salida (F-006). El pedido no se corta. */
export const PLAZO_SIN_RESPUESTA_S = 20
/** Lo que queda en la caja al salir de un cobro sin respuesta. */
export const AVISO_COBRO_SIN_RESPUESTA = 'No llegó la respuesta del cobro. Antes de cobrar de nuevo, fijate en Ventas si esta venta ya quedó cobrada.'

/** El servidor falló al cobrar (U-100): lo segundo solo si al releer el ticket se ve que sigue sin cobrar. */
export const FALLO_EN_DUDA = 'Algo salió mal. Antes de cobrar de nuevo, fijate en Ventas si esta venta ya quedó cobrada.'
export const FALLO_SIN_COBRAR = 'Algo salió mal. No se cobró nada. Probá de nuevo.'
/** Con un pago digital en el pedido (tarjeta o transferencia a mano) el cliente puede haber pagado ya: no se dice «No se cobró nada». */
export const FALLO_SIN_ANOTAR = 'Algo salió mal: la venta no quedó anotada. Si el cliente ya pagó, no le cobres otra vez; probá de nuevo.'

const MAX_TEXTO_TARJETA = 40
const PATRON_ULTIMOS4 = /^[0-9]{4}$/

export type AccionBillete =
  | 'billete_1000'
  | 'billete_2000'
  | 'billete_10000'
  | 'billete_20000'
  | 'justo'
  | 'retroceso'

export interface TramoCobroInput {
  medio: MedioPago
  montoCentavos: number
  efectivoRecibidoCentavos?: number | null
  cuentaCobroId?: number | null
  marcaTarjeta?: string | null
  ultimos4?: string | null
  cuotas?: number | null
  recargoPb?: number | null
  lote?: string | null
  cupon?: string | null
}

export interface EstadoClienteFiado {
  limiteCentavos: number
  saldoCentavos: number
}

export type ResultadoValidacionCobro =
  | {
      valido: true
      efectivoCentavos: number
      efectivoRecibidoCentavos: number
      vueltoCentavos: number
      fiadoCentavos: number
      transferenciaCentavos: number
      qrCentavos: number
      tarjetaBaseCentavos: number
      recargoTarjetaCentavos: number
      tarjetaTotalCentavos: number
      totalACobrarCentavos: number
      incluyeEfectivo: boolean
      incluyeFiado: boolean
      incluyeDigital: boolean
      superaLimiteFiado: boolean
    }
  | {
      valido: false
      errorCodigo: 'datos_invalidos' | 'cliente_requerido' | 'no_disponible'
      errorMensaje: string
      vueltoCentavos: number
      superaLimiteFiado: boolean
    }

export const DENOMINACIONES_BILLETES: Readonly<
  Record<'billete_1000' | 'billete_2000' | 'billete_10000' | 'billete_20000', number>
> = Object.freeze({
  billete_1000: 100_000,
  billete_2000: 200_000,
  billete_10000: 1_000_000,
  billete_20000: 2_000_000,
})

function errorValidacion(
  errorCodigo: 'datos_invalidos' | 'cliente_requerido' | 'no_disponible',
  errorMensaje: string,
): ResultadoValidacionCobro {
  return {
    valido: false,
    errorCodigo,
    errorMensaje,
    vueltoCentavos: 0,
    superaLimiteFiado: false,
  }
}

export function aplicarBilleteRapido(
  recibidoActualCentavos: number,
  accion: AccionBillete,
  totalEfectivoCentavos: number,
): number {
  if (accion === 'retroceso') return 0
  if (accion === 'justo') {
    if (!Number.isSafeInteger(totalEfectivoCentavos) || totalEfectivoCentavos <= 0) return 0
    return Math.min(totalEfectivoCentavos, MAX_IMPORTE_CENTAVOS)
  }
  const base = Number.isSafeInteger(recibidoActualCentavos) && recibidoActualCentavos > 0 ? recibidoActualCentavos : 0
  const suma = base + DENOMINACIONES_BILLETES[accion]
  if (!Number.isSafeInteger(suma) || suma > MAX_IMPORTE_CENTAVOS) return MAX_IMPORTE_CENTAVOS
  return suma
}

export function calcularVueltoEfectivo(
  totalEfectivoCentavos: number,
  efectivoRecibidoCentavos: number,
): { cubre: boolean; vueltoCentavos: number } {
  if (
    !Number.isSafeInteger(totalEfectivoCentavos) ||
    totalEfectivoCentavos <= 0 ||
    !Number.isSafeInteger(efectivoRecibidoCentavos) ||
    efectivoRecibidoCentavos < totalEfectivoCentavos
  ) {
    return { cubre: false, vueltoCentavos: 0 }
  }
  return {
    cubre: true,
    vueltoCentavos: efectivoRecibidoCentavos - totalEfectivoCentavos,
  }
}

export function resolverImpresion(
  modo: ImpresionModo,
  porDefecto: ImpresionDefault,
  solicitado?: boolean | null,
): boolean {
  if (modo === 'siempre') return true
  if (modo === 'nunca') return false
  if (solicitado !== undefined && solicitado !== null) return solicitado
  return porDefecto === 'imprimir'
}

export function superaLimiteFiado(cliente: EstadoClienteFiado, montoFiadoCentavos: number): boolean {
  if (!Number.isSafeInteger(cliente.limiteCentavos) || !Number.isSafeInteger(cliente.saldoCentavos)) {
    return false
  }
  if (!Number.isSafeInteger(montoFiadoCentavos) || montoFiadoCentavos <= 0) return false
  if (cliente.limiteCentavos <= 0) return false
  return montoFiadoCentavos > cliente.limiteCentavos - cliente.saldoCentavos
}

// Una cuenta conectada a Mercado Pago también cobra a mano (RF-77).
function cobraAMano(c: CuentaCobro): boolean {
  return c.tipo === 'MANUAL' || c.tipo === 'MP'
}

export function cuentasParaMedio(cuentas: readonly CuentaCobro[], medio: MedioPago): CuentaCobro[] {
  if (medio !== 'TRANSFERENCIA' && medio !== 'QR' && medio !== 'TARJETA') return []
  return cuentas.filter((c) => {
    if (!c.activo || !cobraAMano(c)) return false
    if (medio === 'TRANSFERENCIA') return c.admiteTransferencia
    if (medio === 'QR') return c.admiteQr
    // Sin ninguno de los dos modos (a mano o con el Point) no sirve para tarjeta (T-NUE-73).
    return c.admiteTarjeta && (c.admiteTarjetaManual !== false || c.admitePoint !== false)
  })
}

/** Cuentas que cobran tarjeta cargada a mano (RF-77): el backend rechaza las demás. */
export function cuentasTarjetaAMano(cuentas: readonly CuentaCobro[]): CuentaCobro[] {
  return cuentasParaMedio(cuentas, 'TARJETA').filter((c) => c.admiteTarjetaManual !== false)
}

/** Las cuentas de `ids` (un Point de este ticket pasado a manual) cobran la tarjeta a mano aunque sean «solo Point» (RN-14). */
export function habilitarPointAMano(cuentas: readonly CuentaCobro[], ids: readonly number[]): CuentaCobro[] {
  return cuentas.map((c) => (c.admiteTarjetaManual === false && ids.includes(c.id) ? { ...c, admiteTarjetaManual: true } : c))
}

function esMedioValido(medio: string): medio is MedioPago {
  return (
    medio === 'EFECTIVO' ||
    medio === 'TRANSFERENCIA' ||
    medio === 'QR' ||
    medio === 'TARJETA' ||
    medio === 'FIADO'
  )
}

function tieneCamposTarjeta(tr: TramoCobroInput): boolean {
  return (
    (tr.marcaTarjeta !== undefined && tr.marcaTarjeta !== null) ||
    (tr.ultimos4 !== undefined && tr.ultimos4 !== null) ||
    (tr.cuotas !== undefined && tr.cuotas !== null) ||
    (tr.lote !== undefined && tr.lote !== null) ||
    (tr.cupon !== undefined && tr.cupon !== null)
  )
}

function limpiarTextoRequerido(valor: string | null | undefined): string | null {
  if (valor === undefined || valor === null) return null
  const s = valor.trim()
  const largo = [...s].length
  if (largo === 0 || largo > MAX_TEXTO_TARJETA) return null
  return s
}

function validarCuentaManual(
  cuentaId: number | null | undefined,
  medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA',
  mapaCuentas: ReadonlyMap<number, CuentaCobro>,
): string | null {
  if (cuentaId === undefined || cuentaId === null || !Number.isSafeInteger(cuentaId) || cuentaId <= 0) {
    return 'Elegí una cuenta de cobro.'
  }
  const c = mapaCuentas.get(cuentaId)
  if (!c) return 'Esa cuenta de cobro no existe.'
  if (!c.activo) return 'Esa cuenta de cobro está dada de baja.'
  if (!cobraAMano(c)) return 'Esa cuenta no sirve para cobrar a mano.'
  const admite = medio === 'TRANSFERENCIA' ? c.admiteTransferencia : medio === 'QR' ? c.admiteQr : c.admiteTarjeta
  if (!admite) return 'Esa cuenta de cobro no admite ese medio de pago.'
  if (medio === 'TARJETA' && c.admiteTarjetaManual === false) return 'Esa cuenta no cobra tarjeta a mano.'
  return null
}

/** Máximo de tramos de un cobro, contando los pagos parciales ya aprobados (RF-06). */
export const MAX_TRAMOS_COBRO = 5

/** Pago parcial ya registrado en la venta. `pasadoManual`: no cubre nada ni cuenta para el máximo. */
export interface PagoParcialCobro {
  medio: MedioPago
  cuentaCobroId: number | null
  montoCentavos: number
  pasadoManual?: boolean
}

export function restanteCobro(totalFinalCentavos: number, parciales: readonly PagoParcialCobro[]): number {
  let r = totalFinalCentavos
  for (const p of parciales) if (p.pasadoManual !== true) r -= p.montoCentavos
  return r
}

export function maxTramosEditables(parciales: readonly PagoParcialCobro[]): number {
  return MAX_TRAMOS_COBRO - parciales.filter((p) => p.pasadoManual !== true).length
}

function claveTramo(medio: MedioPago, cuentaCobroId: number | null | undefined): string {
  return medio === 'EFECTIVO' || medio === 'FIADO' ? medio : `${medio}:${cuentaCobroId ?? 0}`
}

export function validarCobro(p: {
  totalFinalCentavos: number
  cliente: EstadoClienteFiado | null
  fiadoEnabled: boolean
  /** Exigir lote y cupón en la tarjeta a mano; sin dato no se exigen, como en el backend (ADR 0132, N-04). */
  controlarLotes?: boolean
  cuentas?: readonly CuentaCobro[]
  tramos: TramoCobroInput[]
  pagosParciales?: PagoParcialCobro[]
}): ResultadoValidacionCobro {
  const parciales = p.pagosParciales ?? []
  const totalOriginal = p.totalFinalCentavos
  p = { ...p, totalFinalCentavos: restanteCobro(totalOriginal, parciales) }
  if (
    !Number.isSafeInteger(p.totalFinalCentavos) ||
    p.totalFinalCentavos <= 0 ||
    p.totalFinalCentavos > MAX_IMPORTE_CENTAVOS
  ) {
    return errorValidacion('datos_invalidos', 'El total del ticket no es válido para cobrar.')
  }
  if (p.tramos.length === 0) {
    return errorValidacion('datos_invalidos', 'Elegí al menos un medio de pago.')
  }
  if (p.tramos.length > maxTramosEditables(parciales)) {
    return errorValidacion('datos_invalidos', 'Podés cobrar con hasta 5 pagos por venta.')
  }

  const mapaCuentas = new Map<number, CuentaCobro>()
  for (const c of p.cuentas ?? []) mapaCuentas.set(c.id, c)

  const vistos = new Set<string>()
  for (const pp of parciales) if (pp.pasadoManual !== true) vistos.add(claveTramo(pp.medio, pp.cuentaCobroId))
  let suma = 0
  let efectivoCentavos = 0
  let efectivoRecibidoCentavos = 0
  let vueltoCentavos = 0
  let fiadoCentavos = 0
  let transferenciaCentavos = 0
  let qrCentavos = 0
  let tarjetaBaseCentavos = 0
  let recargoTarjetaCentavos = 0
  let tarjetaTotalCentavos = 0
  let incluyeEfectivo = false
  let incluyeFiado = false
  let incluyeDigital = false

  for (const tr of p.tramos) {
    if (!esMedioValido(tr.medio)) {
      return errorValidacion('datos_invalidos', 'Ese medio de pago no está habilitado.')
    }
    const clave = claveTramo(tr.medio, tr.cuentaCobroId)
    if (vistos.has(clave)) {
      return errorValidacion('datos_invalidos', 'No podés repetir el mismo medio de pago.')
    }
    vistos.add(clave)

    if (!Number.isSafeInteger(tr.montoCentavos) || tr.montoCentavos <= 0 || tr.montoCentavos > MAX_IMPORTE_CENTAVOS) {
      return errorValidacion(
        'datos_invalidos',
        'El monto de cada pago tiene que ser mayor a $0 y hasta $100.000.000.',
      )
    }

    if (tr.medio === 'EFECTIVO') {
      if (
        (tr.cuentaCobroId !== undefined && tr.cuentaCobroId !== null) ||
        tieneCamposTarjeta(tr) ||
        (tr.recargoPb !== undefined && tr.recargoPb !== null && tr.recargoPb !== 0)
      ) {
        return errorValidacion('datos_invalidos', 'El efectivo no lleva cuenta de cobro ni datos de tarjeta.')
      }
      const rec = tr.efectivoRecibidoCentavos
      if (rec === undefined || rec === null || !Number.isSafeInteger(rec)) {
        return errorValidacion('datos_invalidos', 'Ingresá el efectivo recibido.')
      }
      if (rec < tr.montoCentavos) {
        return errorValidacion('datos_invalidos', 'El efectivo recibido no puede ser menor al monto a cobrar.')
      }
      if (rec > MAX_IMPORTE_CENTAVOS) {
        return errorValidacion('datos_invalidos', 'El efectivo recibido no puede superar $100.000.000.')
      }
      incluyeEfectivo = true
      efectivoCentavos = tr.montoCentavos
      efectivoRecibidoCentavos = rec
      vueltoCentavos = rec - tr.montoCentavos
    } else if (tr.medio === 'FIADO') {
      if (tr.efectivoRecibidoCentavos !== undefined && tr.efectivoRecibidoCentavos !== null) {
        return errorValidacion('datos_invalidos', 'El fiado no lleva efectivo recibido.')
      }
      if (
        (tr.cuentaCobroId !== undefined && tr.cuentaCobroId !== null) ||
        tieneCamposTarjeta(tr) ||
        (tr.recargoPb !== undefined && tr.recargoPb !== null && tr.recargoPb !== 0)
      ) {
        return errorValidacion('datos_invalidos', 'El fiado no lleva cuenta de cobro ni datos de tarjeta.')
      }
      incluyeFiado = true
      fiadoCentavos = tr.montoCentavos
    } else if (tr.medio === 'TRANSFERENCIA' || tr.medio === 'QR') {
      if (tr.efectivoRecibidoCentavos !== undefined && tr.efectivoRecibidoCentavos !== null) {
        return errorValidacion('datos_invalidos', 'Este medio de pago no lleva efectivo recibido.')
      }
      if (tr.recargoPb !== undefined && tr.recargoPb !== null && tr.recargoPb !== 0) {
        return errorValidacion('datos_invalidos', 'Solo la tarjeta admite recargo por cuotas.')
      }
      if (tieneCamposTarjeta(tr)) {
        return errorValidacion('datos_invalidos', 'Solo el pago con tarjeta lleva datos de tarjeta, lote y cupón.')
      }
      const errCuenta = validarCuentaManual(tr.cuentaCobroId, tr.medio, mapaCuentas)
      if (errCuenta !== null) {
        return errorValidacion('datos_invalidos', errCuenta)
      }
      incluyeDigital = true
      if (tr.medio === 'TRANSFERENCIA') transferenciaCentavos = tr.montoCentavos
      else qrCentavos = tr.montoCentavos
    } else {
      if (tr.efectivoRecibidoCentavos !== undefined && tr.efectivoRecibidoCentavos !== null) {
        return errorValidacion('datos_invalidos', 'La tarjeta no lleva efectivo recibido.')
      }
      const errCuenta = validarCuentaManual(tr.cuentaCobroId, 'TARJETA', mapaCuentas)
      if (errCuenta !== null) {
        return errorValidacion('datos_invalidos', errCuenta)
      }
      if (limpiarTextoRequerido(tr.marcaTarjeta) === null) {
        return errorValidacion('datos_invalidos', MENSAJE_SIN_MARCA)
      }
      if (tr.cuotas === undefined || tr.cuotas === null || !Number.isSafeInteger(tr.cuotas) || tr.cuotas < 1) {
        return errorValidacion('datos_invalidos', 'Indicá la cantidad de cuotas (1 o más).')
      }
      const lote = limpiarTextoRequerido(tr.lote)
      const cupon = limpiarTextoRequerido(tr.cupon)
      const conLote = p.controlarLotes === true || lote !== null || cupon !== null
      if (conLote && lote === null) {
        return errorValidacion('datos_invalidos', 'Ingresá el número de lote.')
      }
      if (conLote && cupon === null) {
        return errorValidacion('datos_invalidos', 'Ingresá el número de cupón.')
      }
      if (tr.ultimos4 !== undefined && tr.ultimos4 !== null) {
        const u = tr.ultimos4.trim()
        if (u !== '' && !PATRON_ULTIMOS4.test(u)) {
          return errorValidacion('datos_invalidos', 'Los últimos 4 dígitos de la tarjeta tienen que ser 4 números.')
        }
      }
      const pb = tr.recargoPb ?? 0
      if (!Number.isSafeInteger(pb) || pb < 0 || pb > 1_000_000) {
        return errorValidacion('datos_invalidos', 'El recargo por cuotas no es válido.')
      }
      let recargo: number
      try {
        recargo = calcularRecargoCuotas(tr.montoCentavos, pb)
      } catch {
        return errorValidacion('datos_invalidos', 'El total con recargo de tarjeta supera el tope permitido.')
      }
      incluyeDigital = true
      tarjetaBaseCentavos += tr.montoCentavos
      recargoTarjetaCentavos += recargo
      tarjetaTotalCentavos += tr.montoCentavos + recargo
    }

    if (suma > MAX_IMPORTE_CENTAVOS - tr.montoCentavos) {
      return errorValidacion('datos_invalidos', 'La suma de los pagos supera el tope permitido.')
    }
    suma += tr.montoCentavos
  }

  if (suma !== p.totalFinalCentavos) {
    return errorValidacion('datos_invalidos', 'La suma de los pagos tiene que ser igual al total del ticket.')
  }

  if (recargoTarjetaCentavos > MAX_IMPORTE_CENTAVOS - suma) {
    return errorValidacion('datos_invalidos', 'El total a cobrar con recargo supera el tope permitido.')
  }
  const totalACobrarCentavos = suma + recargoTarjetaCentavos

  let superaLimite = false
  if (incluyeFiado) {
    if (!p.fiadoEnabled) {
      return errorValidacion('no_disponible', 'El pago fiado no está habilitado.')
    }
    if (p.cliente === null) {
      return errorValidacion('cliente_requerido', 'Asigná un cliente antes de cobrar con fiado.')
    }
    superaLimite = superaLimiteFiado(p.cliente, fiadoCentavos)
  }

  return {
    valido: true,
    efectivoCentavos,
    efectivoRecibidoCentavos,
    vueltoCentavos,
    fiadoCentavos,
    transferenciaCentavos,
    qrCentavos,
    tarjetaBaseCentavos,
    recargoTarjetaCentavos,
    tarjetaTotalCentavos,
    totalACobrarCentavos,
    incluyeEfectivo,
    incluyeFiado,
    incluyeDigital,
    superaLimiteFiado: superaLimite,
  }
}

// T-PC3-04 (RN-16): ¿hay que elegir el CUIT de la factura de la parte efectivo/fiado con C?
// Solo si hay parte efectivo o fiado y más de un CUIT listo (con uno solo va automático).
export interface EntradaCuitFactura {
  facturar: boolean
  efectivoCentavos: number
  fiadoCentavos: number
  cuitsAptos: number
}

export function necesitaCuitFactura(e: EntradaCuitFactura): boolean {
  return e.facturar && (e.efectivoCentavos > 0 || e.fiadoCentavos > 0) && e.cuitsAptos > 1
}

// T-PC3-04: Alt+W con un medio digital a mano cierra el modal solo; la caja avisa que el cobro quedó anotado.
// El efectivo no avisa: muestra su propio resumen con el vuelto.
export function avisoCobroCCAnotado(medio: string): string | null {
  return medio === 'EFECTIVO' ? null : 'Cobro anotado.'
}

// ---- Validaciones fiscales al abrir el cobro (T-PC3-05; RF-54, RN-09, RN-11, RN-16) ----
export interface AptitudCuenta {
  id: number
  apta: boolean
  faltantes: number[]
  /** CUIT dueño de la cuenta (T-PC3-09). */
  cuit?: string
}
/** Nivel del tope anual de un CUIT, tal como lo manda la aptitud (T-PC3-09). */
export interface NivelTopeCuit {
  cuit: string
  nivel: NivelTope
  porcentajePB: number | null
}
export interface RubroNombre {
  id: number
  nombre: string
}
export type ResultadoDocumento =
  | { valido: true; docTipo: 80 | 86 | 96; docNro: string }
  | { valido: false; mensaje: string }

/** CUIT sugerido solo si alguna cuenta suya es apta (cubre los rubros del ticket); si no se sabe, null. */
export function cuitSugeridoPreseleccionable(
  sugerido: string | null,
  cuentas: readonly AptitudCuenta[],
  facturables: ReadonlyArray<{ cuit: string }>,
): string | null {
  if (sugerido === null || !facturables.some((c) => c.cuit === sugerido)) return null
  return cuentas.some((c) => c.cuit === sugerido && c.apta) ? sugerido : null
}

/** Primera cuenta apta de las ofrecidas (en su orden); null si ninguna. */
export function cuentaPreseleccionada(
  ofrecidas: ReadonlyArray<{ id: number }>,
  aptitud: readonly AptitudCuenta[],
): number | null {
  for (const c of ofrecidas) {
    if (aptitud.find((a) => a.id === c.id)?.apta) return c.id
  }
  return null
}

/**
 * Cuenta preseleccionada (RN-16, CP-09, CP-28): lo elegido a mano no se pisa; si no, una apta del CUIT sugerido y,
 * si no hay, una apta cualquiera; en ambos casos la integrada primero. Nunca una no apta. No cambia de CUIT solo.
 */
export function preseleccionarCuenta(
  ofrecidas: ReadonlyArray<{ id: number; integrada: boolean }>,
  aptitud: readonly AptitudCuenta[],
  cuitSugerido: string | null,
  elegida: number | null,
): number | null {
  if (elegida !== null) return elegida
  const aptas = ofrecidas.filter((c) => aptitud.find((a) => a.id === c.id)?.apta === true)
  const primera = (l: typeof aptas): number | null => (l.find((c) => c.integrada) ?? l[0])?.id ?? null
  if (cuitSugerido !== null) {
    const delSugerido = aptas.filter((c) => aptitud.find((a) => a.id === c.id)?.cuit === cuitSugerido)
    const id = primera(delSugerido)
    if (id !== null) return id
  }
  return primera(aptas)
}

/** Aviso con los nombres de los rubros que faltan; null si no falta ninguno. */
export function avisoRubro(faltantes: readonly number[], rubros: readonly RubroNombre[]): string | null {
  if (faltantes.length === 0) return null
  const nombres = faltantes.map((id) => rubros.find((r) => r.id === id)?.nombre ?? `rubro ${id}`)
  return `Este CUIT no puede facturar ${nombres.join(', ')}.`
}

/** RN-09: el monto del comprobante (con recargo) igual o superior al tope exige receptor; tope 0 = nunca. */
export function exigeReceptor(montoComprobanteCentavos: number, topeCentavos: number): boolean {
  return topeCentavos > 0 && montoComprobanteCentavos >= topeCentavos
}

function cuitValido(d: string): boolean {
  const pesos = [5, 4, 3, 2, 7, 6, 5, 4, 3, 2]
  let s = 0
  for (let i = 0; i < 10; i++) s += Number(d[i]) * pesos[i]
  let dv = 11 - (s % 11)
  if (dv === 11) dv = 0
  if (dv === 10) return false
  return dv === Number(d[10])
}

/** DNI (96): 7 u 8 dígitos. CUIT (80) / CUIL (86): 11 dígitos con dígito verificador. Acepta guiones, puntos y espacios. */
export function validarDocumento(tipo: 80 | 86 | 96, nro: string): ResultadoDocumento {
  const d = nro.replace(/[\s.-]/g, '')
  if (!/^\d+$/.test(d)) return { valido: false, mensaje: 'Ingresá solo números' }
  if (tipo === 96) {
    if (d.length < 7 || d.length > 8) return { valido: false, mensaje: 'El DNI tiene 7 u 8 dígitos' }
    return { valido: true, docTipo: 96, docNro: d }
  }
  if (d.length !== 11 || !cuitValido(d)) return { valido: false, mensaje: 'El CUIT o CUIL no es válido' }
  return { valido: true, docTipo: tipo, docNro: d }
}

/** Receptor de la factura que se manda en los POST de cobro (RN-09, RN-11). Condición: id de ARCA (5 = Consumidor Final). */
export interface ReceptorCobro {
  docTipo: 80 | 86 | 96
  docNro: string
  condicionIva: number
}

export interface CondicionIvaOpcion {
  id: number
  descripcion: string
}

/** Respuesta de GET /api/caja/ticket/aptitud-cobro, ya en camelCase. */
export interface AptitudCobro {
  topeCentavos: number
  rubrosTicket: number[]
  cuentas: AptitudCuenta[]
  condiciones: CondicionIvaOpcion[]
  receptorPrecargado: ReceptorCobro | null
  receptorFijado: ReceptorCobro | null
  rubros: RubroNombre[]
  /** CUIT con más margen de tope (T-PC3-09); null si no hay. */
  cuitSugerido: string | null
  topesMonotributo: NivelTopeCuit[]
  /** Cuentas con un Point de este ticket pasado a manual: cobran a mano aunque sean «solo Point» (RN-14). */
  pointAMano?: number[]
  /** Los negocios que pueden facturar ya: con certificado y punto de venta. Sin dato, no se sabe. */
  cuitsListos?: Array<{ cuit: string; razonSocial: string }>
}

export const TIPOS_DOCUMENTO: ReadonlyArray<{ tipo: 80 | 86 | 96; nombre: string }> = [
  { tipo: 96, nombre: 'DNI' },
  { tipo: 80, nombre: 'CUIT' },
  { tipo: 86, nombre: 'CUIL' },
]

/** Mensaje corto para los errores fiscales de apertura de cobro; el resto conserva el del backend. */
export function mensajeErrorFiscal(codigo: string, mensaje: string): string {
  if (codigo === 'rubro_no_habilitado') return 'Esa cuenta no puede facturar algún rubro del ticket. Elegí otra cuenta.'
  if (codigo === 'rubro_no_habilitado_c') return 'Ese CUIT no puede facturar algún rubro del ticket. Elegí otro CUIT o cobrá igual.'
  if (codigo === 'falta_receptor') return 'Pedí DNI, CUIT o CUIL del cliente.'
  if (codigo === 'receptor_fijado') return 'Ya se identificó al cliente con otro documento.'
  return mensaje
}

/** Códigos de error de apertura que el modal interpreta (no se adivinan por el texto del mensaje). */
export const CODIGO_FALTA_RECEPTOR = 'falta_receptor'
export const CODIGO_RUBRO_C = 'rubro_no_habilitado_c'

/** Texto del aviso de rubro para la parte con C (efectivo/fiado): habla del CUIT, no de la cuenta (RN-16). */
export function avisoRubroC(cuit: string): string {
  return `El CUIT ${cuit} no puede facturar algún rubro del ticket. Elegí otro CUIT o tocá «Cobrar igual».`
}

export interface ReceptorJSON {
  doc_tipo: number
  doc_nro: string
  condicion_iva: number
}

export function receptorAJSON(r: ReceptorCobro): ReceptorJSON {
  return { doc_tipo: r.docTipo, doc_nro: r.docNro, condicion_iva: r.condicionIva }
}

/** Aviso al elegir un medio digital sin cuenta cargada (propuesta 0059): dice qué falta y dónde se agrega. */
export function textoSinCuenta(medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA'): string {
  const nombre = { TRANSFERENCIA: 'Transferencia', QR: 'QR', TARJETA: 'Tarjeta' }[medio]
  return `No hay una cuenta de ${nombre} cargada. Se agrega en Configuración › Cuentas de cobro.`
}

/** La tarjeta a mano sin marca: va debajo del campo Marca (U-097). */
export const MENSAJE_SIN_MARCA = 'Ingresá la marca de la tarjeta.'

/** Aviso de fiado sin cliente en el cobro; `tecla` es la de asignar cliente en el mapa. */
export function textoFiadoSinCliente(tecla = 'W'): string {
  return `Elegí un cliente para fiar (${tecla}).`
}

/** Condiciones frente al IVA que el lienzo 00f4 muestra como botones; las demás van en «Otra condición». */
const CONDICIONES_BOTON: ReadonlyArray<{ id: number; nombre: string }> = [
  { id: 5, nombre: 'Consumidor final' },
  { id: 6, nombre: 'Monotributo' },
  { id: 1, nombre: 'Responsable inscripto' },
]

/** Reparte las condiciones que ofrece el backend en los tres botones del lienzo y el resto («Otra condición»). */
export function repartirCondiciones(condiciones: ReadonlyArray<{ id: number; descripcion: string }>): {
  botones: Array<{ id: string; nombre: string }>
  otras: Array<{ id: string; nombre: string }>
} {
  const botones = CONDICIONES_BOTON.filter((b) => condiciones.some((c) => c.id === b.id)).map((b) => ({ id: String(b.id), nombre: b.nombre }))
  const otras = condiciones.filter((c) => !CONDICIONES_BOTON.some((b) => b.id === c.id)).map((c) => ({ id: String(c.id), nombre: c.descripcion }))
  return { botones, otras }
}

/** Lo que falta de la tarjeta en un cobro de cuenta; la marca va primero y se muestra en su campo (U-097). */
export function errorTarjetaCC(t: { marca: string; lote: string; cupon: string }, controlarLotes: boolean): string | null {
  if (t.marca.trim() === '') return MENSAJE_SIN_MARCA
  return controlarLotes && (t.lote.trim() === '' || t.cupon.trim() === '') ? 'Completá marca, lote y cupón de la tarjeta.' : null
}
