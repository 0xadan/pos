// PIN del Dueño dentro de la misma ventana (láminas I-Conflicto-de-numero e I-Corregir-y-reenviar; RN-21). El PIN viaja
// en el MISMO pedido de la pantalla y nunca se guarda. Dueño verificado: no se pide (pin vacío) salvo que el backend
// conteste un error de PIN. La ráfaga del lector la deshace el detector de la pantalla (RN-15).
import { ErrorApi } from '../../lib/api'
import { esErrorDePin, pinDirecto, pinListo } from '../../lib/ventanaPin'
import { operador } from '../../stores/operador.svelte'

export type ResultadoEnvio = { hecho: true } | { hecho: false; error: unknown }

export function crearPinInline() {
  // El backend lo pidió igual: se muestra aunque la pantalla crea al Dueño verificado.
  let exigido = $state(false)
  const oculto = $derived(!exigido && pinDirecto(operador.operador))
  let pin = $state('')
  let error = $state<string | null>(null)
  let bloqueado = $state(false)
  let enviando = $state(false)

  return {
    get oculto() {
      return oculto
    },
    get pin() {
      return pin
    },
    set pin(v: string) {
      pin = v
      error = null
    },
    get error() {
      return error
    },
    get bloqueado() {
      return bloqueado
    },
    get enviando() {
      return enviando
    },
    /** null = la ventana queda abierta (falta el PIN, PIN mal o ya se está enviando). */
    async enviar(accion: (pin: string) => Promise<unknown>): Promise<ResultadoEnvio | null> {
      if (enviando || bloqueado) return null
      if (!oculto && !pinListo(pin)) {
        error = 'Escribí el PIN del Dueño.'
        return null
      }
      enviando = true
      error = null
      try {
        await accion(oculto ? '' : pin)
        return { hecho: true }
      } catch (e) {
        if (!(e instanceof ErrorApi && esErrorDePin(e.codigo))) return { hecho: false, error: e }
        if (oculto) {
          exigido = true
          await operador.alPinRequerido()
        }
        pin = ''
        if (e.codigo !== 'pin_requerido') error = e.message
        bloqueado = e.codigo === 'pin_bloqueado'
        return null
      } finally {
        enviando = false
      }
    },
  }
}

export type PinInline = ReturnType<typeof crearPinInline>
