<script lang="ts">
  // Aviso de teclas (C-Venta-con-Alt): aparece mientras Alt está mantenido, en el lugar de los avisos. Un renglón con las
  // teclas que no tienen un botón a la vista; salen del mapa (config/atajos.json). Solo presentación.
  import Icono from '../base/Icono.svelte'

  let { teclas }: { teclas: { teclas: readonly string[]; accion: string }[] } = $props()
</script>

<div data-testid="teclas-visibles" role="note" aria-label="Teclas" class="con-teclas mx-3 mb-2.5 flex flex-none items-center gap-2.5 rounded-control border border-tinta bg-superficie px-2.5 py-2 text-control">
  <Icono nombre="teclado" tamano={18} />
  <p class="m-0 min-w-0 flex-1 overflow-hidden leading-[1.35] text-ellipsis whitespace-nowrap text-tinta-suave">
    {#each teclas as t, i (t.accion)}
      {#each t.teclas as k (k)}<kbd class="tecla-alt">{k}</kbd>{/each}{` ${t.accion}${i < teclas.length - 1 ? ' · ' : ''}`}
    {/each}
  </p>
</div>
