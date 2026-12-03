<script lang="ts">
  // Modal de apertura del turno: fondo fijo con vista previa del importe
  // (RF-20; C4: campo vacío, de $0 a $100.000.000). Las teclas (Enter, Esc,
  // Alt+V) las maneja la vista de caja con teclado/caja.ts; acá las letras
  // van al campo (RN-15, modo Modal). T-PC1-09.
  //
  // F4 ronda 1 (PC táctil): el campo no pierde el foco. Tocar el resto del
  // modal (botones, título, fondo) cancela el mousedown/pointerdown, así el
  // foco no se mueve y el click sigue llegando. Si igual lo pierde (el botón
  // se deshabilita mientras espera), se devuelve cuando cambian `error` o
  // `enviando`. «Cancelar» queda deshabilitado mientras espera.
  import { formatearPantalla, parsearCentavos } from '../lib/dinero'

  let {
    texto = $bindable(''),
    error,
    enviando,
    onConfirmar,
    onCancelar,
    onEditar,
  }: {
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

  // Al montar y cada vez que termina un intento (error nuevo o fin de la
  // espera), el foco vuelve al campo.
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
  class="fixed inset-0 flex items-center justify-center bg-slate-900/50"
  role="presentation"
  onmousedown={retenerFoco}
  onpointerdown={retenerFoco}
>
  <div
    class="w-full max-w-md rounded-xl bg-white p-8 shadow-xl"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-fondo-fijo"
  >
    <h2 id="titulo-fondo-fijo" class="text-2xl font-bold">Abrir turno</h2>
    <label class="mt-6 flex flex-col gap-1 text-lg font-medium" for="campo-fondo-fijo">Fondo fijo</label>
    <input
      id="campo-fondo-fijo"
      bind:this={campo}
      bind:value={texto}
      oninput={onEditar}
      class="w-full rounded-lg border border-slate-400 px-4 py-3 text-right text-2xl"
      type="text"
      inputmode="decimal"
      autocomplete="off"
      spellcheck="false"
    />
    <p class="mt-3 text-right text-3xl font-bold" data-testid="vista-previa-fondo">{vistaPrevia}</p>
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
