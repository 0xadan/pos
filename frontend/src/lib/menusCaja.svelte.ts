// Estado compartido de los menús desplegables de la caja (T-DIS-02, F4 ronda 1): cuántos hay abiertos
// (con uno abierto la lectura del lector se ignora, RN-15) y una señal para cerrarlos todos cuando se
// abre un modal. Solo presentación: no toma el foco.
import { untrack } from 'svelte'

export const menusCaja = $state({ abiertos: 0, cierre: 0 })

// Se llaman desde efectos: sin untrack leerían y escribirían el mismo estado en bucle.
export function cerrarMenusCaja(): void {
  untrack(() => {
    menusCaja.cierre++
  })
}

export function contarMenu(delta: 1 | -1): void {
  untrack(() => {
    menusCaja.abiertos += delta
  })
}
