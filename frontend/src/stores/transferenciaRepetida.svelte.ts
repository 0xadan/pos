// La pregunta «¿Es la misma transferencia?» de la caja (RN-03, T-NUE-154). Una a la vez, como la del PIN: el cobro la
// abre y espera la respuesta; CajaPC la dibuja y Esc la cierra.
import type { TransferenciaParecida } from '../lib/transferenciaRepetida'

export interface PreguntaRepetida {
  parecidas: TransferenciaParecida[]
  montoCentavos: number | null
}

function crearTransferenciaRepetida() {
  let pregunta = $state.raw<PreguntaRepetida | null>(null)
  let responder: ((esOtra: boolean) => void) | null = null

  function cerrar(esOtra: boolean): void {
    const r = responder
    pregunta = null
    responder = null
    r?.(esOtra)
  }

  return {
    get pregunta(): PreguntaRepetida | null {
      return pregunta
    },
    get abierta(): boolean {
      return pregunta !== null
    },
    /** `true` si se dijo que es otra. Con una pregunta ya abierta contesta que no. */
    preguntar(p: PreguntaRepetida): Promise<boolean> {
      if (pregunta !== null) return Promise.resolve(false)
      pregunta = p
      return new Promise((r) => (responder = r))
    },
    esOtra: () => cerrar(true),
    esLaMisma: () => cerrar(false),
  }
}

export const transferenciaRepetida = crearTransferenciaRepetida()
