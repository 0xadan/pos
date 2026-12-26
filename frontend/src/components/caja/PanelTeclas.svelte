<script lang="ts">
  // Aviso de teclas (C-Venta-con-Alt): aparece mientras Alt está mantenido, en el lugar de los avisos. Las teclas
  // salen del mapa (config/atajos.json). Solo presentación.
  import Icono from '../base/Icono.svelte'

  let { teclas }: { teclas: { teclas: readonly string[]; accion: string }[] } = $props()
</script>

<div data-testid="teclas-visibles" role="note" aria-label="Teclas" class="con-teclas mx-3 mb-2.5 flex flex-none items-center gap-2.5 rounded-control border border-tinta bg-superficie px-2.5 py-2 text-control">
  <Icono nombre="teclado" tamano={18} />
  <p class="m-0 min-w-0 flex-1 leading-[1.35] text-tinta-suave">
    <b class="text-tinta">Estás manteniendo Alt: se ven las teclas.</b> Soltá Alt para volver. Con Alt apretado, las pestañas van del 1 al 5 y el código de cada rápido se escribe y Enter. Otras:
    {#each teclas as t, i (t.accion)}
      {#each t.teclas as k (k)}<kbd class="tecla-alt">{k}</kbd>{/each}{` ${t.accion}${i < teclas.length - 1 ? ' · ' : ''}`}
    {/each}
  </p>
</div>
