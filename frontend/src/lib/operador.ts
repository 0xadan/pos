// Operador de la caja (RF-32, RN-21, HU-03; T-PC4-02 tanda 1). Puro, sin DOM: textos del indicador y de
// «Sesión», qué ve cada rol y la hora de un bloqueo de PIN. El backend decide los permisos; esto solo evita
// mostrar lo que daría 403 y prepara los textos del dibujo.

import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'

export type RolOperador = 'DUENO' | 'CAJERO'

export interface Operador {
  usuarioId: number
  nombre: string
  rol: RolOperador
  duenoVerificado: boolean
}

const HORA = new Intl.DateTimeFormat('es-AR', {
  timeZone: 'America/Argentina/Buenos_Aires',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

/** «HH:MM» en hora de Buenos Aires (el bloqueo de PIN, «Bloqueado hasta 15:05»). */
export function horaBloqueo(hasta: Date): string {
  return HORA.format(hasta)
}

/** Nombre y estado que dibuja el indicador de la cabecera. */
export function textoIndicador(op: Operador): { nombre: string; estado: string } {
  if (op.rol === 'CAJERO') return { nombre: op.nombre, estado: 'Cajero' }
  return { nombre: op.nombre, estado: op.duenoVerificado ? '✓ Verificado' : 'pide PIN' }
}

/** «Sesión: Dueño» / «Sesión: Ana (Cajero)» (barra de Configuración). */
export function textoSesion(op: Operador): string {
  return op.rol === 'CAJERO' ? `Sesión: ${op.nombre} (Cajero)` : `Sesión: ${op.nombre}`
}

export type Visible = 'compras' | 'aumento' | 'historial' | 'costos' | 'usuarios' | 'facturacion' | 'tope-anual'

/** Lo que cada rol ve (RN-21). «Usuarios» pide además al Dueño verificado. */
export function puedeVer(op: Operador, que: Visible): boolean {
  if (op.rol === 'CAJERO') return false
  if (que === 'usuarios') return op.duenoVerificado
  return true
}

/** «Repetí el PIN»: iguales y de 4 a 8 números. */
export function pinsIguales(a: string, b: string): boolean {
  return a === b && /^\d{4,8}$/.test(a)
}

export const TEXTO_SIN_PERMISO = 'Solo el Dueño puede hacer esto.'

/** 403 `sin_permiso` (no `sin_permiso_costos` ni un PIN malo): el aviso rojo de la caja. */
export function esSinPermiso(e: unknown): boolean {
  return e instanceof ErrorApi && e.estado === 403 && e.codigo === 'sin_permiso'
}

/** Texto de un error del operador: el del dibujo para `sin_permiso` y `nombre_repetido`; el resto, el del contrato. */
export function textoErrorOperador(e: unknown): string {
  if (!(e instanceof ErrorApi)) return MENSAJE_GENERICO
  if (e.codigo === 'sin_conexion') return MENSAJE_SIN_CONEXION
  if (e.codigo === 'sin_permiso') return TEXTO_SIN_PERMISO
  if (e.codigo === 'nombre_repetido') return 'Ya hay un cajero con ese nombre.'
  return e.message
}
