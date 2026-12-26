<script lang="ts">
  // La franja amarilla del cobro (lienzo K-Efectivo): el importe que se dice en voz alta. «A cobrar» el total o, con
  // pagos cobrados o anotados, «Falta cobrar» y el total del ticket en chico. Solo presentación: todo llega formateado.
  interface Props {
    rotulo: string
    importe: string
    /** Aclaración a la izquierda del importe («11 artículos»). */
    nota?: string
    /** Con recargo de tarjeta: lo que falta sin él y cuánto suma. */
    ticket?: string | null
    recargo?: string | null
    totalTicket: string
    conPagos?: boolean
  }
  const { rotulo, importe, nota = '', ticket = null, recargo = null, totalTicket, conPagos = false }: Props = $props()
</script>

<div
  class="flex shrink-0 items-center gap-3 rounded-bloque bg-amarillo px-4 py-2 text-azul-oscuro"
  data-testid="cobro-total-ticket"
  role="status"
  aria-label="Total del ticket {totalTicket}. {rotulo} {importe}"
>
  <span class="min-w-0">
    <span class="block text-control font-bold">{rotulo}</span>
    {#if conPagos}<span class="block text-detalle font-semibold">Total {totalTicket}</span>{/if}
  </span>
  <span class="flex-1"></span>
  {#if ticket !== null}
    <span class="text-right text-detalle leading-[1.35] font-semibold">
      <span class="block">{conPagos ? 'Falta' : 'Ticket'} <span data-testid="cobro-total">{ticket}</span></span>
      <span class="block">+ recargo {recargo}</span>
    </span>
  {:else if nota}
    <span class="shrink-0 text-right text-detalle font-semibold whitespace-nowrap max-xl:hidden">{nota}</span>
  {/if}
  <span class="text-n40 leading-[1.1] font-black tracking-[-0.03em] whitespace-nowrap" data-testid="cobro-importe">
    {#if ticket === null}<span data-testid="cobro-total">{importe}</span>{:else}{importe}{/if}
  </span>
</div>
