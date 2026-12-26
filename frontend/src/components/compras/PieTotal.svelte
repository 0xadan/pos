<script lang="ts">
  // Pie de una lista de Compras: cuántos renglones se ven y cuánto suman.
  import { formatearPantalla } from '../../lib/dinero'

  let { texto, totalCentavos, testid }: { texto: string; totalCentavos: number; testid?: string } = $props()
</script>

<div class="flex shrink-0 items-baseline justify-end gap-2 text-control" data-testid={testid}>
  <span class="text-tinta-suave">{texto}</span>
  <b class="text-panel">{formatearPantalla(totalCentavos)}</b>
</div>
