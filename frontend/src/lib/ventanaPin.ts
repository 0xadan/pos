// Ventanita del PIN del Dueño (T-DIS-04 tanda 0, decisión 3; RN-21, ADR 0006). Puro, sin DOM.
// El PIN admite de 4 a 8 dígitos (`ValidarFormatoPIN` del backend); se confirma con «Aceptar» o Enter:
// nunca se envía solo. La validación es del backend: acá solo se junta y se manda.
import { formatearPantalla } from './dinero'
import type { TeclaPin } from './tecladoNumerico'

export const PIN_MIN = 4
export const PIN_MAX = 8

/** Errores del backend que dejan la ventanita abierta (el resto lo muestra el modal que la abrió). */
const CODIGOS_ERROR_PIN = new Set(['pin_incorrecto', 'pin_requerido', 'pin_formato', 'pin_bloqueado'])

export function esErrorDePin(codigo: string): boolean {
  return CODIGOS_ERROR_PIN.has(codigo)
}

/** Resultado de un error de PIN para la ventanita; con `pin_bloqueado` ya no deja reintentar (RN-21). */
export function errorPinDe(codigo: string, mensaje: string): { errorPin: string; bloqueado?: true } {
  return codigo === 'pin_bloqueado' ? { errorPin: mensaje, bloqueado: true } : { errorPin: mensaje }
}

/** Texto tecleado o pegado → solo dígitos, hasta 8. */
export function pinDesdeTexto(texto: string): string {
  return texto.replace(/\D/g, '').slice(0, PIN_MAX)
}

/** PIN después de una tecla en pantalla (la vacía no hace nada; ⌫ borra el último). */
export function aplicarTeclaPin(pin: string, tecla: TeclaPin): string {
  if (tecla === '') return pin
  if (tecla === '⌫') return pin.slice(0, -1)
  return pinDesdeTexto(pin + tecla)
}

/** El PIN tiene un largo que el backend puede aceptar. */
export function pinListo(pin: string): boolean {
  return /^\d+$/.test(pin) && pin.length >= PIN_MIN && pin.length <= PIN_MAX
}

/**
 * Al confirmar una ventana con otros campos además del PIN: con el PIN vacío y `Enter` en otro campo, se pasa al PIN sin
 * error (U-098). `yaEnElPin`: el foco está en el PIN o se apretó el botón de confirmar.
 */
export function pasoPinAlConfirmar(pin: string, yaEnElPin: boolean): 'pasar' | 'error' | 'listo' {
  if (pinListo(pin)) return 'listo'
  return pin === '' && !yaEnElPin ? 'pasar' : 'error'
}

/** Puntos de progreso: cuatro de guía; con más dígitos, uno por dígito (llenos los escritos). */
export function puntosPin(pin: string): boolean[] {
  const total = Math.max(PIN_MIN, pin.length)
  return Array.from({ length: total }, (_, i) => i < pin.length)
}

/** ¿El Dueño está verificado? Entonces la ventanita no se pinta: se manda `pin: ""` (RN-21). */
export function pinDirecto(op: { rol: 'DUENO' | 'CAJERO' | null; duenoVerificado: boolean } | null): boolean {
  return op !== null && op.rol === 'DUENO' && op.duenoVerificado
}

/** Como `errorPinDe`, pero marca `pin_requerido` para que el modo directo (Dueño verificado) refresque el operador. */
export function resultadoErrorPin(codigo: string, mensaje: string): { errorPin: string; bloqueado?: true; requerido?: true } {
  return codigo === 'pin_requerido' ? pinRequeridoDe(mensaje) : errorPinDe(codigo, mensaje)
}

export type ResultadoPinBase = { listo: true } | { errorPin: string; bloqueado?: true; bloqueadoHasta?: Date; requerido?: true }

/** El backend pidió el PIN aunque se creía verificado. */
export function pinRequeridoDe(mensaje: string): { errorPin: string; requerido: true } {
  return { errorPin: mensaje, requerido: true }
}

export function esPinRequerido(r: ResultadoPinBase): boolean {
  return 'errorPin' in r && r.requerido === true
}

export type ArranquePin = 'terminado' | 'ventana'

/** Error de PIN que la ventanita muestra al abrirse tras el modo directo (no arranca vacía). */
export interface ErrorPinInicial {
  mensaje: string
  bloqueado?: boolean
  hasta?: Date | null
}

/**
 * Hasta cuándo dura un bloqueo de PIN (429): ahora + Retry-After; sin el encabezado, el respaldo guardado
 * (`operador.estado.bloqueoPinHasta`) si todavía no pasó; si no, null.
 */
export function hastaDelBloqueo(reintentarEnSeg: number | undefined, respaldo: Date | null, ahora: number): Date | null {
  if (reintentarEnSeg) return new Date(ahora + reintentarEnSeg * 1000)
  return respaldo !== null && respaldo.getTime() > ahora ? respaldo : null
}

/**
 * Hasta cuándo queda bloqueada la ventanita tras un error de PIN que llegó por el pedido del modal que la abrió (el
 * 429 sin `hasta`): el que viene con el error o, si falta, el respaldo del operador (`alBloqueoPin` de la API).
 */
export function hastaTrasErrorPin(bloqueado: boolean, hasta: Date | null, respaldo: Date | null, ahora: number): Date | null {
  if (!bloqueado) return null
  return hasta ?? hastaDelBloqueo(undefined, respaldo, ahora)
}

/**
 * Modo directo: manda `''`. Ante CUALQUIER error de PIN refresca el operador (el «verificado» ya no vale) y muestra la
 * ventanita; si el error no es `pin_requerido` (bloqueado, formato…), `alErrorPin` recibe el mensaje para mostrarlo.
 */
export async function arrancarPin(
  enviar: (pin: string) => Promise<ResultadoPinBase>,
  directo: boolean,
  alPinRequerido: () => Promise<void>,
  alErrorPin?: (e: ErrorPinInicial) => void,
): Promise<ArranquePin> {
  if (!directo) return 'ventana'
  const r = await enviar('')
  if ('listo' in r) return 'terminado'
  await alPinRequerido()
  if (!esPinRequerido(r)) alErrorPin?.({ mensaje: r.errorPin, bloqueado: r.bloqueado === true, hasta: r.bloqueadoHasta ?? null })
  return 'ventana'
}

/** Línea única de las ventanas de la caja (dibujos PinDuenoCajero y PinDuenoCobroManual). */
export const LINEA_PIN = {
  ajuste: 'Descuento al ticket',
  cajon: 'Abrir el cajón',
  sena: 'Devolver la seña',
  envase: 'Devolver el envase',
} as const

export function lineaPinDevolucion(centavos: number): string {
  return `Devolver ${formatearPantalla(centavos)}`
}

export function lineaPinCobroManual(centavos: number): string {
  return `Cobro a mano de ${formatearPantalla(centavos)}`
}
