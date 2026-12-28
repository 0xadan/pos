// Números y Enter en la lista de «Tickets en espera» (RF-02, RN-15, CP-98; propuesta 0138). Un número suelto retoma el
// ticket de esa fila, pero el primer dígito de una lectura del lector llega igual que uno tecleado: por eso espera
// demoraNumeroMs y la tecla siguiente lo cancela. El Enter pegado a otra tecla (menos del umbral) es del lector aunque
// el código sea corto y el detector no lo tome por lectura: se traga. Pura, sin DOM.

/** Más que el umbral del lector (50 ms, configurable), con lugar para una PC cargada; a mano no se nota. */
export const DEMORA_NUMERO_MS = 150
const MARGEN_MS = 100
export const demoraNumeroMs = (umbralMs: number): number => Math.max(DEMORA_NUMERO_MS, umbralMs + MARGEN_MS)

interface Tecla {
  key: string
  altKey: boolean
  ctrlKey: boolean
  metaKey: boolean
  repeat: boolean
  timeStamp: number
}

export interface TeclasListaEspera {
  /** Se llama con cada tecla mientras la ventana está abierta, antes de decidir qué hace. true: la tecla no hace nada. */
  tragar(ev: Tecla): boolean
  /** Deja un número pendiente: `hacer` corre si no llega otra tecla antes de la demora. */
  numero(hacer: () => void): void
}

export function crearTeclasListaEspera(umbralMs: () => number): TeclasListaEspera {
  let ultima: number | null = null
  let pendiente: ReturnType<typeof setTimeout> | null = null

  function cancelar(): void {
    if (pendiente !== null) clearTimeout(pendiente)
    pendiente = null
  }

  return {
    tragar(ev) {
      if (ev.repeat || ev.key === 'Shift') return false
      if (ev.key === 'Enter') {
        const delLector = ultima !== null && ev.timeStamp - ultima < umbralMs()
        ultima = null
        if (delLector) cancelar()
        return delLector || pendiente !== null
      }
      cancelar()
      ultima = ev.key.length === 1 && !ev.altKey && !ev.ctrlKey && !ev.metaKey ? ev.timeStamp : null
      return false
    },
    numero(hacer) {
      cancelar()
      pendiente = setTimeout(() => {
        pendiente = null
        hacer()
      }, demoraNumeroMs(umbralMs()))
    },
  }
}
