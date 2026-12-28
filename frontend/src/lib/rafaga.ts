// T-DIS-01 Tanda 1. RN-15, ADR-0013, F6: una ráfaga del lector dentro de un campo
// se deshace al volver el valor al previo. Sin runas: el estado vive en la clausura.

export interface OpcionesGuardaRafaga<S> {
  /** Copia del estado del formulario ahora. */
  capturar: () => S
  /** Vuelca `previo` al formulario. */
  aplicar: (previo: S) => void
  esDeRafaga: (ev: KeyboardEvent) => boolean
}

export interface GuardaRafaga<S> {
  alTeclear(ev: KeyboardEvent): void
  restaurarSi(ev: Event, coincide: (previo: S) => boolean): boolean
}

export function crearGuardaRafaga<S>(op: OpcionesGuardaRafaga<S>): GuardaRafaga<S> {
  let enRafaga = false
  let candidato: S | null = null
  let previo: S | null = null

  return {
    alTeclear(ev) {
      if (op.esDeRafaga(ev)) {
        if (!enRafaga) {
          enRafaga = true
          previo = candidato ?? op.capturar()
        }
      } else if (ev.key !== 'Shift') {
        enRafaga = false
        previo = null
        candidato =
          ev.key.length === 1 && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !ev.repeat ? op.capturar() : null
      }
    },
    restaurarSi(ev, coincide) {
      if ((ev as InputEvent).inputType === 'insertText') return false // la coma de teclado/comaNumerica
      if (!enRafaga || previo === null || ev.isTrusted || !coincide(previo)) return false
      const p = previo
      op.aplicar(p)
      enRafaga = false
      previo = null
      candidato = null
      return true
    },
  }
}
