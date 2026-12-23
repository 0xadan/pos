<script lang="ts">
  // Cuadro de dos columnas de las ventanas de cobros (I-Facturar-o-no-es-venta): renglones de 30 y el último fuerte.
  let { filas }: { filas: readonly (readonly [string, string])[] } = $props()
</script>

<dl class="m-0 shrink-0 rounded-control border border-linea text-control">
  {#each filas as [rotulo, valor], i (rotulo)}
    <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5 last:border-b-0 {rotulo === 'Importe' && i === filas.length - 1 ? 'font-bold' : ''}">
      <dt class="min-w-0 flex-1 truncate">{rotulo}</dt>
      <dd class="m-0 text-right font-bold">{valor}</dd>
    </div>
  {/each}
</dl>
