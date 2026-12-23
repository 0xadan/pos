// Vigía de cambios de una ficha (guía §9, stores/sinGuardar): marca «con cambios» cuando el Dueño escribe o elige algo
// en el formulario (eventos de verdad, no lo que la pantalla escribe sola al calcular) y se limpia al cargar o guardar.

export interface Vigia {
  /** Acción de Svelte para el formulario o el contenedor de la ficha. */
  vigilar: (nodo: HTMLElement) => { destroy: () => void }
  limpiar: () => void
  readonly sucio: boolean
}

export function crearVigia(): Vigia {
  let sucio = false
  const marcar = (ev: Event): void => {
    // Un buscador dentro de la ficha no cambia nada que se guarde, y lo marcado `data-sin-vigia` se guarda por su
    // cuenta (los códigos del producto se agregan al toque, sin el Guardar de la ficha).
    if (!ev.isTrusted || !(ev.target instanceof Element)) return
    if (ev.target instanceof HTMLInputElement && ev.target.type === 'search') return
    if (ev.target.closest('[data-sin-vigia]') !== null) return
    sucio = true
  }
  return {
    vigilar(nodo) {
      nodo.addEventListener('input', marcar)
      nodo.addEventListener('change', marcar)
      return {
        destroy() {
          nodo.removeEventListener('input', marcar)
          nodo.removeEventListener('change', marcar)
        },
      }
    },
    limpiar() {
      sucio = false
    },
    get sucio() {
      return sucio
    },
  }
}
