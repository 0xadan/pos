// Guardado automático del borrador del pedido (RF-90, HU-14). Sin DOM: la pantalla llama a `cambiar` con la foto
// completa del pedido; acá se espera 400 ms, hay un solo PUT en vuelo y gana lo último. Plan T-PC6-02, tanda 1.

export type EstadoGuardado = 'guardado' | 'guardando' | 'error'

export interface OpcionesGuardado<R> {
  /** Espera tras el último cambio. */
  esperaMs?: number
  alEstado?(estado: EstadoGuardado): void
  /** Respuesta del PUT. `hayCambiosNuevos`: hubo cambios locales más nuevos; entonces solo se pisan campos del servidor. */
  alGuardar?(respuesta: R, hayCambiosNuevos: boolean): void
  alError?(error: unknown): void
}

export interface Guardado<E> {
  cambiar(estado: E): void
  /** Manda ya lo pendiente y espera el PUT. true si quedó todo guardado. */
  vaciar(): Promise<boolean>
  /** Descarta lo pendiente y apaga el timer; ignora la respuesta de lo que esté en vuelo. */
  cancelar(): void
  readonly estado: EstadoGuardado
  readonly pendiente: boolean
}

export function crearGuardado<E, R = unknown>(put: (estado: E) => Promise<R>, op: OpcionesGuardado<R> = {}): Guardado<E> {
  const espera = op.esperaMs ?? 400
  let pendiente: { valor: E } | null = null
  let timer: ReturnType<typeof setTimeout> | null = null
  let enVuelo: Promise<void> | null = null
  let tocaDespues = false
  let generacion = 0
  let estado: EstadoGuardado = 'guardado'

  function poner(e: EstadoGuardado): void {
    if (estado === e) return
    estado = e
    op.alEstado?.(e)
  }

  function apagarTimer(): void {
    if (timer !== null) clearTimeout(timer)
    timer = null
  }

  function enviar(): void {
    if (pendiente === null) return
    if (enVuelo !== null) {
      tocaDespues = true
      return
    }
    const foto = pendiente
    pendiente = null
    const mia = generacion
    const vuelo = put(foto.valor).then(
      (r) => {
        if (mia !== generacion) return
        op.alGuardar?.(r, pendiente !== null)
        if (pendiente === null) poner('guardado')
      },
      (e: unknown) => {
        if (mia !== generacion) return
        // Lo que falló se guarda para reintentar, salvo que ya haya una foto más nueva.
        if (pendiente === null) pendiente = foto
        poner('error')
        op.alError?.(e)
      },
    )
    enVuelo = vuelo.then(() => {
      enVuelo = null
      if (tocaDespues && estado !== 'error') {
        tocaDespues = false
        if (timer === null) enviar()
      }
      tocaDespues = false
    })
  }

  return {
    cambiar(e) {
      pendiente = { valor: e }
      poner('guardando')
      apagarTimer()
      timer = setTimeout(() => {
        timer = null
        enviar()
      }, espera)
    },
    async vaciar() {
      apagarTimer()
      while (true) {
        if (enVuelo !== null) {
          await enVuelo
          continue
        }
        if (pendiente === null) return estado !== 'error'
        const antes = pendiente
        enviar()
        if (enVuelo !== null) await enVuelo
        // Si falló, lo pendiente sigue ahí: no se insiste en bucle.
        if (estado === 'error' && pendiente === antes) return false
      }
    },
    cancelar() {
      apagarTimer()
      pendiente = null
      tocaDespues = false
      generacion++
      poner('guardado')
    },
    get estado() {
      return estado
    },
    get pendiente() {
      return pendiente !== null
    },
  }
}
