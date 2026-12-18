<script lang="ts">
  // Llaves de solo lectura de una sección, con la misma nota de siempre («desde <etapa>»). T-DIS-10.
  import type { Configuracion } from '../../lib/configuracionApi'
  import { NOMBRES, textoSoloLectura } from './flagsComun'

  let { flags, claves }: { flags: Configuracion['flags']; claves: readonly string[] } = $props()

  const filas = $derived(flags.catalogo.filter((f) => claves.includes(f.clave)))
</script>

{#if filas.length > 0}
  <div class="shrink-0 overflow-hidden rounded-[0.75em] border border-borde bg-superficie" data-testid="flags-solo-lectura">
    <div class="border-b border-borde bg-suave px-[1.125em] py-[0.75em]">
      <h3 class="etiqueta-campo m-0">Solo lectura · se cambian en su etapa</h3>
    </div>
    {#each filas as f (f.clave)}
      {@const valor = flags.valores[f.clave]}
      <div
        class="grid min-h-[3.2em] grid-cols-[minmax(0,1fr)_minmax(0,1fr)_6.4em] items-center gap-[1.0667em] border-b border-superficie-2 px-[1.2em] text-[0.9375em] last:border-b-0"
        data-testid="flag-{f.clave}"
      >
        <span class="text-tinta-suave">{NOMBRES[f.clave] ?? f.clave}</span>
        <span class="celda-gestion font-semibold" title={textoSoloLectura(f.clave, valor)}>{textoSoloLectura(f.clave, valor)}</span>
        <span class="justify-self-end rounded-[0.6667em] border border-dashed border-borde-fuerte bg-superficie-2 px-[0.6667em] py-[0.1667em] text-[0.8em] font-bold whitespace-nowrap text-tinta-suave">desde {f.etapa}</span>
      </div>
    {/each}
  </div>
{/if}
