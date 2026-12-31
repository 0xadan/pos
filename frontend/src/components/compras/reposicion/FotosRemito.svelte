<script lang="ts">
  // Las fotos del remito que se sacaron al recibir con el celular (RF-98, lámina Q-Pedido-recibido-en-el-celular):
  // tocar una la abre grande.
  import { urlRemito } from '../../../lib/recepcion'
  import Boton from '../../base/Boton.svelte'
  import Ventana from '../../base/Ventana.svelte'

  let { pedidoId, fotos }: { pedidoId: number; fotos: readonly number[] } = $props()

  let abierta = $state<number | null>(null)
  let sinArchivo = $state<Record<number, boolean>>({})
  const i = $derived(fotos.findIndex((f) => f === abierta))
</script>

<section class="flex shrink-0 flex-col gap-3" aria-label="Remito" data-testid="pedido-remito">
  <h3 class="m-0 border-b border-linea pb-1 text-detalle font-bold text-azul">Remito · {fotos.length === 1 ? '1 foto' : `${fotos.length} fotos`}</h3>
  <div class="flex flex-wrap gap-2">
    {#each fotos as f, n (f)}
      <button
        type="button"
        class="h-32 w-27.5 cursor-pointer overflow-hidden rounded-control border border-linea bg-fondo p-0 hover:bg-azul-muy-claro disabled:cursor-default"
        aria-label="Ver grande la foto {n + 1} del remito"
        disabled={sinArchivo[f]}
        data-testid="pedido-remito-foto"
        onclick={() => (abierta = f)}
      >
        {#if sinArchivo[f]}
          <span class="text-detalle text-tinta-suave">No está en esta PC</span>
        {:else}
          <img class="size-full object-contain p-0.5" src={urlRemito(pedidoId, f)} alt="" onerror={() => (sinArchivo[f] = true)} />
        {/if}
      </button>
    {/each}
  </div>
</section>

{#if abierta !== null && i >= 0}
  <Ventana titulo={fotos.length === 1 ? 'El remito' : `El remito, foto ${i + 1} de ${fotos.length}`} tamano="max-w-195" onCerrar={() => (abierta = null)} testid="pedido-remito-grande">
    <img class="max-h-[70vh] w-full object-contain" src={urlRemito(pedidoId, abierta)} alt="Remito, foto {i + 1}" />
    {#snippet pie()}<Boton data-foco-inicial onclick={() => (abierta = null)}>Volver</Boton>{/snippet}
  </Ventana>
{/if}
