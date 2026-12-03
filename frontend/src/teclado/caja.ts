// Teclas de la vista de caja para la apertura del turno (RF-20; sección 5:
// F «Fondo fijo (apertura)», Esc / Alt+V «cancelar modal»). En el modal las
// letras no son comandos y van al campo (RN-15, modo Modal). Los modos
// formales y config/atajos.json llegan en T-PC1-11. Pura, sin DOM. T-PC1-09.
//
// F4 ronda 1: con la apertura en vuelo, Esc y Alt+V no cierran el modal; si
// no se pudo leer el turno, Enter o F reintentan; Esc cierra el aviso.
import type { EventoTecla } from './teclasVerificar'

export type AccionCaja = 'abrir_modal' | 'confirmar' | 'cancelar' | 'reintentar' | 'cerrar_aviso' | 'ninguna'

export interface TeclaCaja extends EventoTecla {
  repeat: boolean
}

export interface ContextoCaja {
  turno: 'cargando' | 'sin_turno' | 'abierto' | 'error'
  modalAbierto: boolean
  /** La apertura espera respuesta del backend. */
  enviando: boolean
  /** Hay un aviso visible (p. ej. «La caja ya está abierta.»). */
  aviso?: boolean
}

export function accionCaja(t: TeclaCaja, ctx: ContextoCaja): AccionCaja {
  const k = t.key.toLowerCase()
  const sinMods = !t.altKey && !t.ctrlKey && !t.metaKey
  if (ctx.modalAbierto) {
    if (ctx.enviando) return 'ninguna'
    if (t.key === 'Escape') return 'cancelar'
    if (t.altKey && !t.ctrlKey && !t.metaKey && k === 'v') return 'cancelar'
    if (t.key === 'Enter' && !t.repeat && sinMods) return 'confirmar'
    return 'ninguna'
  }
  if (t.key === 'Escape' && ctx.aviso) return 'cerrar_aviso'
  if (t.repeat || !sinMods) return 'ninguna'
  if (ctx.turno === 'error' && (k === 'f' || t.key === 'Enter')) return 'reintentar'
  if (k === 'f' && ctx.turno === 'sin_turno') return 'abrir_modal'
  return 'ninguna'
}
