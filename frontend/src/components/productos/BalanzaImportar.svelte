<script lang="ts">
  // «Balanza e importar» (P-Balanza-e-importar): exportar los pesables a la balanza y, para el Dueño, traer los productos
  // de StarPOS.
  import type { Snippet } from 'svelte'
  import type { ClienteProductos } from '../../lib/productosApi'
  import ExportarPLU from './ExportarPLU.svelte'
  import Importador from './importador/Importador.svelte'

  let { productosApi, soloLectura, encabezado }: { productosApi: ClienteProductos; soloLectura: boolean; encabezado: Snippet } = $props()
</script>

{#snippet balanza()}
  <ExportarPLU {productosApi} class="w-130 max-w-[42%] shrink-0" />
{/snippet}

{#if soloLectura}
  {@render encabezado()}
  <div class="flex min-h-0 flex-1 gap-3">{@render balanza()}</div>
{:else}
  <Importador {encabezado} lado={balanza} />
{/if}
