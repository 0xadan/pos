/* eslint-disable svelte/prefer-svelte-reactivity -- la fecha solo se lee */
// La cuenta del control de góndola (RF-96): cuántos productos se miraron hoy y cuántos estaban mal. Vive en memoria.
import { SvelteMap } from 'svelte/reactivity'
import { fechaEnAR } from '../../lib/fechaAR'

export function crearRecorrida(ahora: () => Date = () => new Date()) {
  /** Producto y su última respuesta. */
  const vistos = new SvelteMap<number, boolean>()
  let dia = $state('')
  const deHoy = () => dia === fechaEnAR(ahora())

  return {
    sumar(productoId: number, coincide: boolean): void {
      if (!deHoy()) vistos.clear()
      dia = fechaEnAR(ahora())
      vistos.set(productoId, coincide)
    },
    tiene: (productoId: number): boolean => deHoy() && vistos.has(productoId),
    /** «12 controlados · 2 mal»; vacío si no hay ninguno. */
    get texto(): string {
      if (!deHoy() || vistos.size === 0) return ''
      const mal = [...vistos.values()].filter((bien) => !bien).length
      return `${vistos.size === 1 ? '1 controlado' : `${vistos.size} controlados`}${mal === 0 ? '' : ` · ${mal} mal`}`
    },
    /** Entró otra persona. */
    olvidar(): void {
      vistos.clear()
    },
  }
}

export type Recorrida = ReturnType<typeof crearRecorrida>
