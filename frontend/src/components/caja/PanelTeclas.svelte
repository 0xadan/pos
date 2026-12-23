<script lang="ts">
  // Panel de teclas (T-DIS-02, tanda 1): lista los atajos (lienzo CajaTeclas, T-DIS-05). Aparece con Alt
  // mantenido o con el botón «Teclas». No intercepta toques. Solo presentación.
  let { filas }: { filas: { tecla: string; accion: string }[] } = $props()
</script>

<aside
  data-testid="teclas-visibles"
  aria-label="Teclas"
  class="pointer-events-none fixed box-content bottom-[7em] left-1/2 z-30 w-[44em] max-w-[calc(100vw-1.5em)] -translate-x-1/2 rounded-[14px] bg-marca px-[1.25em] py-[1em] text-white shadow-[0_8px_24px_rgba(32,37,31,0.35)]"
>
  <div class="mb-[0.75em] flex items-baseline justify-between gap-4 leading-[normal]">
    <span class="font-extrabold">Teclas de la caja</span>
    <span class="text-[0.8125em] text-marca-suave">Las amarillas son las de cada botón · soltá Alt para cerrar · <span class="underline">H: ayuda completa</span></span>
  </div>
  <ul class="grid grid-cols-3 gap-x-[1.25em] gap-y-[0.45em] text-[0.875em] leading-[normal]">
    {#each filas as fila (fila.tecla + fila.accion)}
      <li class="flex justify-between gap-[0.5em]">
        <span>{fila.accion}</span>
        <span class="whitespace-nowrap rounded-[5px] border border-b-2 border-tecla-borde bg-tecla-fondo px-[0.45em] py-[0.1em] font-caja-mono text-[0.8em] font-semibold text-tinta shadow-[0_1px_3px_rgba(27,29,31,0.25)]">{fila.tecla}</span>
      </li>
    {/each}
  </ul>
</aside>
