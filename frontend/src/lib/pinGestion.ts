// PIN del Dueño en las pantallas de gestión (T-DIS-06 tanda 0; relevamiento b.12; RN-21). Puro, sin DOM.
// configuracion/ModalPIN.svelte junta el PIN con la ventanita de la caja (marco/VentanaPin) y llama a
// `ejecutarConPin`: el PIN viaja en el MISMO pedido de la pantalla (`accion`), así que la validación y la
// auditoría siguen en el backend. Nunca se guarda el PIN.
import { ErrorApi } from './api'
import { esErrorDePin, type ErrorPinInicial } from './ventanaPin'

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

export type ArranqueDirecto = { tipo: 'terminado' } | { tipo: 'ventana' } | { tipo: 'error'; error: unknown }

/**
 * Dueño verificado (RN-21): corre la acción con `pin: ""` sin pintar la ventanita. Ante cualquier error de PIN refresca
 * el operador y pasa a la ventana; si no es `pin_requerido` (bloqueado, formato…), `alErrorPin` recibe el mensaje para
 * mostrarlo. Cualquier otro error vuelve a la pantalla que lo pidió.
 */
export async function arrancarDirectoGestion(
  accion: (pin: string) => Promise<unknown>,
  alPinRequerido: () => Promise<void>,
  alErrorPin?: (e: ErrorPinInicial) => void,
): Promise<ArranqueDirecto> {
  try {
    await accion('')
    return { tipo: 'terminado' }
  } catch (e) {
    if (e instanceof ErrorApi && esErrorDePin(e.codigo)) {
      await alPinRequerido()
      if (e.codigo !== 'pin_requerido') {
        alErrorPin?.({ mensaje: e.message, bloqueado: e.codigo === 'pin_bloqueado', hasta: e.reintentarEnSeg ? new Date(Date.now() + e.reintentarEnSeg * 1000) : null })
      }
      return { tipo: 'ventana' }
    }
    return { tipo: 'error', error: e }
  }
}
