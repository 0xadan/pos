<script lang="ts">
  // La franja amarilla del cobro (lienzo K-Efectivo): el importe que se dice en voz alta. Un solo medio: «A cobrar»
  // y lo que falta del ticket (con tarjeta y recargo, lo que va a la terminal y debajo de qué se compone). En partes:
  // «A cobrar ahora · parte N». Solo presentación: todo llega formateado.
  interface Props {
    rotulo: string
    importe: string
    /** Aclaración a la izquierda del importe («11 artículos», «monto exacto»). */
    nota?: string
    /** Con recargo: «Ticket $X» y «+ recargo $Y». */
    ticket?: string | null
    recargo?: string | null
    /** Total del ticket (solo sin partes: con partes lo muestra la columna de la derecha). */
    totalTicket?: string | null
    /** Testid del importe: digital con un solo medio. */
    importeDigital?: boolean
  }
  const { rotulo, importe, nota = '', ticket = null, recargo = null, totalTicket = null, importeDigital = false }: Props = $props()
</script>

<div
  class="flex shrink-0 items-center gap-3 rounded-bloque bg-amarillo px-4 py-2 text-azul-oscuro"
  data-testid={totalTicket === null ? 'cobro-banda' : 'cobro-total-ticket'}
  role="status"
  aria-label={totalTicket === null ? `${rotulo} ${importe}` : `Total del ticket ${totalTicket}. ${rotulo} ${importe}`}
>
  <span class="min-w-0 text-control font-bold">{rotulo}</span>
  <span class="flex-1"></span>
  {#if ticket !== null}
    <span class="text-right text-detalle leading-[1.35] font-semibold">
      <span class="block">Ticket <span data-testid="cobro-total">{ticket}</span></span>
      <span class="block">+ recargo {recargo}</span>
    </span>
  {:else if nota}
    <!-- K-Mixto: «monto exacto» va en dos renglones para que el importe entre en la franja. -->
    <span class="shrink-0 text-right text-detalle leading-[1.35] font-semibold max-xl:hidden {nota === 'monto exacto' ? 'w-min' : 'whitespace-nowrap'}">{nota}</span>
  {/if}
  <span class="text-n40 leading-[1.1] font-black tracking-[-0.03em] whitespace-nowrap">
    {#if totalTicket !== null && ticket === null}
      <span data-testid="cobro-total">{#if importeDigital}<span data-testid="cobro-importe">{importe}</span>{:else}{importe}{/if}</span>
    {:else if importeDigital}
      <span data-testid="cobro-importe">{importe}</span>
    {:else}
      {importe}
    {/if}
  </span>
</div>
