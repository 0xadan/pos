<script lang="ts">
  // Recordatorio de recategorización (RF-70, HU-21). No modal: no toca el modo de teclado ni el foco.
  // Presentación: el estado «descartado por turno y vencimiento» vive en CajaAvisos. T-PC3-09.
  import { formatearPantalla } from '../lib/dinero'
  import type { ResumenTope } from '../lib/topeApi'
  import { claseNivelTope, textoPorcentajePB, textoRecordatorio } from '../lib/topeVista'

  let { resumen, onEntendido }: { resumen: ResumenTope; onEntendido: () => void } = $props()
</script>

{#if resumen.recordatorio}
  <div class="rounded-[12px] border border-aviso-borde bg-aviso-fondo p-[1em]" role="status" aria-label="Recategorización">
    <p class="text-lg font-semibold text-aviso-texto">{textoRecordatorio(resumen.recordatorio.vence)}</p>
    <ul class="mt-2 space-y-1 text-base text-tinta">
      {#each resumen.cuits as c (c.cuit)}
        <li class="flex flex-wrap items-center gap-3">
          <span class="font-semibold" title={c.cuit}>{c.razonSocial || c.cuit}</span>
          <span>Facturado {formatearPantalla(c.facturadoCentavos)}</span>
          <span class="rounded-full px-2 py-0.5 text-sm font-semibold {claseNivelTope(c.nivel)}">{textoPorcentajePB(c.porcentajePB)}</span>
        </li>
      {/each}
    </ul>
    <button type="button" class="mt-3 min-h-11 rounded-lg bg-aviso-texto px-4 py-2 font-semibold text-white" tabindex="-1" onclick={onEntendido}>Entendido</button>
  </div>
{/if}
