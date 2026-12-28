// Pedido de la ventanita del PIN del Dueño (T-DIS-04 tanda 0, decisión 3; RN-21). Un solo pedido a la vez,
// global como teclasVisibles: el modal que necesita el PIN (Ajuste, Devolución, Seña/Envase) o la tecla G llama
// a `pedir` al apretar su botón de confirmar; CajaPC monta UNA `VentanaPin` mientras hay pedido y la registra en
// teclado/modalesCaja (bandera `pin`: Esc/Enter actúan sobre ella y la lectura del lector se ignora con error).
// La ventanita solo junta el PIN y llama a `enviar`: el que la abrió lo manda en SU pedido HTTP (misma API,
// misma auditoría) y decide qué pasa después. Nunca se guarda el PIN acá.

/** Qué devuelve `enviar`: listo (se cierra la ventanita) o un error de PIN (queda abierta y se borra lo escrito). */
/** `bloqueado`: el backend respondió `pin_bloqueado`; la ventanita no deja reintentar (solo cerrar). */
/** `requerido`: el backend contestó `pin_requerido` (el «verificado» ya no vale; T-PC4-02). */
export type ResultadoPin = { listo: true } | { errorPin: string; bloqueado?: true; bloqueadoHasta?: Date; requerido?: true }

export interface PedidoPin {
  /** Renglón chico del lienzo: «Para hacer un», «Para», «Para devolver». Vacío: no se dibuja (T-PC4-02). */
  para: string
  /** Renglón en negrita: «descuento al ticket», «abrir el cajón», «$4.500». */
  que: string
  /** Ventanas de la caja (T-PC4-02): una sola línea en vez de `para` y `que` («Descuento al ticket»). */
  linea?: string
  /** Manda el PIN en el pedido del que abrió la ventanita. Si tira, el mensaje queda en la ventanita. */
  enviar: (pin: string) => Promise<ResultadoPin>
  /** Se cerró sin terminar (✕, Esc o Alt+V). */
  alCancelar?: () => void
  /** Permiso con el que un Cajero hace esto sin el PIN del Dueño (ADR 0087); sin él, se le pide siempre. */
  permiso?: keyof PermisosCajero
  /** En modo directo (sin ventana): un error que no es de PIN llega acá en vez de quedar en la ventanita. */
  alErrorDirecto?: (e: unknown) => void
}

import type { PermisosCajero } from '../lib/configuracionPanelesApi'
import { arrancarPin, pinDirecto, sinPinPara, type ArranquePin, type ErrorPinInicial } from '../lib/ventanaPin'
import { operador } from './operador.svelte'

function crearVentanaPin() {
  let pedido = $state.raw<PedidoPin | null>(null)
  let enviando = $state(false)
  /** Modo directo (Dueño verificado o Cajero con el permiso): hay pedido pero la ventanita no se pinta. */
  let oculta = $state(false)
  /** Error de PIN con que abre la ventanita tras el modo directo (bloqueado, formato…); null = abre vacía. */
  let errorDirecto = $state.raw<ErrorPinInicial | null>(null)

  // RN-21: con el Dueño verificado, o un Cajero con el permiso, el PIN no se pide: se manda `pin: ""` y solo se muestra la ventanita si el
  // backend contesta `pin_requerido` (después de refrescar el operador).
  async function arrancarDirecto(p: PedidoPin): Promise<void> {
    enviando = true
    let r: ArranquePin
    try {
      r = await arrancarPin((pin) => p.enviar(pin), true, () => operador.alPinRequerido(), (e) => (errorDirecto = e))
    } catch (e) {
      if (pedido === p) {
        pedido = null
        oculta = false
        enviando = false
      }
      p.alErrorDirecto?.(e)
      return
    }
    if (pedido !== p) return
    if (r === 'terminado') {
      pedido = null
      oculta = false
      enviando = false
      return
    }
    oculta = false
    enviando = false
  }

  return {
    get pedido(): PedidoPin | null {
      return pedido
    },
    get abierta(): boolean {
      return pedido !== null
    },
    /** La ventanita espera la respuesta del backend (bloquea Esc y las teclas de la caja). */
    get enviando(): boolean {
      return enviando
    },
    /** La ventanita no se pinta (modo directo). */
    get oculta(): boolean {
      return oculta
    },
    get errorDirecto(): ErrorPinInicial | null {
      return errorDirecto
    },
    /** Abre la ventanita (si ya hay una abierta, no hace nada y devuelve false). */
    pedir(p: PedidoPin): boolean {
      if (pedido !== null) return false
      enviando = false
      errorDirecto = null
      pedido = p
      if (p.permiso ? sinPinPara(operador.operador, operador.estado.permisos, p.permiso) : pinDirecto(operador.operador)) {
        oculta = true
        void arrancarDirecto(p)
      }
      return true
    },
    fijarEnviando(v: boolean): void {
      enviando = v
    },
    /** Cierre por éxito o por un error que no es de PIN (lo muestra el modal que la abrió). */
    terminar(): void {
      pedido = null
      enviando = false
      oculta = false
    },
    /** Cierre sin terminar (✕, Esc o Alt+V): avisa al que la abrió. */
    cancelar(): void {
      if (pedido === null || enviando) return
      const p = pedido
      pedido = null
      oculta = false
      p.alCancelar?.()
    },
  }
}

export const ventanaPin = crearVentanaPin()
