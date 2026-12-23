<script lang="ts">
  // Vista previa del modelo «Lista de todas» (RF-16, ADR 0068): la lista de ofertas vigentes como sale en la Epson.
  // Crece en alto hasta donde entra. Solo presentación; la lista y la impresión las lleva `ModoLista`.
  import MoldeLista from './moldes/MoldeLista.svelte'
  import type { ModoLista } from '../../lib/cartelesLista.svelte'

  interface Props {
    modo: ModoLista
  }
  let { modo }: Props = $props()
</script>

<div class="flex min-h-0 min-w-0 flex-1 flex-col items-center gap-[0.5em] rounded-[0.875em] bg-superficie-2 p-[0.75em]" data-testid="cartel-vista">
  <div
    bind:this={modo.contenedor}
    class="min-h-0 w-full flex-1 [&>svg]:mx-auto [&>svg]:h-full [&>svg]:w-auto [&>svg]:max-w-full [&>svg]:rounded-[0.5em] [&>svg]:border [&>svg]:border-borde [&>svg]:shadow-papel"
    data-testid="cartel-lista-vista"
  >
    {#if modo.lista.length > 0}
      <MoldeLista lista={modo.lista} />
    {:else}
      <div class="flex h-full items-center justify-center rounded-[0.875em] bg-superficie-2 text-[1.25em] font-bold text-tinta">{modo.cargando ? 'Cargando…' : 'No hay ofertas vigentes.'}</div>
    {/if}
  </div>
  <span class="num text-[0.9375em] text-tinta-2">Todas las ofertas vigentes</span>
</div>
