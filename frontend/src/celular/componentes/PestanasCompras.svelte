<script lang="ts">
  // Vista común del Encargado y el Dueño (lámina 04f §8): Compras con tres pestañas. La elegida dice cuántos hay.
  import Icono from './Icono.svelte'

  let { actual, cuantos = undefined }: { actual: 'Faltantes' | 'Pedidos' | 'Ofertas'; cuantos?: number } = $props()

  const PESTANAS = [
    ['Faltantes', '#/compras'],
    ['Pedidos', '#/compras/pedidos'],
    ['Ofertas', '#/compras/ofertas'],
  ] as const
</script>

<div class="chips" role="group" aria-label="Qué ver">
  {#each PESTANAS as [texto, ruta] (ruta)}
    <button type="button" class="chip" aria-pressed={texto === actual} onclick={() => (location.hash = ruta)}>
      {#if texto === actual}<Icono nombre="tilde" />{/if}{texto}{texto === actual && cuantos !== undefined ? ` · ${cuantos}` : ''}
    </button>
  {/each}
</div>
