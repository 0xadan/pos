<script lang="ts">
  // Recordatorio de recategorización (RF-70, HU-21). No modal: no toca el modo de teclado ni el foco.
  // Se descarta con «Entendido» por turno y vencimiento; sin turno la clave usa turno 0 (vale hasta ese vencimiento). T-PC3-09.
  import { formatearPantalla } from '../lib/dinero'
  import type { ResumenTope } from '../lib/topeApi'
  import { claveDescarteRecordatorio, claseNivelTope, textoPorcentajePB, textoRecordatorio } from '../lib/topeVista'

  let { resumen, turnoId }: { resumen: ResumenTope | null; turnoId: number | null } = $props()

  const clave = $derived(resumen?.recordatorio ? claveDescarteRecordatorio(turnoId ?? 0, resumen.recordatorio.vence) : null)
  function leer(k: string | null): boolean {
    if (k === null) return false
    try {
      return localStorage.getItem(k) === '1'
    } catch {
      return false
    }
  }

  let descartado = $derived(leer(clave))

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

{#if resumen?.recordatorio && !descartado}
  <div class="mt-4 rounded-xl border border-amber-300 bg-amber-50 p-4" role="status" aria-label="Recategorización">
    <p class="text-lg font-semibold text-amber-900">{textoRecordatorio(resumen.recordatorio.vence)}</p>
    <ul class="mt-2 space-y-1 text-base text-slate-800">
      {#each resumen.cuits as c (c.cuit)}
        <li class="flex flex-wrap items-center gap-3">
          <span class="font-mono">{c.cuit}</span>
          <span>Facturado {formatearPantalla(c.facturadoCentavos)}</span>
          <span class="rounded-full px-2 py-0.5 text-sm font-semibold {claseNivelTope(c.nivel)}">{textoPorcentajePB(c.porcentajePB)}</span>
        </li>
      {/each}
    </ul>
    <button type="button" class="mt-3 min-h-11 rounded-lg bg-amber-900 px-4 py-2 font-semibold text-white" tabindex="-1" onclick={entendido}>Entendido</button>
  </div>
{/if}
