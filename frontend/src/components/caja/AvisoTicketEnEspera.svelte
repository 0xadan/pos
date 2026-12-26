<script lang="ts">
  // Aviso de la caja: entró una transferencia que coincide con un ticket sin cobrar (RF-08, RN-23, ADR 0113). No
  // bloquea, no roba el foco del lector (botones sin foco, RN-15) y nunca muestra quién pagó.
  import type { CobroRecibido, TicketEsperando } from '../../lib/cobrosRecibidos'
  import { textoAvisoTicket, textoRetomarYCobrar } from '../../lib/ticketEsperando'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'

  interface Props {
    cobro: CobroRecibido
    /** El ticket abierto tiene productos y no es este: «Retomar y cobrar» lo deja en espera primero. */
    ocupaOtro: (t: TicketEsperando) => boolean
    deshabilitado?: boolean
    onRetomar: (t: TicketEsperando) => void
    onCerrar: () => void
  }
  let { cobro, ocupaOtro, deshabilitado = false, onRetomar, onCerrar }: Props = $props()

  const tickets = $derived(cobro.tickets ?? [])
  const textos = $derived(textoAvisoTicket(cobro.montoCentavos, tickets))
  const enEspera = $derived(tickets.filter((t) => t.enEspera))
  const unico = $derived(tickets.length === 1 && enEspera.length === 1 ? enEspera[0] : undefined)
</script>

<Aviso tipo="atencion" testid="aviso-ticket-transferencia" titulo={textos.titulo} texto={textos.texto}>
  {#if tickets.some((t) => !t.enEspera) && enEspera.length === 0}
    <span class="text-tinta-suave">Cobralo por transferencia.</span>
  {:else if unico === undefined}
    <span class="mt-1.5 flex flex-col items-start gap-1.5">
      {#each enEspera as t (t.ventaId)}
        <Boton tamano="chico" sinFoco data-testid="aviso-ticket-retomar" disabled={deshabilitado} onclick={() => onRetomar(t)}
          >{textoRetomarYCobrar(t, ocupaOtro(t), true)}</Boton
        >
      {/each}
    </span>
  {/if}
  {#snippet acciones()}
    {#if unico !== undefined}
      {@const t = unico}
      <Boton tamano="chico" sinFoco data-testid="aviso-ticket-retomar" disabled={deshabilitado} onclick={() => onRetomar(t)}
        >{textoRetomarYCobrar(t, ocupaOtro(t), false)}</Boton
      >
    {/if}
    <Boton variante="fantasma" tamano="chico" sinFoco soloIcono icono="cerrar" nombre="Cerrar aviso" onclick={onCerrar} />
  {/snippet}
</Aviso>
