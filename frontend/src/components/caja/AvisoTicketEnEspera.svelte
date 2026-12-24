<script lang="ts">
  // Aviso de la caja: entró una transferencia que coincide con un ticket sin cobrar (RF-08, RN-23, ADR 0113). No
  // bloquea, no roba el foco del lector (botones sin foco, RN-15) y nunca muestra quién pagó.
  import type { CobroRecibido, TicketEsperando } from '../../lib/cobrosRecibidos'
  import { formatearPantalla } from '../../lib/dinero'
  import { horaTicket, textoAvisoTicket } from '../../lib/ticketEsperando'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'

  interface Props {
    cobro: CobroRecibido
    /** El ticket abierto tiene productos y no es este: retomar lo deja en espera primero. */
    ocupaOtro: (t: TicketEsperando) => boolean
    deshabilitado?: boolean
    onRetomar: (t: TicketEsperando) => void
    onCerrar: () => void
  }
  let { cobro, ocupaOtro, deshabilitado = false, onRetomar, onCerrar }: Props = $props()

  const tickets = $derived(cobro.tickets ?? [])
  const enEspera = $derived(tickets.filter((t) => t.enEspera))
  const unico = $derived(tickets.length === 1 && enEspera.length === 1 ? enEspera[0] : undefined)
</script>

<div class="mx-3 mb-2.5 flex shrink-0 flex-col">
  <Aviso tipo="atencion" testid="aviso-ticket-transferencia" titulo={textoAvisoTicket(cobro.montoCentavos, tickets)} {onCerrar}>
    {#if tickets.some((t) => !t.enEspera) && enEspera.length === 0}
      <span class="text-tinta-suave">Cobralo por transferencia.</span>
    {:else if unico === undefined}
      <span class="mt-1 flex flex-col items-start gap-1">
        {#each enEspera as t (t.ventaId)}
          <Boton tamano="chico" sinFoco data-testid="aviso-ticket-retomar" disabled={deshabilitado} onclick={() => onRetomar(t)}
            >{ocupaOtro(t) ? 'Dejar este en espera y retomar' : 'Retomar'} el de las {horaTicket(t.hora)} · {formatearPantalla(t.totalCentavos)}</Boton
          >
        {/each}
      </span>
    {/if}
    {#snippet acciones()}
      {#if unico !== undefined}
        {@const t = unico}
        <Boton tamano="chico" sinFoco data-testid="aviso-ticket-retomar" disabled={deshabilitado} onclick={() => onRetomar(t)}
          >{ocupaOtro(t) ? 'Dejar este en espera y retomar' : 'Retomar ese ticket'}</Boton
        >
      {/if}
    {/snippet}
  </Aviso>
</div>
