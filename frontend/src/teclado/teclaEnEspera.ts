// Tecla apretada mientras la caja todavía no sabe el turno o el mapa de teclas
// (RF-20, RN-15): se guarda la última y se vuelve a evaluar al terminar de
// cargar, para que F no se pierda. Una ráfaga del lector no se guarda. Pura, sin DOM.

export interface TeclaApretada {
  key: string
  altKey: boolean
  ctrlKey: boolean
  metaKey: boolean
  repeat: boolean
}

export interface TeclaEnEspera<T extends TeclaApretada> {
  anotar(ev: T, enRafaga: boolean): void
  /** La guardada (o null); la olvida. */
  tomar(): T | null
}

export function crearTeclaEnEspera<T extends TeclaApretada>(): TeclaEnEspera<T> {
  let guardada: T | null = null
  return {
    anotar(ev, enRafaga) {
      if (ev.key === 'Shift' || ev.repeat) return
      // Cualquier otra tecla (Esc, una lectura, un atajo con modificador) descarta la anterior.
      const suelta = ev.key.length === 1 && !ev.altKey && !ev.ctrlKey && !ev.metaKey
      guardada = suelta && !enRafaga ? ev : null
    },
    tomar() {
      const t = guardada
      guardada = null
      return t
    },
  }
}
