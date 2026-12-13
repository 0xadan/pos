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
</script>

<div class="flex-1 text-[0.875em] font-semibold text-indigo-700">
  {#if totalConRecargo !== null}
    <span data-testid="cobro-total-con-recargo">Total a cobrar: {totalConRecargo}</span>
  {/if}
</div>
{#if mostrarAMano}
  <button
    type="button"
    class="h-[3.75em] rounded-[0.75em] border border-borde bg-white px-[1.25em] text-[1.0625em] font-semibold text-tinta hover:bg-fondo disabled:opacity-60"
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
    class="h-[3.75em] rounded-[0.75em] border border-borde bg-white px-[1.25em] text-[1.0625em] font-semibold text-tinta hover:bg-fondo disabled:opacity-60"
    tabindex="-1"
    disabled={enviando}
    onclick={() => onConfirmar(true)}
  >
    {etiqueta} e imprimir <kbd>{teclaImprimir}</kbd>
  </button>
{/if}
<button
  type="button"
  class="flex h-[3.75em] min-w-[13.75em] items-center justify-center gap-[0.5em] rounded-[0.75em] bg-cobrar px-[1.5em] text-[1.25em] font-extrabold text-white hover:bg-cobrar-oscuro disabled:opacity-60"
  tabindex="-1"
  data-testid="boton-confirmar-cobro"
  disabled={enviando || bloqueado}
  onclick={() => onConfirmar(false)}
>
  <span>{enviando ? 'Confirmando…' : etiqueta}</span>
  <kbd>Enter</kbd>
  <span data-testid="cobro-total" class="tabular-nums">{total}</span>
</button>
