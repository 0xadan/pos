<script lang="ts">
  // Vista previa de «Lista de todas las ofertas» (RF-16, ADR 0068): como sale en la Epson. Solo presentación; la lista
  // y la impresión las lleva `ModoLista`.
  import MoldeLista from './moldes/MoldeLista.svelte'
  import type { ModoLista } from '../../lib/cartelesLista.svelte'

  interface Props {
    modo: ModoLista
  }
  let { modo }: Props = $props()
</script>

<div class="flex min-h-0 flex-1 flex-col items-center gap-2 rounded-control border border-linea bg-fondo p-3" data-testid="cartel-vista">
  <div
    bind:this={modo.contenedor}
    class="min-h-0 w-full flex-1 [&>svg]:mx-auto [&>svg]:h-full [&>svg]:w-auto [&>svg]:max-w-full [&>svg]:border [&>svg]:border-black"
    data-testid="cartel-lista-vista"
  >
    {#if modo.lista.length > 0}
      <MoldeLista lista={modo.lista} />
    {:else}
      <div class="flex h-full items-center justify-center font-bold">{modo.cargando ? 'Cargando…' : 'No hay ofertas vigentes.'}</div>
    {/if}
  </div>
  <span class="text-detalle text-tinta-suave">Todas las ofertas vigentes</span>
</div>
