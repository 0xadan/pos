<script lang="ts">
  // Pide el PIN del Dueño para un cambio de Configuración (RN-21). Con PIN
  // incorrecto sigue abierto; otro error lo recibe la sección. El lector se
  // ignora en la vista (RN-15). T-PC1-24.
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import { teclado } from '../../stores/teclado.svelte'
  import { idDeEvento } from '../../teclado/mapa'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, CLASE_CAMPO } from './comun'

  let {
    accion,
    alTerminar,
    aviso = '',
  }: {
    accion: (pin: string) => Promise<unknown>
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
    aviso?: string
  } = $props()

  const audio = crearAudioWeb()
  let campo: HTMLInputElement | undefined = $state()
  let pin = $state('')
  let enviando = $state(false)
  let error = $state('')

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campo?.focus()
    return () => {
      queueMicrotask(() => {
        if (previo?.isConnected && document.activeElement === document.body) previo.focus()
      })
    }
  })

  async function confirmar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (enviando) return
    if (pin.trim() === '') {
      audio.error()
      error = 'Ingresá el PIN del Dueño.'
      return
    }
    enviando = true
    error = ''
    try {
      await accion(pin.trim())
      alTerminar({ hecho: true })
    } catch (e) {
      if (e instanceof ErrorApi && (e.codigo === 'pin_incorrecto' || e.codigo === 'pin_formato')) {
        audio.error()
        error = e.message
        pin = ''
        campo?.focus()
      } else {
        alTerminar({ hecho: false, error: e })
      }
    } finally {
      enviando = false
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    const volver = teclado.estado.config?.atajos.find((a) => a.accion === 'volver')?.tecla ?? 'Alt+V'
    const id = idDeEvento(ev)
    if ((id === 'Esc' || id === volver) && !enviando) {
      ev.preventDefault()
      alTerminar({ hecho: false })
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="w-full max-w-md rounded-xl bg-white p-6 shadow-xl"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-pin-dueno"
    tabindex="-1"
  >
    <h2 id="titulo-pin-dueno" class="text-2xl font-bold text-slate-900">PIN del Dueño</h2>
    {#if error || aviso}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error || aviso}</p>
    {/if}
    <form onsubmit={confirmar}>
      <label class="mt-4 block font-medium text-slate-700">
        PIN
        <input bind:this={campo} bind:value={pin} class={CLASE_CAMPO} type="password" inputmode="numeric" autocomplete="off" />
      </label>
      <div class="mt-6 flex justify-end gap-3">
        <button type="button" class={CLASE_BOTON_SUAVE} disabled={enviando} onclick={() => alTerminar({ hecho: false })}>Cancelar</button>
        <button type="submit" class={CLASE_BOTON} disabled={enviando}>Confirmar</button>
      </div>
    </form>
  </div>
</div>
