<script lang="ts">
  // Recordatorio de recategorización (RF-70, HU-21). No modal: no toca el modo de teclado ni el foco.
  // Presentación: el estado «descartado por turno y vencimiento» vive en CajaAvisos. T-PC3-09.
  import { formatearPantalla } from '../lib/dinero'
  import type { ResumenTope } from '../lib/topeApi'
  import { claseNivelTope, textoPorcentajePB, textoRecordatorio } from '../lib/topeVista'
  import Boton from './base/Boton.svelte'
  import Icono from './base/Icono.svelte'

  let { resumen, onEntendido }: { resumen: ResumenTope; onEntendido: () => void } = $props()
</script>

{#if resumen.recordatorio}
  <div class="flex items-center gap-2.5 rounded-control border border-atencion-borde bg-atencion-fondo px-2.5 py-2 text-control" role="status" aria-label="Recategorización">
    <Icono nombre="atencion" tamano={18} class="text-atencion" />
    <div class="min-w-0 flex-1">
      <b>{textoRecordatorio(resumen.recordatorio.vence)}</b>
      <ul class="m-0 list-none p-0 text-detalle">
        {#each resumen.cuits as c (c.cuit)}
          <li class="flex flex-wrap items-center gap-2">
            <span class="font-semibold" title={c.cuit}>{c.razonSocial || c.cuit}</span>
            <span class="tabular-nums">Facturado {formatearPantalla(c.facturadoCentavos)}</span>
            <span class="rounded-full px-2 font-bold {claseNivelTope(c.nivel)}">{textoPorcentajePB(c.porcentajePB)}</span>
          </li>
        {/each}
      </ul>
    </div>
    <Boton tamano="chico" sinFoco onclick={onEntendido}>Entendido</Boton>
  </div>
{/if}
