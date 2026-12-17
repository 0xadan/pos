<script lang="ts">
  // Pie del cobro (T-DIS-03, tanda 1): botón verde con el monto adentro y «Cobrar e imprimir», 2 botones como
  // el lienzo; «Confirmar a mano» va como enlace en el panel previo (EnlaceAMano, decisión 4 del relevamiento
  // completo). Cancelar es la ✕ del marco. Solo presentación; los atajos van en <kbd> ocultos.
  import type { ImpresionModo } from '../../lib/clientesApi'

  interface Props {
    enviando: boolean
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
    onConfirmar: (imprimir: boolean) => void
  }
  const { enviando, impresionModo, etiqueta, teclaImprimir, bloqueado, enDetalle, total, totalConRecargo, onConfirmar }: Props = $props()

  // Efectivo y fiado (etiqueta «Confirmar»): como el lienzo, «Cobrar e imprimir» y el verde «$X ✓». Con Mercado
  // Pago el verde lleva el verbo aprobado («Cobrar con QR $X ✓»), con la letra y el «✓» del lienzo.
  const simple = $derived(etiqueta === 'Confirmar')
  const verbo = $derived(simple ? 'Cobrar' : etiqueta)
</script>

<div class="flex-1 text-[0.875em] font-semibold text-foco">
  {#if totalConRecargo !== null}
    <span data-testid="cobro-total-con-recargo">Total a cobrar: {totalConRecargo}</span>
  {/if}
</div>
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
  class="flex h-[2.3077em] min-w-[8.46em] items-center justify-center gap-[0.46em] rounded-[0.46em] bg-cobrar px-[1em] text-[1.625em] font-extrabold whitespace-nowrap text-white hover:bg-cobrar-oscuro disabled:opacity-60"
  tabindex="-1"
  data-testid="boton-confirmar-cobro"
  aria-label={simple ? `Cobrar ${total}` : undefined}
  disabled={enviando || bloqueado}
  onclick={() => onConfirmar(false)}
>
  {#if enviando}
    <span>Confirmando…</span>
    <kbd>Enter</kbd>
    <span data-testid="cobro-total" class="tabular-nums">{total}</span>
  {:else}
    <!-- Una sola frase con un espacio, como el lienzo («Cobrar $23.200»); la tecla queda a la derecha. -->
    <span>{simple ? 'Cobrar' : etiqueta} <span data-testid="cobro-total" class="tabular-nums">{total}</span></span>
    <kbd>Enter</kbd>
  {/if}
  {#if !enviando}
    <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12l5 5L20 7"></path></svg>
  {/if}
</button>
