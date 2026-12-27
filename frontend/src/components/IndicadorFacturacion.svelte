<script lang="ts">
  // «N facturas trabadas» en el encabezado de la caja. Aparece solo si hay
  // facturación pendiente que mirar (T-PC3-08, ADR 0028). No toma el foco (tabindex -1) ni tapa la caja. Sin atajo propio.
  import { onMount } from 'svelte'
  import { textoFacturasTrabadas } from '../lib/avisosCaja'
  import { facturacionPendiente } from '../stores/facturacionPendiente.svelte'
  import Icono from './base/Icono.svelte'

  onMount(() => facturacionPendiente.observar())

  const cantidad = $derived(facturacionPendiente.alertas)
</script>

{#if cantidad > 0}
  <a
    class="inline-flex h-7 shrink-0 items-center gap-1.5 rounded-control px-1.5 text-control font-bold whitespace-nowrap text-atencion underline hover:bg-atencion-fondo"
    href="#/facturacion-pendiente"
    tabindex="-1"
    data-testid="indicador-facturacion"
  >
    <Icono nombre="atencion" tamano={15} />{textoFacturasTrabadas(cantidad)}
  </a>
{/if}
