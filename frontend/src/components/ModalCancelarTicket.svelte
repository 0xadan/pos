<script lang="ts">
  // Modal para cancelar el ticket en curso con ítems activos (F11; HU-17, RN-21).
  // Pide motivo obligatorio (1..500 caracteres). Modo MODAL 'ignorar' (el lector
  // se ignora). Blindado contra ráfagas del lector con esDeRafaga.
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { esDeRafaga } from '../teclado/lectorDom'

  let {
    enviando = false,
    errorExterno = null,
    onConfirmar,
    onCancelar,
    onLimpiarError,
  }: {
    /** Artículos y total del ticket para «Se borran los N artículos ($X).» (T-DIS-04 tanda 0; carril A). */
    articulos?: number
    totalCentavos?: number
    enviando?: boolean
    errorExterno?: string | null
    onConfirmar: (motivo: string) => Promise<void> | void
    onCancelar: () => void
    onLimpiarError?: () => void
  } = $props()

  const audio = crearAudioWeb()

  let campoMotivo: HTMLInputElement | undefined = $state()
  let motivo = $state('')
  let errorLocal = $state<string | null>(null)

  const errorVisible = $derived(errorLocal ?? errorExterno)

  let enRafaga = false
  let candidatoPrevio: { motivo: string; errorLocal: string | null } | null = null
  let previoALaRafaga: { motivo: string; errorLocal: string | null } | null = null

  function capturar(): { motivo: string; errorLocal: string | null } {
    return { motivo, errorLocal }
  }

  onMount(() => {
    campoMotivo?.focus()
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

  function alEditar(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (enRafaga && previoALaRafaga !== null && !ev.isTrusted && valor === previoALaRafaga.motivo) {
      motivo = previoALaRafaga.motivo
      errorLocal = previoALaRafaga.errorLocal
      enRafaga = false
      previoALaRafaga = null
      candidatoPrevio = null
      return
    }
    motivo = valor
    errorLocal = null
    onLimpiarError?.()
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    const limpio = motivo.trim()
    if (limpio === '') {
      audio.error()
      errorLocal = 'Ingresá el motivo de cancelación.'
      campoMotivo?.focus()
      return
    }
    if ([...limpio].length > 500) {
      audio.error()
      errorLocal = 'El motivo no puede superar 500 caracteres.'
      campoMotivo?.focus()
      return
    }
    errorLocal = null
    onLimpiarError?.()
    await onConfirmar(limpio)
  }
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="w-full max-w-md rounded-xl bg-white p-6 shadow-xl"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-cancelar-ticket"
    tabindex="-1"
    onkeydown={alTeclearModal}
  >
    <h2 id="titulo-cancelar-ticket" class="text-2xl font-bold text-slate-900">Cancelar ticket</h2>
    <p class="mt-1 text-sm text-slate-600">El ticket tiene ítems cargados. Indicá el motivo para registrarlo.</p>

    <div class="mt-4">
      <label class="block text-base font-medium text-slate-700" for="campo-motivo-cancelar">Motivo de cancelación</label>
      <input
        id="campo-motivo-cancelar"
        bind:this={campoMotivo}
        value={motivo}
        oninput={alEditar}
        class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-3 text-lg"
        type="text"
        autocomplete="off"
        spellcheck="false"
        placeholder="Ej: Cliente se olvidó la billetera"
      />
    </div>

    {#if errorVisible}
      <p class="mt-3 font-medium text-red-700" role="alert">{errorVisible}</p>
    {/if}

    <div class="mt-6 flex justify-end gap-3">
      <button
        type="button"
        class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onclick={onCancelar}
      >
        Volver (Esc)
      </button>
      <button
        type="button"
        class="rounded-lg bg-red-700 px-4 py-2.5 text-lg font-semibold text-white hover:bg-red-800 disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onclick={() => void confirmar()}
      >
        {enviando ? 'Cancelando…' : 'Confirmar cancelación (Enter)'}
      </button>
    </div>
  </div>
</div>
