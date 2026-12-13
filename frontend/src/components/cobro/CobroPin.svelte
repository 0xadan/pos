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

<div class="mt-[1em] space-y-[1em]" data-testid="cobro-pin">
  <div class="rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[1em] py-[0.75em] text-aviso-texto">
    <p class="font-semibold">Autorización requerida</p>
    <p class="text-[0.9375em]">
      El fiado supera el límite de {cliente?.nombre ?? 'este cliente'}. Ingresá el PIN del Dueño para confirmar.
    </p>
  </div>

  <div>
    <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2" for="cobro-pin-input">PIN del Dueño</label>
    <input
      id="cobro-pin-input"
      bind:this={campoPin}
      value={textoPin}
      oninput={onEditar}
      class="mt-[0.375em] h-[3.25em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[1em] text-[1.5em] tracking-widest text-tinta"
      type="password"
      inputmode="numeric"
      autocomplete="off"
      spellcheck="false"
    />
  </div>
</div>

<div class="mt-[1.5em] flex justify-between gap-[0.75em]">
  <button
    type="button"
    class="h-[3em] rounded-[0.625em] border border-borde-fuerte bg-white px-[1em] font-medium text-tinta disabled:opacity-60"
    tabindex="-1"
    onmousedown={(ev) => ev.preventDefault()}
    disabled={enviando}
    onclick={onVolver}
  >
    Volver
  </button>
  <div class="flex gap-[0.75em]">
    <button
      type="button"
      class="h-[3em] rounded-[0.625em] px-[1em] text-[1.0625em] text-tinta-2 hover:bg-fondo disabled:opacity-60"
      tabindex="-1"
      onmousedown={(ev) => ev.preventDefault()}
      disabled={enviando}
      onclick={onCancelar}
    >
      Cancelar (Esc)
    </button>
    <button
      type="button"
      class="h-[3em] rounded-[0.625em] bg-cobrar px-[1.25em] text-[1.0625em] font-bold text-white hover:bg-cobrar-oscuro disabled:opacity-60"
      tabindex="-1"
      onmousedown={(ev) => ev.preventDefault()}
      disabled={enviando}
      onclick={onConfirmar}
    >
      {enviando ? 'Confirmando…' : 'Confirmar (Enter)'}
    </button>
  </div>
</div>
