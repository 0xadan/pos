<script lang="ts">
  // Botones finales del cobro (cancelar, confirmar a mano, imprimir y confirmar): solo presentación.
  import type { ImpresionModo } from '../../lib/clientesApi'

  interface Props {
    enviando: boolean
    mostrarAMano: boolean
    impresionModo: ImpresionModo
    etiqueta: string
    teclaImprimir: string
    bloqueado: boolean
    onCancelar: () => void
    onConfirmar: (imprimir: boolean, aMano?: boolean) => void
  }
  const { enviando, mostrarAMano, impresionModo, etiqueta, teclaImprimir, bloqueado, onCancelar, onConfirmar }: Props = $props()
</script>

<div class="mt-4 flex flex-wrap justify-end gap-3">
  <button
    type="button"
    class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60"
    tabindex="-1"
    disabled={enviando}
    onclick={onCancelar}
  >
    Cancelar (Esc)
  </button>
  {#if mostrarAMano}
    <button
      type="button"
      class="rounded-lg border border-slate-300 px-4 py-2.5 text-lg text-slate-700 hover:bg-slate-100 disabled:opacity-60"
      tabindex="-1"
      disabled={enviando}
      data-testid="boton-confirmar-a-mano"
      onclick={() => onConfirmar(false, true)}
    >
      Confirmar a mano
    </button>
  {/if}
  {#if impresionModo === 'preguntar'}
    <button
      type="button"
      class="rounded-lg border border-slate-900 bg-white px-4 py-2.5 text-lg font-semibold text-slate-900 hover:bg-slate-50 disabled:opacity-60"
      tabindex="-1"
      disabled={enviando}
      onclick={() => onConfirmar(true)}
    >
      {etiqueta} e imprimir ({teclaImprimir})
    </button>
  {/if}
  <button
    type="button"
    class="rounded-lg bg-slate-900 px-5 py-2.5 text-lg font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
    tabindex="-1"
    data-testid="boton-confirmar-cobro"
    disabled={enviando || bloqueado}
    onclick={() => onConfirmar(false)}
  >
    {enviando ? 'Confirmando…' : `${etiqueta} (Enter)`}
  </button>
</div>
