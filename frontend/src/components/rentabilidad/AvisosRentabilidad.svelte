<script lang="ts">
  // Avisos de comisión (RN-26): un solo renglón (con uno, el `mensaje` del backend; con varios, cuántas cuentas y cuáles,
  // para no empujar la tabla) y «Cargar comisiones», que lleva a Configuración › Cuentas de cobro. Igual en el mapa.
  import { resumenAvisosComision } from '../../lib/rentabilidad'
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
      <div data-testid="rent-aviso">{resumenAvisosComision(avisos)}</div>
    </div>
    <Boton tamano="chico" data-testid="rent-cargar-comisiones" onclick={onCargarComisiones}>Cargar comisiones</Boton>
  </div>
{/if}
