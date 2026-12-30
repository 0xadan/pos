<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icono from './Icono.svelte'

  let { titulo, atras = undefined, acciones = undefined }: { titulo: string; atras?: () => void; acciones?: Snippet } = $props()
</script>

<header class="barra-arriba" class:con-atras={atras}>
  {#if atras}<button type="button" class="btn-icono" aria-label="Volver" onclick={atras}><Icono nombre="atras" /></button>{/if}
  <h1>{titulo}</h1>
  {@render acciones?.()}
</header>
