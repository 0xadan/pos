// «Cambiar» cliente del panel de fiado (T-DIS-05, tanda 6): la caja (CajaPC) pone en el contexto la acción que
// cierra el cobro, abre «Asignar cliente» (el modal de W) y vuelve al fiado. Va por contexto para no pasar
// la función por ModalCobro. Sin contexto (otra pantalla, pruebas) el botón no se muestra.
import { getContext, setContext } from 'svelte'

const CLAVE = Symbol('cambiarClienteFiado')

export function ponerCambiarClienteFiado(accion: () => void): void {
  setContext(CLAVE, accion)
}

export function tomarCambiarClienteFiado(): (() => void) | null {
  return getContext<(() => void) | undefined>(CLAVE) ?? null
}
