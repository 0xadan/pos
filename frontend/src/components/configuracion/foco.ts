// Modales de Configuración (T-DIS-06 carril C): Tab no sale del diálogo y Esc cierra si no hay nada en curso.
// MarcoModal solo dibuja; esto lo ponen los modales en su `onkeydown`. Cierra con Esc o la tecla de volver (Alt+V).
import { tick } from 'svelte'

/** Tras el PIN (o un botón que se deshabilitó) el foco puede quedar afuera: vuelve al diálogo para que Esc y Tab anden. */
export async function recuperarFoco(dialogo: HTMLElement | undefined): Promise<void> {
  await tick()
  if (dialogo && !dialogo.contains(document.activeElement)) dialogo.focus()
}
