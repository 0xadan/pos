<script lang="ts">
  // QR (lienzo K-QR): la cuenta y qué hace el cliente. A mano, el cajero confirma cuando ve el pago. Solo
  // presentación.
  import type { Snippet } from 'svelte'
  import Aviso from '../base/Aviso.svelte'

  interface Props {
    integrada: boolean
    manual: { aviso: string } | null
    cuenta: Snippet
    /** Sin internet el QR integrado no anda: no se invita a cobrar con él. */
    sinInternet?: boolean
  }
  const { integrada, manual, cuenta, sinInternet = false }: Props = $props()
</script>

<div class="flex flex-col gap-3" data-testid="cobro-qr">
  {#if manual}
    <!-- Un solo aviso: por qué se carga a mano y qué mirar antes de confirmar. -->
    <Aviso tipo="atencion" testid="aviso-qr-manual" texto="{manual.aviso} Confirmá cuando veas el pago en Mercado Pago." />
  {/if}
  {@render cuenta()}
  {#if !manual && !(integrada && sinInternet)}
    <Aviso tipo="info">
      {#if integrada}
        <b>El cliente escanea el QR impreso de la caja.</b>
      {:else}
        <b>Cobro a mano.</b>
        <span class="text-tinta-suave">Confirmá cuando veas el pago en Mercado Pago.</span>
      {/if}
    </Aviso>
  {/if}
</div>
