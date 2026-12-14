// Modales de Configuración (T-DIS-06 carril C): Tab no sale del diálogo y Esc cierra si no hay nada en curso.
// MarcoModal solo dibuja; esto lo ponen los modales en su `onkeydown`. Cierra con Esc o la tecla de volver (Alt+V).
import { tick } from 'svelte'
import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'

export function teclaModal(ev: KeyboardEvent, dialogo: HTMLElement | undefined, cerrar: () => void, ocupado: boolean): void {
  if (ev.key === 'Tab' && dialogo !== undefined) {
    const foco = [...dialogo.querySelectorAll<HTMLElement>('button, input, select, textarea, [tabindex]:not([tabindex="-1"])')].filter(
      (e) => !(e as HTMLButtonElement).disabled && e.tabIndex !== -1,
    )
    if (foco.length > 0) {
      const primero = foco[0]
      const ultimo = foco[foco.length - 1]
      const actual = document.activeElement
      if (ev.shiftKey && (actual === primero || actual === dialogo)) {
        ev.preventDefault()
        ultimo.focus()
      } else if (!ev.shiftKey && actual === ultimo) {
        ev.preventDefault()
        primero.focus()
      }
    }
  }
  if (esTeclaVolver(ev) && !ocupado && !teclaUsada(ev)) {
    usarTecla(ev)
    cerrar()
  }
}

/** Acción del pie de un modal (lienzo: 60 alto, 18/700, radio 12); deshabilitada en gris, como la guía §3.1. */
export const BOTON_PIE = 'boton-primario boton-18 disabled:bg-superficie-2 disabled:text-tinta-3 disabled:opacity-100'

/** Tras el PIN (o un botón que se deshabilitó) el foco puede quedar afuera: vuelve al diálogo para que Esc y Tab anden. */
export async function recuperarFoco(dialogo: HTMLElement | undefined): Promise<void> {
  await tick()
  if (dialogo && !dialogo.contains(document.activeElement)) dialogo.focus()
}
