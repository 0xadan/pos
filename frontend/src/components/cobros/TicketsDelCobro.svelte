<script lang="ts">
  // Los tickets que coinciden con un cobro frenado (motivo `ticket_en_espera`, ADR 0113).
  import type { TicketEsperando } from '../../lib/cobrosRecibidos'
  import { numeroLienzo } from '../../lib/cobrosRecibidosVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { dondeTicket, horaTicket } from '../../lib/ticketEsperando'

  let { tickets, grande = false }: { tickets: readonly TicketEsperando[]; grande?: boolean } = $props()
</script>

{#each tickets as t (t.ventaId)}
  <span class="block {grande ? 'text-detalle' : 'text-minimo'} font-normal text-tinta-suave" data-testid="ticket-esperando">
    Ticket {numeroLienzo(t.numeroTicket)} de las {horaTicket(t.hora)} · {formatearPantalla(t.totalCentavos)} · {dondeTicket(t)}
  </span>
{/each}
