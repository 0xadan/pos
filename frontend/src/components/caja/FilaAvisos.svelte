<script lang="ts">
  // Fila «Avisos» arriba del campo Código (lienzo 00f4, CajaVacia): «N sin facturar» y «Cobros recibidos · N nuevo».
  // Reemplaza la barra de pagos al pie de la columna y el chip de la cabecera. Sin foco propio (RN-15).
  import type { Snippet } from 'svelte'

  let { children }: { children: Snippet } = $props()
</script>

<div role="region" aria-label="Avisos" class="flex min-h-[44px] shrink-0 items-center gap-[0.5em]" data-testid="fila-avisos">
  <span class="mr-[0.25em] text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">Avisos</span>
  {@render children()}
</div>
