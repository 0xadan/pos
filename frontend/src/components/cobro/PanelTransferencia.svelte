<script lang="ts">
  // Transferencia (lienzo K-Transferencia): la cuenta y, grande, a dónde tiene que transferir el monto exacto. Los
  // avisos de «Pasar a Manual» (RN-03) van arriba. Solo presentación.
  import type { Snippet } from 'svelte'
  import type { CuentaCobro } from '../../lib/cobro'
  import Aviso from '../base/Aviso.svelte'
  import Icono from '../base/Icono.svelte'

  interface Props {
    cuentaElegida: CuentaCobro | null
    manual: { aviso: string; conCandidatas?: boolean } | null
    cuenta: Snippet
  }
  const { cuentaElegida, manual, cuenta }: Props = $props()
  const destino = $derived(cuentaElegida?.alias ?? cuentaElegida?.cvu ?? null)
</script>

<div class="flex flex-col gap-3" data-testid="cobro-transferencia">
  {#if manual}
    <Aviso tipo="atencion" testid="aviso-transferencia-manual" texto={manual.aviso} />
    {#if manual.conCandidatas}
      <Aviso tipo="error" testid="aviso-transferencia-candidata" texto="Ya llegó una transferencia por este monto: si la cobrás a mano, revisá que no sea de otra venta." />
    {/if}
  {/if}
  {@render cuenta()}
  {#if destino !== null}
    <div class="flex items-center gap-4 rounded-control border border-info-borde bg-azul-muy-claro px-4 py-2.5 [@media(max-height:800px)]:py-0.5">
      <Icono nombre="info" tamano={20} class="text-azul" />
      <span class="min-w-0">
        <span class="block">Que transfiera el monto exacto a</span>
        <b class="block text-cifra leading-[1.2] break-all [@media(max-height:800px)]:text-texto">{destino}</b>
      </span>
    </div>
  {/if}
</div>
