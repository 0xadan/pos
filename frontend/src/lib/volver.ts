// Tecla de cerrar un modal: Esc o la de la acción `volver` de config/atajos.json (igual que el modal del PIN).
import { teclado } from '../stores/teclado.svelte'
import { idDeEvento } from '../teclado/mapa'

export function esTeclaVolver(ev: KeyboardEvent): boolean {
  const volver = teclado.estado.config?.atajos.find((a) => a.accion === 'volver')?.tecla ?? 'Alt+V'
  const id = idDeEvento(ev)
  return id === 'Esc' || id === volver
}
