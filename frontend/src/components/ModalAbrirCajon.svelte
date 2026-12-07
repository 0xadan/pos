<script lang="ts">
  // Modal para abrir el cajón sin venta (G; RF-39, RN-15, RN-21).
  // Pide PIN del Dueño, opera en modo MODAL 'ignorar' (funciona con o sin turno)
  // y está blindado contra ráfagas del lector con esDeRafaga.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteDevoluciones } from '../lib/devolucionesApi'
  import { api } from '../stores/sesion.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'

  let {
    onAbierto,
    onEnviandoChange,
    onCerrar,
  }: {
    onAbierto: () => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const devolucionesApi = crearClienteDevoluciones(api)
  const audio = crearAudioWeb()

  let campoPin: HTMLInputElement | undefined = $state()
  let pin = $state('')
  let enviando = $state(false)
  let error = $state<string | null>(null)

  let enRafaga = false
  let candidatoPrevio: { pin: string; error: string | null } | null = null
  let previoALaRafaga: { pin: string; error: string | null } | null = null

  function capturar(): { pin: string; error: string | null } {
    return { pin, error }
  }

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoPin?.focus()
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  function alTeclearModal(ev: KeyboardEvent): void {
    if (esDeRafaga(ev)) {
      if (!enRafaga) {
        enRafaga = true
        previoALaRafaga = candidatoPrevio ?? capturar()
      }
    } else if (ev.key !== 'Shift') {
      enRafaga = false
      previoALaRafaga = null
      candidatoPrevio =
        ev.key.length === 1 && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !ev.repeat ? capturar() : null
    }
  }

  function alEditarPin(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (enRafaga && previoALaRafaga !== null && !ev.isTrusted && valor === previoALaRafaga.pin) {
      pin = previoALaRafaga.pin
      error = previoALaRafaga.error
      enRafaga = false
      previoALaRafaga = null
      candidatoPrevio = null
      return
    }
    pin = valor
    error = null
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    const limpio = pin.trim()
    if (limpio === '') {
      audio.error()
      error = 'Ingresá el PIN del Dueño.'
      campoPin?.focus()
      return
    }
    enviando = true
    onEnviandoChange?.(true)
    error = null
    try {
      await devolucionesApi.abrirCajon(limpio)
      onAbierto()
    } catch (e) {
      audio.error()
      error = mensajeError(e)
      campoPin?.focus()
    } finally {
      enviando = false
      onEnviandoChange?.(false)
    }
  }
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="w-full max-w-md rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-abrir-cajon"
    tabindex="-1"
    onkeydown={alTeclearModal}
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id="titulo-abrir-cajon" class="text-2xl font-bold text-slate-900">Abrir cajón</h2>
      <span class="text-sm text-slate-500">Enter abrir · Esc cerrar</span>
    </div>

    {#if error}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
    {/if}

    <div class="mt-4">
      <label class="block text-base font-medium text-slate-700" for="abrir-cajon-pin">PIN del Dueño</label>
      <input
        id="abrir-cajon-pin"
        bind:this={campoPin}
        value={pin}
        oninput={alEditarPin}
        class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-2.5 text-lg"
        type="password"
        inputmode="numeric"
        autocomplete="off"
      />
    </div>

    <div class="mt-6 flex justify-end gap-3">
      <button
        type="button"
        class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onclick={onCerrar}
      >
        Cancelar (Esc)
      </button>
      <button
        type="button"
        class="rounded-lg bg-slate-900 px-4 py-2.5 text-lg font-semibold text-white disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onclick={() => void confirmar()}
      >
        {enviando ? 'Abriendo…' : 'Abrir cajón (Enter)'}
      </button>
    </div>
  </div>
</div>
