<script lang="ts">
  // Modal de importe (> $0) para códigos genéricos 01–09 (RF-28, CP-01).
  // Las teclas Enter, Esc y Alt+V las resuelve CajaPC.svelte con teclado/caja.ts;
  // en modo Modal las letras van al campo (RN-15) y el foco queda retenido.
  // Plan T-PC1-10.
  import { formatearPantalla, parsearCentavos } from '../lib/dinero'

  let {
    codigo,
    nombre = null,
    multiplicador = 1,
    texto = $bindable(''),
    error,
    enviando,
    onConfirmar,
    onCancelar,
    onEditar,
  }: {
    codigo: string
    nombre?: string | null
    multiplicador?: number
    texto: string
    error: string | null
    enviando: boolean
    onConfirmar: () => void
    onCancelar: () => void
    onEditar: () => void
  } = $props()

  let campo: HTMLInputElement | undefined = $state()

  const centavos = $derived(parsearCentavos(texto))
  const vistaPrevia = $derived(centavos === null ? '—' : formatearPantalla(centavos))

  $effect(() => {
    void error
    void enviando
    campo?.focus()
  })

  function retenerFoco(ev: Event): void {
    if (ev.target !== campo) ev.preventDefault()
  }
</script>

<div
  class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50"
  role="presentation"
  onmousedown={retenerFoco}
  onpointerdown={retenerFoco}
>
  <div
    class="w-full max-w-md rounded-xl bg-white p-8 shadow-xl"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-generico-importe"
  >
    <h2 id="titulo-generico-importe" class="text-2xl font-bold">
      {#if nombre}
        {codigo} — {nombre}
      {:else}
        Genérico {codigo}
      {/if}{#if multiplicador > 1}<span class="ml-2 text-lg font-semibold text-slate-600">×{multiplicador}</span>{/if}
    </h2>
    <label class="mt-6 flex flex-col gap-1 text-lg font-medium" for="campo-generico-importe">Importe</label>
    <input
      id="campo-generico-importe"
      bind:this={campo}
      bind:value={texto}
      oninput={onEditar}
      class="w-full rounded-lg border border-slate-400 px-4 py-3 text-right text-2xl"
      type="text"
      inputmode="decimal"
      autocomplete="off"
      spellcheck="false"
    />
    <p class="mt-3 text-right text-3xl font-bold" data-testid="vista-previa-generico">{vistaPrevia}</p>
    {#if error}
      <p class="mt-3 font-medium text-red-700" role="alert">{error}</p>
    {/if}
    <div class="mt-6 flex justify-end gap-3">
      <button type="button" class="rounded-lg px-4 py-3 text-lg disabled:opacity-60" tabindex="-1" disabled={enviando} onclick={onCancelar}>
        Cancelar (Esc)
      </button>
      <button
        type="button"
        class="rounded-lg bg-slate-900 px-4 py-3 text-lg font-semibold text-white disabled:opacity-60"
        tabindex="-1"
        disabled={enviando}
        onclick={onConfirmar}
      >
        Confirmar (Enter)
      </button>
    </div>
  </div>
</div>
