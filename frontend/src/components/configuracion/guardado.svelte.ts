// «Guardar» único de una sección de Configuración (propuesta 0149): cada panel anota qué cambió y cómo se guarda
// (GuardarPanel) y la sección dibuja un solo botón (SeccionConfig), que guarda todo lo cambiado, panel por panel.
import { getContext, setContext } from 'svelte'
import { irA } from '../../stores/ruta.svelte'
import { permitirSalida, quedarse, sinGuardar, type DetalleSinGuardar } from '../../stores/sinGuardar.svelte'
import { GUARDADO, SIN_CAMBIOS } from './comun'

export interface PanelGuardable {
  /** Sin cambios: no hay nada que mandar. */
  readonly inactivo: boolean
  readonly deshabilitado: boolean
  /** Cómo terminó el último guardado; vacíos los dos si se canceló o el error está en su campo. */
  readonly estado: string
  readonly error: string
  guardar: () => Promise<void> | void
}

export class GuardadoSeccion {
  paneles = $state.raw<PanelGuardable[]>([])
  // Al desmontar un panel, Svelte devuelve el valor viejo de `paneles`: la lista de verdad va aparte.
  private anotados: PanelGuardable[] = []
  estado = $state('')
  error = $state('')
  guardando = $state(false)

  get cambiado(): boolean {
    return this.paneles.some((p) => !p.inactivo)
  }

  get deshabilitado(): boolean {
    return this.guardando || this.paneles.some((p) => p.deshabilitado)
  }

  /** Guarda todo lo cambiado; false si algo quedó sin guardar (error, o se canceló el PIN). */
  async guardarTodo(): Promise<boolean> {
    await this.guardar()
    return this.error === '' && !this.cambiado
  }

  anotar(p: PanelGuardable): () => void {
    this.anotados.push(p)
    this.paneles = [...this.anotados]
    return () => {
      this.anotados = this.anotados.filter((x) => x !== p)
      this.paneles = [...this.anotados]
    }
  }

  /** Guarda en orden lo que cambió. Se detiene en el primero que no se pudo: lo ya guardado queda guardado. */
  async guardar(): Promise<void> {
    if (this.deshabilitado) return
    this.estado = ''
    this.error = ''
    this.guardando = true
    try {
      let estado = ''
      for (const p of [...this.paneles]) {
        if (p.inactivo) continue
        await p.guardar()
        if (p.error !== '' || p.estado === '') {
          this.error = p.error
          return
        }
        if (estado === '' || estado === SIN_CAMBIOS) estado = p.estado
      }
      this.estado = estado || GUARDADO
    } finally {
      this.guardando = false
    }
  }
}

/**
 * Lo que «Hay cambios sin guardar» (stores/sinGuardar) ofrece al salir de Configuración: sin la lista de cambios, con
 * «Guardar y salir». La pregunta se cierra antes de guardar: la ventana del PIN tiene que quedar arriba.
 */
export function detalleDeSalida(nombre: string, guardar: () => Promise<boolean>, ir: (destino: string) => void = irA): DetalleSinGuardar {
  return {
    nombre,
    cambios: [],
    guardar: async () => {
      const destino = sinGuardar.destino
      quedarse()
      if ((await guardar()) && destino !== null) {
        permitirSalida(destino)
        ir(destino)
      }
      return false
    },
  }
}

const CLAVE = Symbol('guardado de la sección')
export const crearGuardado = (): GuardadoSeccion => setContext(CLAVE, new GuardadoSeccion())
export const usarGuardado = (): GuardadoSeccion | undefined => getContext(CLAVE)
