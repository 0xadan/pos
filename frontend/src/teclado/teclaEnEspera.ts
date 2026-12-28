// Tecla apretada mientras la caja todavía no sabe el turno o el mapa de teclas
// (RF-20, RN-15): se guarda la última y se vuelve a evaluar al terminar de
// cargar, para que F (y Alt+T, Alt+E, Alt+Z, U: N-29) no se pierdan. Una ráfaga
// del lector no se guarda y la guardada vence a los 3 s. Pura, sin DOM.

/**
 * Las acciones que se ejecutan al terminar de cargar si su tecla se apretó antes: las que andan con o sin turno y no
 * tocan el ticket. Ninguna otra espera: una tecla que agrega, cobra o cancela no se ejecuta sola más tarde.
 */
export const ACCIONES_QUE_ESPERAN: ReadonlySet<string> = new Set([
  'abrir_modal', 'abrir_consultar_ventas', 'abrir_etiquetas', 'abrir_informe_ventas', 'abrir_operador',
])

export const VIGENCIA_TECLA_MS = 3000

export interface TeclaApretada {
  key: string
  altKey: boolean
  ctrlKey: boolean
  metaKey: boolean
  repeat: boolean
}

export interface TeclaEnEspera<T extends TeclaApretada> {
  anotar(ev: T, enRafaga: boolean): void
  /** La guardada (o null si no hay o venció); la olvida. */
  tomar(): T | null
  descartar(): void
}

export function crearTeclaEnEspera<T extends TeclaApretada>(ahora: () => number = () => performance.now()): TeclaEnEspera<T> {
  let guardada: T | null = null
  let desde = 0
  return {
    anotar(ev, enRafaga) {
      if (ev.key === 'Shift' || ev.repeat) return
      // Cualquier otra tecla (Esc, una lectura, un atajo con Ctrl o Meta) descarta la anterior.
      const suelta = ev.key.length === 1 && !ev.ctrlKey && !ev.metaKey
      guardada = suelta && !enRafaga ? ev : null
      desde = ahora()
    },
    tomar() {
      const t = ahora() - desde > VIGENCIA_TECLA_MS ? null : guardada
      guardada = null
      return t
    },
    descartar() {
      guardada = null
    },
  }
}
