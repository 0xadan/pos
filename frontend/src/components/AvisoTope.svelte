<script lang="ts">
  // Recordatorio de recategorización (RF-70, HU-21). No modal: no toca el modo de teclado ni el foco.
  // Se descarta con «Entendido» por turno y vencimiento; no se muestra hasta conocer el turno y la clave se fija una sola vez. T-PC3-09.
  import { formatearPantalla } from '../lib/dinero'
  import type { ResumenTope } from '../lib/topeApi'
  import { claveDescarteRecordatorio, claseNivelTope, textoPorcentajePB, textoRecordatorio } from '../lib/topeVista'

  let { resumen, turnoId }: { resumen: ResumenTope | null; turnoId: number | null } = $props()

  // La clave se fija una sola vez, con el turno ya conocido (turnoId null = todavía no cargó).
  let clave = $state<string | null>(null)
  $effect(() => {
    if (clave === null && turnoId !== null && resumen?.recordatorio) {
      clave = claveDescarteRecordatorio(turnoId, resumen.recordatorio.vence)
      descartado = leer(clave)
    }
  })
  function leer(k: string | null): boolean {
    if (k === null) return false
    try {
      return localStorage.getItem(k) === '1'
    } catch {
      return false
    }
  }

  let descartado = $state(true)

  function entendido(): void {
    descartado = true
    if (clave === null) return
    try {
      localStorage.setItem(clave, '1')
    } catch {
      // Sin almacenamiento: se cierra igual hasta recargar.
    }
  }
</script>

{#if resumen?.recordatorio && clave !== null && !descartado}
  <div class="mt-4 rounded-xl border border-amber-300 bg-amber-50 p-4" role="status" aria-label="Recategorización">
    <p class="text-lg font-semibold text-amber-900">{textoRecordatorio(resumen.recordatorio.vence)}</p>
    <ul class="mt-2 space-y-1 text-base text-slate-800">
      {#each resumen.cuits as c (c.cuit)}
        <li class="flex flex-wrap items-center gap-3">
          <span class="font-semibold" title={c.cuit}>{c.razonSocial || c.cuit}</span>
          <span>Facturado {formatearPantalla(c.facturadoCentavos)}</span>
          <span class="rounded-full px-2 py-0.5 text-sm font-semibold {claseNivelTope(c.nivel)}">{textoPorcentajePB(c.porcentajePB)}</span>
        </li>
      {/each}
    </ul>
    <button type="button" class="mt-3 min-h-11 rounded-lg bg-amber-900 px-4 py-2 font-semibold text-white" tabindex="-1" onclick={entendido}>Entendido</button>
  </div>
{/if}
