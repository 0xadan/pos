<script lang="ts">
  // Pie del cobro (lienzo «Todas las pantallas y flujos», versión 00f4): a la derecha, un solo botón verde
  // oscuro de 60 px con el verbo del medio y el ✓ («Cobrar», «Esperar transferencia», «Cobrar $22.055» con Point,
  // «Anotar en su cuenta» en fiado). Con efectivo que no alcanza, en su lugar va la píldora ámbar «Falta $X»
  // (no se toca: el resto se elige en el panel). «Cobrar e imprimir» queda solo con la impresión en «Preguntar»
  // (diferencia deliberada: sin él no habría cómo imprimir en ese modo, ADR 0028). Solo presentación.
  import type { ImpresionModo } from '../../lib/clientesApi'

  interface Props {
    enviando: boolean
    impresionModo: ImpresionModo
    /** Texto del botón, sin monto o con él («Cobrar $22.055»). */
    etiqueta: string
    /** Lo que se cobra (para el nombre accesible y la prueba): el resto del ticket o el total con recargo. */
    total: string
    /** Total con el recargo de cuotas, si hay (va dentro del texto de Point). */
    totalConRecargo: string | null
    teclaImprimir: string
    bloqueado: boolean
    /** Hay un medio elegido: sin él (selector, PIN) solo se ve el botón deshabilitado. */
    enDetalle: boolean
    /** Efectivo que no cubre el ticket: «Falta $X» en lugar del botón. */
    falta: string | null
    onConfirmar: (imprimir: boolean) => void
  }
  const { enviando, impresionModo, etiqueta, total, totalConRecargo, teclaImprimir, bloqueado, enDetalle, falta, onConfirmar }: Props = $props()

  const claseGrande = 'flex h-[2.3077em] min-w-[8.4615em] items-center justify-center gap-[0.4615em] rounded-[0.4615em] px-[1em] text-[1.625em] font-extrabold whitespace-nowrap tabular-nums'
</script>

{#if enviando}
  <span role="status" class="flex-1 text-[0.9375em] font-semibold text-tinta-2">Registrando el cobro… no cierres la caja.</span>
{/if}
{#if impresionModo === 'preguntar' && enDetalle && falta === null}
  <button
    type="button"
    class="h-[3.5295em] rounded-[0.706em] border border-borde bg-white px-[1.294em] text-[1.0625em] font-semibold text-tinta hover:bg-fondo disabled:opacity-60"
    tabindex="-1"
    disabled={enviando || bloqueado}
    onclick={() => onConfirmar(true)}
  >
    {etiqueta} e imprimir <kbd>{teclaImprimir}</kbd>
  </button>
{/if}
{#if falta !== null && !enviando}
  <span role="status" aria-label="Falta {falta}. Elegí con qué paga el resto." class="{claseGrande} pointer-events-none bg-aviso-fondo text-aviso-texto" data-testid="cobro-pie-falta">
    Falta {falta}
  </span>
{:else}
  <button
    type="button"
    class="{claseGrande} bg-marca text-white hover:bg-marca-oscuro disabled:opacity-60"
    tabindex="-1"
    data-testid="boton-confirmar-cobro"
    data-total={total}
    aria-label={enviando ? 'Cobrando…' : etiqueta.includes('$') ? etiqueta : `${etiqueta} ${total}`}
    disabled={enviando || bloqueado}
    onclick={() => onConfirmar(false)}
  >
    {#if enviando}
      <span class="h-[0.8em] w-[0.8em] animate-spin rounded-full border-[0.12em] border-white/40 border-t-white" aria-hidden="true"></span>
      <span>Cobrando…</span>
    {:else}
      <span>{etiqueta}</span>
      {#if totalConRecargo !== null}<span class="sr-only" data-testid="cobro-total-con-recargo">Total a cobrar: {totalConRecargo}</span>{/if}
      <kbd>Enter</kbd>
      <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12l5 5L20 7"></path></svg>
    {/if}
  </button>
{/if}
