<script lang="ts">
  // Pie de una lista de Compras: cuántos renglones se ven y cuánto suman.
  import { formatearPantalla } from '../../lib/dinero'

  let { texto, totalCentavos, testid }: { texto: string; totalCentavos: number; testid?: string } = $props()
</script>

<div class="flex shrink-0 items-baseline justify-end gap-[0.75em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[0.625em] leading-[normal]" data-testid={testid}>
  <span class="text-tinta-2">{texto}</span>
  <span class="text-[1.375em] font-extrabold tabular-nums">{formatearPantalla(totalCentavos)}</span>
</div>
