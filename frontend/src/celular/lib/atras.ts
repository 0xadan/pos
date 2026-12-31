// El «Atrás» del teléfono cierra lo que está encima (hojas, la pregunta de la espera) sin salir de la pantalla. Hay una
// sola entrada de historial de más mientras haya algo abierto, y se saca cuando se cierra por otro lado.

interface VentanaAtras {
  history: Pick<History, 'state' | 'pushState' | 'back'>
  location: { href: string }
  addEventListener(tipo: 'popstate', oyente: () => void): void
}

export function crearAtras(v: VentanaAtras, luego: (f: () => void) => void = (f) => void setTimeout(f, 0)) {
  const pila: Array<() => void> = []
  /** La dirección en la que se puso la entrada de más; null si no hay. */
  let marca: string | null = null
  /** Hay un «atrás» propio en camino. */
  let propio = false

  const enMarca = () => (v.history.state as { posAtras?: boolean } | null)?.posAtras === true
  function poner(): void {
    if (marca !== null || propio || pila.length === 0) return
    v.history.pushState({ posAtras: true }, '', v.location.href)
    marca = v.location.href
  }
  function volver(): void {
    propio = true
    v.history.back()
  }

  v.addEventListener('popstate', () => {
    if (propio) {
      propio = false
      luego(poner)
    } else if (marca !== null) {
      const fue = !enMarca() && v.location.href === marca
      marca = null
      // Con otra dirección es una navegación, no un «atrás».
      if (fue) pila.at(-1)?.()
      luego(poner)
    } else if (enMarca() && pila.length === 0) {
      volver() // una entrada vieja: se saltea
    }
  })

  return {
    /** Devuelve cómo soltarlo. */
    atrapar(alVolver: () => void): () => void {
      pila.push(alVolver)
      poner()
      return () => {
        const i = pila.lastIndexOf(alVolver)
        if (i < 0) return
        pila.splice(i, 1)
        // Después: si enseguida se abre otra, usa la misma entrada.
        luego(() => {
          if (pila.length > 0 || marca === null) return
          marca = null
          if (enMarca()) volver()
        })
      }
    },
  }
}

/** Mientras se guarda, «atrás» no hace nada: la entrada del historial se vuelve a poner sola. */
export const salvoOcupado = (ocupado: () => boolean, volver: () => void) => (): void => {
  if (!ocupado()) volver()
}

let unico: ReturnType<typeof crearAtras> | undefined

export function atraparAtras(alVolver: () => void): () => void {
  unico ??= crearAtras(window)
  return unico.atrapar(alVolver)
}

/** Sale de la pantalla aunque haya algo abierto encima, que tiene su propia entrada en el historial. */
export function salirDelTodo(): void {
  history.go((history.state as { posAtras?: boolean } | null)?.posAtras === true ? -2 : -1)
}

/** `use:` para un diálogo que no es una Hoja: el «Atrás» del teléfono lo cierra. */
export function cierraConAtras(_nodo: Node, cerrar: () => void): { update(c: () => void): void; destroy(): void } {
  let actual = cerrar
  const soltar = atraparAtras(() => actual())
  return { update: (c) => void (actual = c), destroy: soltar }
}
