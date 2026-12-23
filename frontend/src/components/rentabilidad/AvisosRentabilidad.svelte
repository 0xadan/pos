<script lang="ts">
  // Avisos de comisión sin cargar (RN-26): un renglón por `mensaje` del backend y «Cargar comisiones», que lleva a
  // Configuración › Cuentas de cobro. Igual en el mapa.
  import type { AvisoComision } from '../../lib/rentabilidadApi'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'

  interface Props {
    avisos: readonly AvisoComision[]
    onCargarComisiones: () => void
  }
  let { avisos, onCargarComisiones }: Props = $props()
</script>

{#if avisos.length > 0}
  <div role="status" class="flex shrink-0 items-center gap-2.5 rounded-control border border-atencion-borde bg-atencion-fondo px-2.5 py-2 text-control" data-testid="rent-avisos">
    <Icono nombre="atencion" tamano={18} class="text-atencion" />
    <div class="flex min-w-0 flex-1 flex-col">
      {#each avisos as a, i (`${i}-${a.cuentaCobroId}`)}
        <div data-testid="rent-aviso">{a.mensaje}</div>
      {/each}
    </div>
    <Boton tamano="chico" data-testid="rent-cargar-comisiones" onclick={onCargarComisiones}>Cargar comisiones</Boton>
  </div>
{/if}
