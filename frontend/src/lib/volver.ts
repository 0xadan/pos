// Tecla de cerrar un modal: Esc o la de la acción `volver` de config/atajos.json (igual que el modal del PIN).
import { teclado } from '../stores/teclado.svelte'
import { bloqueadaPorNavegador } from '../teclado/instalar'
import { idDeEvento } from '../teclado/mapa'

export function esTeclaVolver(ev: KeyboardEvent): boolean {
  const volver = teclado.estado.config?.atajos.find((a) => a.accion === 'volver')?.tecla ?? 'Alt+V'
  const id = idDeEvento(ev)
  return id === 'Esc' || id === volver
}

const usadas = new WeakSet<Event>()

/**
 * Otro oyente ya usó la tecla (cerró su modal, su menú). El bloqueo de atajos del navegador (RNF-16) cancela Alt+V
 * siempre: esa cancelación no cuenta. Quien la use tiene que llamar a `usarTecla` (T-DIS-06, revisión F4).
 */
export function teclaUsada(ev: KeyboardEvent): boolean {
  return usadas.has(ev) || (ev.defaultPrevented && !bloqueadaPorNavegador(ev))
}

/** Marca la tecla como usada (y la cancela) para los oyentes que vienen después. */
export function usarTecla(ev: KeyboardEvent): void {
  usadas.add(ev)
  ev.preventDefault()
}
