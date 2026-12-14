<script lang="ts">
  // PIN del Dueño de las pantallas de gestión (T-DIS-06 tanda 0; relevamiento b.12; RN-21, RN-15). Adaptador:
  // conserva la interfaz de antes (`accion`, `alTerminar`, `aviso`) y muestra la ventanita de la caja
  // (marco/VentanaPin + TecladoNumerico, lienzo PIN 440×640). El PIN viaja en el MISMO pedido de la pantalla
  // (`accion`): la validación y la auditoría siguen en el backend. Error de PIN: queda abierta con el mensaje;
  // otro error: se cierra y lo recibe la pantalla. Enter acepta; Esc, Alt+V o ✕ cancelan (no mientras envía).
  // La lectura del lector la deshace la guarda de ráfaga de la ventanita; la pantalla avisa con `aviso`.
  import { ejecutarConPin, MOTIVO_PIN_POR_DEFECTO, type MotivoPin } from '../../lib/pinGestion'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import type { PedidoPin } from '../../stores/ventanaPin.svelte'
  import VentanaPin from '../marco/VentanaPin.svelte'

  let {
    accion,
    alTerminar,
    aviso = '',
    motivo = MOTIVO_PIN_POR_DEFECTO,
  }: {
    accion: (pin: string) => Promise<unknown>
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
    aviso?: string
    /** Para qué es («Para guardar» / «los datos del comercio»). */
    motivo?: MotivoPin
  } = $props()

  let enviando = $state(false)
  let ventana: { confirmar(): Promise<void> } | undefined = $state()
  // Error que no es de PIN: la ventanita se cierra y la pantalla lo recibe en `alTerminar`.
  let errorPendiente: { error: unknown } | null = null
  let terminado = false

  const pedido: PedidoPin = {
    get para() {
      return motivo.para
    },
    get que() {
      return motivo.que
    },
    enviar: async (pin) => {
      const r = await ejecutarConPin(accion, pin)
      if (r.tipo === 'errorPin') return r.bloqueado ? { errorPin: r.mensaje, bloqueado: true } : { errorPin: r.mensaje }
      if (r.tipo === 'error') errorPendiente = { error: r.error }
      return { listo: true }
    },
  }

  function terminar(): void {
    if (terminado) return
    terminado = true
    const e = errorPendiente
    errorPendiente = null
    alTerminar(e ? { hecho: false, error: e.error } : { hecho: true })
  }

  function cancelar(): void {
    if (enviando || terminado) return
    terminado = true
    alTerminar({ hecho: false })
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.isComposing) return
    if (ev.key === 'Enter') {
      ev.preventDefault()
      void ventana?.confirmar()
    } else if (esTeclaVolver(ev)) {
      usarTecla(ev)
      cancelar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<VentanaPin
  bind:this={ventana}
  {pedido}
  {enviando}
  {aviso}
  onEnviandoChange={(v) => (enviando = v)}
  onTerminar={terminar}
  onCancelar={cancelar}
/>
