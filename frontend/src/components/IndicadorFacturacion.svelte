<script lang="ts">
  // Chip ámbar «N sin facturar» de la fila «Avisos» de la caja (lienzo 00f4: CajaVacia). Aparece solo si hay
  // facturación pendiente que mirar (T-PC3-08, ADR 0028). No toma el foco (tabindex -1) ni tapa la caja. Sin atajo propio.
  import { onMount } from 'svelte'
  import { facturacionPendiente } from '../stores/facturacionPendiente.svelte'

  onMount(() => facturacionPendiente.observar())

  const cantidad = $derived(facturacionPendiente.alertas)
</script>

{#if cantidad > 0}
  <a
    class="inline-flex min-h-[44px] items-center gap-[0.5em] rounded-[10px] border border-aviso-borde bg-aviso-fondo px-[1em] text-[0.9375em] font-semibold whitespace-nowrap text-aviso-texto hover:brightness-95"
    href="#/facturacion-pendiente"
    tabindex="-1"
    data-testid="indicador-facturacion"
  >
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3 2 20h20L12 3z"></path><path d="M12 10v4M12 17v.5"></path></svg>
    {cantidad} sin facturar
  </a>
{/if}
