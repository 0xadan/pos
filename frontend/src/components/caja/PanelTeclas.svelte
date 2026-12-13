<script lang="ts">
  // Panel de teclas (T-DIS-02, tanda 1): lista los atajos que no tienen botón. Aparece con Alt
  // mantenido o con el botón «Teclas». No intercepta toques. Solo presentación.
  let { filas }: { filas: { tecla: string; accion: string }[] } = $props()
</script>

<aside
  data-testid="teclas-visibles"
  aria-label="Teclas"
  class="pointer-events-none fixed top-[4em] left-4 z-30 w-72 rounded-panel bg-tinta p-4 text-superficie shadow-menu"
>
  <p class="mb-2 text-etiqueta uppercase tracking-wide text-borde-fuerte">Teclas sin botón</p>
  <ul class="space-y-1 text-cuerpo">
    {#each filas as fila (fila.tecla + fila.accion)}
      <li class="flex items-center justify-between gap-3">
        <span>{fila.accion}</span>
        <span class="rounded-tecla border border-tecla-borde bg-tecla-fondo px-2 text-etiqueta font-bold text-tinta">{fila.tecla}</span>
      </li>
    {/each}
  </ul>
</aside>
