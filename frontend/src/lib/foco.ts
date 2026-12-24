import { tick } from 'svelte'

/** Al cerrar una ventana, el foco vuelve al botón que la abrió (se guarda al abrirla: WebKit no enfoca al clicar). */
export async function devolverFoco(origen: HTMLElement | null): Promise<void> {
  await tick()
  if (origen?.isConnected && !origen.matches(':disabled')) origen.focus()
}
