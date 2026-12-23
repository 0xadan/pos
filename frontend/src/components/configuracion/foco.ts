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

/** Acción principal del pie de un modal (mismo aspecto que `Boton variante="principal"`). */
export const BOTON_PIE =
  'inline-flex h-9 shrink-0 cursor-pointer items-center justify-center gap-1.5 rounded-control border border-azul bg-azul px-3 text-control font-semibold whitespace-nowrap text-white enabled:hover:bg-azul-encima disabled:cursor-default disabled:opacity-45'

/** Tras el PIN (o un botón que se deshabilitó) el foco puede quedar afuera: vuelve al diálogo para que Esc y Tab anden. */
export async function recuperarFoco(dialogo: HTMLElement | undefined): Promise<void> {
  await tick()
  if (dialogo && !dialogo.contains(document.activeElement)) dialogo.focus()
}
