<script lang="ts">
  // Botón de la cabecera de la caja: aparece solo si hay facturación pendiente que mirar (T-PC3-08, ADR 0028).
  // No toma el foco (tabindex -1, como el resto de la cabecera) ni tapa la caja. Sin atajo propio.
  import { onMount } from 'svelte'
  import { facturacionPendiente } from '../stores/facturacionPendiente.svelte'

  onMount(() => facturacionPendiente.observar())

  const cantidad = $derived(facturacionPendiente.alertas)
</script>

{#if cantidad > 0}
  <a
    class="flex h-[3.15em] min-h-[44px] items-center gap-[0.45em] rounded-[8px] border border-aviso-borde bg-aviso-fondo px-[0.8em] text-[0.875em] font-semibold text-aviso-texto hover:brightness-95"
    href="#/facturacion-pendiente"
    tabindex="-1"
    data-testid="indicador-facturacion"
  >
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3 2 20h20L12 3z"></path><path d="M12 10v4M12 17v.5"></path></svg>
    Facturación pendiente ({cantidad})
  </a>
{/if}
