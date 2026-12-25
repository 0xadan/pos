// «Conviene hacer un retiro.» (RF-20, HU-18; propuesta 0135). El servidor responde solo sí o no, y se le pregunta
// únicamente con el Dueño verificado, la caja abierta y ninguna ventana encima: nunca antes de cerrar la venta. La X lo
// saca por una hora (en memoria: no queda rastro que el Cajero pueda ver). Si la consulta falla, no se muestra nada.
import { crearClienteCaja } from '../lib/cajaApi'
import { api } from './sesion.svelte'

export const HORA_MS = 3_600_000

export interface CondicionesAvisoRetiro {
  /** null: sin caja abierta. */
  turnoId: number | null
  dueno: boolean
  /** Hay una ventana abierta (el cobro, un retiro…): se pregunta al cerrarse. */
  ocupada: boolean
}

export function crearEstadoAvisoRetiro(pedir: () => Promise<boolean>) {
  let conviene = $state(false)
  let cerrado = $state(false)
  let puede = false
  let ultimoTurno: number | null = null
  let pedido = 0
  let vuelta: ReturnType<typeof setTimeout> | undefined

  function reabrir(): void {
    clearTimeout(vuelta)
    cerrado = false
  }

  function preguntar(): void {
    const mio = ++pedido
    void pedir()
      .catch(() => null)
      .then((si) => {
        if (mio !== pedido) return
        conviene = si === true
        // La X vale mientras siga lleno: si bajó y se vuelve a llenar, avisa de nuevo.
        if (si === false) reabrir()
      })
  }

  return {
    get visible(): boolean {
      return conviene && !cerrado
    },
    /** Cambió algo que puede mover la respuesta (turno, operador, una ventana que se cerró, la configuración). */
    actualizar(c: CondicionesAvisoRetiro): void {
      puede = c.dueno && c.turnoId !== null && !c.ocupada
      if (c.turnoId !== null && c.turnoId !== ultimoTurno) {
        ultimoTurno = c.turnoId
        reabrir()
      }
      if (!c.dueno || c.turnoId === null) conviene = false
      // Lo que esté en camino es de antes de este cambio.
      pedido++
      if (puede) preguntar()
    },
    /** La X: vuelve en una hora si sigue igual. */
    cerrar(): void {
      clearTimeout(vuelta)
      cerrado = true
      vuelta = setTimeout(() => {
        cerrado = false
        conviene = false
        if (puede) preguntar()
      }, HORA_MS)
    },
  }
}

const caja = crearClienteCaja(api)
export const avisoRetiro = crearEstadoAvisoRetiro(() => caja.convieneRetiro())
