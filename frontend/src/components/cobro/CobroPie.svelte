<script lang="ts">
  // Pie del cobro (T-DIS-03, tanda 1): botón verde con el monto adentro, «Confirmar e imprimir» y
  // «Confirmar a mano». Cancelar es la ✕ del marco. Solo presentación; los atajos van en <kbd> ocultos.
  import type { ImpresionModo } from '../../lib/clientesApi'

  interface Props {
    enviando: boolean
    mostrarAMano: boolean
    impresionModo: ImpresionModo
    /** «Confirmar» o «Cobrar», según el medio. */
    etiqueta: string
    teclaImprimir: string
    bloqueado: boolean
    /** Hay un medio elegido: sin él (selector, PIN) solo se muestra el monto. */
    enDetalle: boolean
    total: string
    /** «Total a cobrar» con recargo de tarjeta, si hay. */
    totalConRecargo: string | null
    onConfirmar: (imprimir: boolean, aMano?: boolean) => void
  }
  const { enviando, mostrarAMano, impresionModo, etiqueta, teclaImprimir, bloqueado, enDetalle, total, totalConRecargo, onConfirmar }: Props = $props()

  // Efectivo y fiado (etiqueta «Confirmar»): como el lienzo, «Cobrar e imprimir» y el verde «$X ✓».
  const simple = $derived(etiqueta === 'Confirmar')
  const verbo = $derived(simple ? 'Cobrar' : etiqueta)
</script>

<div class="flex-1 text-[0.875em] font-semibold text-indigo-700">
  {#if totalConRecargo !== null}
    <span data-testid="cobro-total-con-recargo">Total a cobrar: {totalConRecargo}</span>
  {/if}
</div>
{#if mostrarAMano}
  <button
    type="button"
    class="h-[3.5295em] rounded-[0.706em] border border-borde bg-white px-[1.294em] text-[1.0625em] font-semibold text-tinta hover:bg-fondo disabled:opacity-60"
    tabindex="-1"
    disabled={enviando}
    data-testid="boton-confirmar-a-mano"
    onclick={() => onConfirmar(false, true)}
  >
    Confirmar a mano
  </button>
{/if}
{#if impresionModo === 'preguntar' && enDetalle}
  <button
    type="button"
    class="h-[3.5295em] rounded-[0.706em] border border-borde bg-white px-[1.294em] text-[1.0625em] font-semibold text-tinta hover:bg-fondo disabled:opacity-60"
    tabindex="-1"
    disabled={enviando}
    onclick={() => onConfirmar(true)}
  >
    {verbo} e imprimir <kbd>{teclaImprimir}</kbd>
  </button>
{/if}
<button
  type="button"
  class="flex items-center justify-center bg-cobrar font-extrabold text-white hover:bg-cobrar-oscuro disabled:opacity-60 {simple
    ? 'h-[2.3077em] min-w-[8.46em] gap-[0.46em] rounded-[0.46em] px-[1em] text-[1.625em]'
    : 'h-[3.75em] min-w-[13.75em] gap-[0.5em] rounded-[0.75em] px-[1.5em] text-[1.25em]'}"
  tabindex="-1"
  data-testid="boton-confirmar-cobro"
  aria-label={simple ? `Cobrar ${total}` : undefined}
  disabled={enviando || bloqueado}
  onclick={() => onConfirmar(false)}
>
  {#if enviando}
    <span>Confirmando…</span>
  {:else if !simple}
    <span>{etiqueta}</span>
  {/if}
  <kbd>Enter</kbd>
  <span data-testid="cobro-total" class="tabular-nums">{total}</span>
  {#if simple && !enviando}
    <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12l5 5L20 7"></path></svg>
  {/if}
</button>
