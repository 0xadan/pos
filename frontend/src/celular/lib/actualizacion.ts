// RF-23: versión nueva de la app. Si está esperando al abrir se aplica sola; en uso, solo avisa «Actualizar».

export interface TrabajadorMinimo extends EventTarget {
  readonly state: string
  postMessage(mensaje: unknown): void
}

export interface RegistroMinimo extends EventTarget {
  readonly waiting: TrabajadorMinimo | null
  readonly installing: TrabajadorMinimo | null
  update(): Promise<unknown>
}

export interface ContenedorMinimo extends EventTarget {
  readonly controller: unknown
}

export function crearActualizacion(op: {
  registro: RegistroMinimo
  contenedor: ContenedorMinimo
  recargar: () => void
  alDisponible: () => void
}) {
  let pedida = false
  let recargada = false
  let version: string | null = null

  function actualizar(): void {
    const t = op.registro.waiting
    if (t === null) return
    pedida = true
    t.postMessage({ tipo: 'activar' })
  }

  // Sin controlador es la primera instalación: no hay nada viejo que reemplazar.
  function seguir(t: TrabajadorMinimo | null): void {
    t?.addEventListener('statechange', () => {
      if (t.state === 'installed' && op.contenedor.controller) op.alDisponible()
    })
  }

  op.contenedor.addEventListener('controllerchange', () => {
    if (!pedida || recargada) return
    recargada = true
    op.recargar()
  })
  op.registro.addEventListener('updatefound', () => seguir(op.registro.installing))
  if (op.contenedor.controller) {
    if (op.registro.waiting !== null) actualizar()
    else seguir(op.registro.installing)
  }

  return {
    actualizar,
    /** La versión del «hola» del WebSocket: si cambia, se busca la app nueva. */
    alSaludo(nueva: string): void {
      if (version !== null && nueva !== version) void op.registro.update().catch(() => {})
      version = nueva
    },
  }
}

export type Actualizacion = ReturnType<typeof crearActualizacion>
