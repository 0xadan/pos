// PIN del Dueño en las pantallas de gestión (T-DIS-06 tanda 0; relevamiento b.12; RN-21). Puro, sin DOM.
// configuracion/ModalPIN.svelte junta el PIN con la ventanita de la caja (marco/VentanaPin) y llama a
// `ejecutarConPin`: el PIN viaja en el MISMO pedido de la pantalla (`accion`), así que la validación y la
// auditoría siguen en el backend. Nunca se guarda el PIN.
import { ErrorApi } from './api'
import { esErrorDePin } from './ventanaPin'

/** Renglones «para qué es» de la ventanita (lienzo PIN: «Para hacer un» / «descuento al ticket»). */
export interface MotivoPin {
  para: string
  que: string
}

export const MOTIVO_PIN_POR_DEFECTO: MotivoPin = { para: 'Para guardar', que: 'los cambios' }

export type DesenlacePin = { tipo: 'hecho' } | { tipo: 'errorPin'; mensaje: string; bloqueado?: true } | { tipo: 'error'; error: unknown }

/** Corre la acción con el PIN. Error de PIN: la ventanita queda abierta; otro error: vuelve a la pantalla. */
export async function ejecutarConPin(accion: (pin: string) => Promise<unknown>, pin: string): Promise<DesenlacePin> {
  try {
    await accion(pin)
    return { tipo: 'hecho' }
  } catch (e) {
    if (e instanceof ErrorApi && esErrorDePin(e.codigo)) {
      return e.codigo === 'pin_bloqueado' ? { tipo: 'errorPin', mensaje: e.message, bloqueado: true } : { tipo: 'errorPin', mensaje: e.message }
    }
    return { tipo: 'error', error: e }
  }
}
