<script lang="ts">
  // Importe con la marca «≈» de estimado (decisión 3 del diseño): un `<span aria-label="estimada">` delante.
  import type { Celda } from '../../lib/rentabilidad'

  let { celda }: { celda: Celda } = $props()
</script>

{#if celda.estimada}<span aria-label="estimada" class="font-normal text-tinta-suave">≈&#32;</span>{/if}{celda.texto}
