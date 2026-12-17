// Pedido de la ventanita del PIN del Dueño (T-DIS-04 tanda 0, decisión 3; RN-21). Un solo pedido a la vez,
// global como teclasVisibles: el modal que necesita el PIN (Ajuste, Devolución, Seña/Envase) o la tecla G llama
// a `pedir` al apretar su botón de confirmar; CajaPC monta UNA `VentanaPin` mientras hay pedido y la registra en
// lib/modalesCaja (bandera `pin`: Esc/Enter actúan sobre ella y la lectura del lector se ignora con error).
// La ventanita solo junta el PIN y llama a `enviar`: el que la abrió lo manda en SU pedido HTTP (misma API,
// misma auditoría) y decide qué pasa después. Nunca se guarda el PIN acá.

/** Qué devuelve `enviar`: listo (se cierra la ventanita) o un error de PIN (queda abierta y se borra lo escrito). */
/** `bloqueado`: el backend respondió `pin_bloqueado`; la ventanita no deja reintentar (solo cerrar). */
export type ResultadoPin = { listo: true } | { errorPin: string; bloqueado?: true; bloqueadoHasta?: Date }

export interface PedidoPin {
  /** Renglón chico del lienzo: «Para hacer un», «Para», «Para devolver». Vacío: no se dibuja (T-PC4-02). */
  para: string
  /** Renglón en negrita: «descuento al ticket», «abrir el cajón», «$4.500». */
  que: string
  /** Manda el PIN en el pedido del que abrió la ventanita. Si tira, el mensaje queda en la ventanita. */
  enviar: (pin: string) => Promise<ResultadoPin>
  /** Se cerró sin terminar (✕, Esc o Alt+V). */
  alCancelar?: () => void
}

function crearVentanaPin() {
  let pedido = $state<PedidoPin | null>(null)
  let enviando = $state(false)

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
    /** Abre la ventanita (si ya hay una abierta, no hace nada y devuelve false). */
    pedir(p: PedidoPin): boolean {
      if (pedido !== null) return false
      enviando = false
      pedido = p
      return true
    },
    fijarEnviando(v: boolean): void {
      enviando = v
    },
    /** Cierre por éxito o por un error que no es de PIN (lo muestra el modal que la abrió). */
    terminar(): void {
      pedido = null
      enviando = false
    },
    /** Cierre sin terminar (✕, Esc o Alt+V): avisa al que la abrió. */
    cancelar(): void {
      if (pedido === null || enviando) return
      const p = pedido
      pedido = null
      p.alCancelar?.()
    },
  }
}

export const ventanaPin = crearVentanaPin()
export type VentanaPinStore = ReturnType<typeof crearVentanaPin>
