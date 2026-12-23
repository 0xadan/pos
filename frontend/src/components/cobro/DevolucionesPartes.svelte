<script lang="ts">
  // Lo que quedó sin devolver al salir de un cobro mixto (ADR 0094, RN-21): por Mercado Pago sin respuesta se
  // reintenta; lo que hay que dar a mano se marca cuando se le dio al cliente. Nunca se reintenta solo.
  import type { DevolucionParte } from '../../lib/devolucionPartes'
  import { formatearPantalla } from '../../lib/dinero'
  import { etiquetaMedio } from '../../lib/resumenMixto'
  import type { MedioPago } from '../../lib/cobro'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'

  interface Props {
    lista: DevolucionParte[]
    enviando: boolean
    onReintentar: (id: number) => void
    onHecha: (id: number) => void
  }
  const { lista, enviando, onReintentar, onHecha }: Props = $props()
</script>

<div class="flex flex-col gap-2" data-testid="devoluciones-tramo">
  {#each lista as d (d.id)}
    <Aviso tipo="atencion" testid="devolucion-tramo">
      <b>
        {d.estado === 'PENDIENTE'
          ? `No pudimos confirmar la devolución de ${formatearPantalla(d.montoCentavos)}.`
          : `Devolvele ${formatearPantalla(d.montoCentavos)} en mano o por transferencia.`}
      </b>
      <span class="text-tinta-suave">{etiquetaMedio(d.medio as MedioPago)} · {d.cuentaNombre} · venta {d.ventaNumeroTicket}</span>
      {#snippet acciones()}
        {#if d.estado === 'PENDIENTE'}
          <Boton tamano="chico" sinFoco disabled={enviando} onclick={() => onReintentar(d.id)}>Reintentar</Boton>
        {:else}
          <Boton tamano="chico" sinFoco disabled={enviando} onclick={() => onHecha(d.id)}>Ya se la devolví</Boton>
        {/if}
      {/snippet}
    </Aviso>
  {/each}
</div>
