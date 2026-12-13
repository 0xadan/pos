// Teclas visibles de la caja (T-DIS-02, tanda 1, decisión 6 del Dueño): los atajos viven ocultos
// dentro de los botones y se ven solo con Alt mantenido o con el botón «Teclas». RN-15, RF-27.
// Lógica pura: el componente de la caja engancha keydown/keyup/blur de la ventana y le pasa lo
// mínimo. El store nunca llama preventDefault ni consume el evento: Alt+1…5, Alt+W y Alt+T siguen
// llegando a los atajos.

export interface EventoTeclaVisible {
  key: string
  repeat?: boolean
  altKey?: boolean
  preventDefault?: () => void
}

export interface TeclasVisibles {
  /** mantenido = Alt apretado; fijo = alternado con el botón; visible = mantenido || fijo. */
  readonly estado: { readonly visible: boolean; readonly mantenido: boolean; readonly fijo: boolean }
  alPresionar(ev: EventoTeclaVisible): void
  alSoltar(ev: EventoTeclaVisible): void
  alPerderFoco(): void
  modalAbierto(abierto: boolean): void
  alternar(): void
}

export function crearTeclasVisibles(): TeclasVisibles {
  let mantenido = $state(false)
  let fijo = $state(false)
  let modal = false

  const estado = {
    get visible(): boolean {
      return mantenido || fijo
    },
    get mantenido(): boolean {
      return mantenido
    },
    get fijo(): boolean {
      return fijo
    },
  }

  function apagar(): void {
    mantenido = false
    fijo = false
  }

  return {
    estado,
    alPresionar(ev) {
      if (ev.key === 'Alt') {
        if (ev.repeat || modal) return
        mantenido = true
        return
      }
      // Si se perdió el keyup de Alt (lo tragó el sistema), la próxima tecla sin Alt apaga.
      if (mantenido && ev.altKey === false) mantenido = false
    },
    alSoltar(ev) {
      if (ev.key === 'Alt') mantenido = false
    },
    alPerderFoco: apagar,
    modalAbierto(abierto) {
      modal = abierto
      if (abierto) apagar()
    },
    alternar() {
      if (modal) return
      fijo = !fijo
    },
  }
}

export const teclasVisibles = crearTeclasVisibles()
