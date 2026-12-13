<script lang="ts">
  // Paso del PIN del Dueño (fiado sobre el límite, RN-21): solo presentación.
  interface Props {
    cliente: { nombre: string } | null
    textoPin: string
    enviando: boolean
    campoPin?: HTMLInputElement | undefined
    onEditar: (ev: Event) => void
    onVolver: () => void
    onCancelar: () => void
    onConfirmar: () => void
  }
  let { cliente, textoPin, enviando, campoPin = $bindable(), onEditar, onVolver, onCancelar, onConfirmar }: Props = $props()
</script>

<div class="mt-4 space-y-4" data-testid="cobro-pin">
  <div class="rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-amber-900">
    <p class="font-semibold">Autorización requerida</p>
    <p class="text-sm">
      El fiado supera el límite de {cliente?.nombre ?? 'este cliente'}. Ingresá el PIN del Dueño para confirmar.
    </p>
  </div>

  <div>
    <label class="block text-base font-medium text-slate-700" for="cobro-pin-input">PIN del Dueño</label>
    <input
      id="cobro-pin-input"
      bind:this={campoPin}
      value={textoPin}
      oninput={onEditar}
      class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-3 text-2xl tracking-widest"
      type="password"
      inputmode="numeric"
      autocomplete="off"
      spellcheck="false"
    />
  </div>
</div>

<div class="mt-6 flex justify-between gap-3">
  <button
    type="button"
    class="rounded-lg border border-slate-300 px-4 py-2.5 text-base font-medium text-slate-700 disabled:opacity-60"
    tabindex="-1"
    disabled={enviando}
    onclick={onVolver}
  >
    Volver
  </button>
  <div class="flex gap-3">
    <button
      type="button"
      class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60"
      tabindex="-1"
      disabled={enviando}
      onclick={onCancelar}
    >
      Cancelar (Esc)
    </button>
    <button
      type="button"
      class="rounded-lg bg-slate-900 px-4 py-2.5 text-lg font-semibold text-white disabled:opacity-60"
      tabindex="-1"
      disabled={enviando}
      onclick={onConfirmar}
    >
      {enviando ? 'Confirmando…' : 'Confirmar (Enter)'}
    </button>
  </div>
</div>
