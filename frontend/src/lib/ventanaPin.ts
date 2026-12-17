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

/** Modo directo: manda `''`; si el backend pide el PIN, refresca el operador una vez y muestra la ventanita. */
export async function arrancarPin(
  enviar: (pin: string) => Promise<ResultadoPinBase>,
  directo: boolean,
  alPinRequerido: () => Promise<void>,
): Promise<ArranquePin> {
  if (!directo) return 'ventana'
  const r = await enviar('')
  if ('listo' in r) return 'terminado'
  if (esPinRequerido(r)) await alPinRequerido()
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
