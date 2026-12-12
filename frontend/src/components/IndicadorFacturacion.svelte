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
    class="inline-flex min-h-[44px] items-center rounded-lg border border-red-300 bg-red-50 px-3 py-1.5 text-sm font-semibold text-red-900 hover:bg-red-100"
    href="#/facturacion-pendiente"
    tabindex="-1"
    data-testid="indicador-facturacion"
  >
    Facturación pendiente ({cantidad})
  </a>
{/if}
