// Los pasos de una pantalla que no cambian la dirección: el «Atrás» del teléfono y «Volver» van al paso anterior.
import { atraparAtras } from './atras'

/** Se llama al armar el componente. Mientras `hay()`, «atrás» ejecuta `volver` en vez de salir. */
export function atrasDe(hay: () => boolean, volver: () => void): void {
  const activo = $derived(hay())
  $effect(() => (activo ? atraparAtras(() => volver()) : undefined))
}
