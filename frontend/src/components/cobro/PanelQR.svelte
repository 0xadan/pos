<script lang="ts">
  // QR (lienzo K-QR): la cuenta y qué hace el cliente. A mano, el cajero confirma cuando ve el pago. Solo
  // presentación.
  import type { Snippet } from 'svelte'
  import Aviso from '../base/Aviso.svelte'

  interface Props {
    integrada: boolean
    manual: { aviso: string } | null
    cuenta: Snippet
  }
  const { integrada, manual, cuenta }: Props = $props()
</script>

<div class="flex flex-col gap-3" data-testid="cobro-qr">
  {#if manual}
    <Aviso tipo="atencion" testid="aviso-qr-manual" texto={manual.aviso} />
  {/if}
  {@render cuenta()}
  <Aviso tipo="info">
    {#if integrada}
      <b>El cliente escanea el QR impreso de la caja.</b>
      <span class="text-tinta-suave">El monto le aparece solo en el celular.</span>
    {:else}
      <b>Cobro a mano.</b>
      <span class="text-tinta-suave">Confirmá cuando veas el pago en Mercado Pago.</span>
    {/if}
  </Aviso>
</div>
